#!/usr/bin/env python3
"""GreatFire 域名黑名单解析器。"""

import concurrent.futures
import email.utils
import ipaddress
import json
import re
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timezone

API_URL = "https://en.greatfire.org/api/tags"
PAGE_SIZE = 200
INITIAL_WORKERS = 10
MAX_WORKERS = 20
TIMEOUT = 15
RETRIES = 3

class RequestScheduler:
  """全局并发、启动间隔及 429 退避控制器。"""

  def __init__(self):
    self.condition = threading.Condition()
    self.active = 0
    self.workers = INITIAL_WORKERS
    self.interval = 0.1
    self.last_start = 0.0
    self.pause_until = 0.0
    self.success_streak = 0
    self.rate_limit_count = 0

  def acquire(self):
    with self.condition:
      while True:
        now = time.monotonic()
        if now < self.pause_until:
          self.condition.wait(self.pause_until - now)
          continue
        if self.active >= self.workers:
          self.condition.wait()
          continue
        wait = self.interval - (now - self.last_start)
        if wait > 0:
          self.condition.wait(wait)
          continue
        self.active += 1
        self.last_start = time.monotonic()
        return

  def release(self):
    with self.condition:
      self.active -= 1
      self.condition.notify_all()

  def success(self):
    with self.condition:
      self.success_streak += 1
      self.rate_limit_count = 0
      if self.success_streak >= 20:
        self.success_streak = 0
        if self.workers < MAX_WORKERS:
          self.workers += 1
        self.interval = max(0.05, self.interval - 0.005)
        self.condition.notify_all()

  def failure(self):
    with self.condition:
      self.success_streak = 0
      self.interval = min(1.0, self.interval * 1.5)
      self.condition.notify_all()

  def rate_limited(self, retry_after):
    with self.condition:
      self.success_streak = 0
      self.rate_limit_count += 1
      self.workers = max(1, self.workers // 2)
      self.interval = min(1.0, max(0.2, self.interval * 2))
      delay = retry_after if retry_after is not None else min(
        60, 2 ** min(self.rate_limit_count, 6)
      )
      self.pause_until = max(self.pause_until, time.monotonic() + delay)
      self.condition.notify_all()

def get_retry_after(headers):
  """解析 Retry-After 秒数或 HTTP 日期。"""
  value = headers.get("Retry-After") if headers else None
  if not value:
    return None
  try:
    return max(0.0, float(value))
  except (TypeError, ValueError):
    try:
      target = email.utils.parsedate_to_datetime(value)
      if target.tzinfo is None:
        target = target.replace(tzinfo=timezone.utc)
      return max(0.0, (target - datetime.now(timezone.utc)).total_seconds())
    except (TypeError, ValueError, OverflowError):
      return None

SCHEDULER = RequestScheduler()

def normalize_domain(value):
  """验证并规范化域名；IP、CIDR 及无效值返回 None。"""
  if not isinstance(value, str):
    return None
  domain = value.strip()
  if not domain or "/" in domain or "*" in domain or "_" in domain:
    return None
  try:
    ipaddress.ip_address(domain)
    return None
  except ValueError:
    pass
  if domain.endswith("."):
    domain = domain[:-1]
  try:
    domain = domain.encode("idna").decode("ascii").lower()
  except UnicodeError:
    return None
  if not domain or len(domain) > 253:
    return None
  labels = domain.split(".")
  if any(
    not label or len(label) > 63
    or not re.fullmatch(r"[a-z0-9](?:[a-z0-9-]*[a-z0-9])?", label)
    for label in labels
  ):
    return None
  if labels[-1].isdigit():
    return None
  return domain

def fetch_page(offset):
  """获取指定偏移量的 API 页面，含全局动态限流和重试。"""
  params = urllib.parse.urlencode({
    "status": "blocked",
    "limit": PAGE_SIZE,
    "offset": offset,
  })
  request = urllib.request.Request(
    f"{API_URL}?{params}",
    headers={"Accept": "application/json", "User-Agent": "Mozilla/5.0"},
  )
  for attempt in range(RETRIES + 1):
    SCHEDULER.acquire()
    try:
      try:
        with urllib.request.urlopen(request, timeout=TIMEOUT) as response:
          if response.status != 200:
            raise RuntimeError(f"HTTP {response.status}")
          data = json.loads(response.read().decode("utf-8"))
      except urllib.error.HTTPError as error:
        if error.code == 429:
          SCHEDULER.rate_limited(get_retry_after(error.headers))
          if attempt >= RETRIES:
            raise
          continue
        raise
      total = data.get("total")
      items = data.get("items")
      if not isinstance(total, int) or isinstance(total, bool) or total < 0:
        raise ValueError("Invalid API total")
      if not isinstance(items, list):
        raise ValueError("Invalid API items")
      if offset > 0 and offset >= total:
        raise ValueError(f"Offset {offset} is outside total {total}")
      expected = min(PAGE_SIZE, total - offset)
      if len(items) != expected:
        raise ValueError(
          f"Incomplete API page at offset {offset}: "
          f"got {len(items)}, expected {expected}"
        )
      domains = []
      for item in items:
        if not isinstance(item, dict):
          raise ValueError("Invalid API item")
        value = item.get("registrable")
        if not isinstance(value, str):
          raise ValueError("Invalid API registrable field")
        domain = normalize_domain(value)
        if domain:
          domains.append(domain)
      SCHEDULER.success()
      return total, domains
    except urllib.error.HTTPError:
      if attempt >= RETRIES:
        raise
      SCHEDULER.failure()
      time.sleep(min(8, 2 ** attempt))
    except Exception:
      if attempt >= RETRIES:
        raise
      SCHEDULER.failure()
      time.sleep(min(8, 2 ** attempt))
    finally:
      SCHEDULER.release()

def parse_greatfire():
  """获取全部被屏蔽域名，返回去重后的域名集合。"""
  total, first_page = fetch_page(0)
  domains = set(first_page)
  offsets = list(range(PAGE_SIZE, total, PAGE_SIZE))
  if not offsets:
    return domains
  with concurrent.futures.ThreadPoolExecutor(max_workers=MAX_WORKERS) as executor:
    futures = [executor.submit(fetch_page, offset) for offset in offsets]
    for future in concurrent.futures.as_completed(futures):
      page_total, page_domains = future.result()
      if page_total != total:
        raise RuntimeError("GreatFire total changed during pagination")
      domains.update(page_domains)
  return domains
