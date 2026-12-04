#!/usr/bin/env python3
# 规则生成器：根据 config.json 独立生成 Proxy.txt 与 Direct.txt。
# 输入源、解析格式、启用状态、输出路径及来源组合均由 config.json 控制。
# 代理链：GFWList + GreatFire + 配置式上游规则源 + 自定义代理；GFWList 白名单只过滤 GFWList。
# 直连链：BlackMatrix7 + 自定义直连；不受 GFWList 白名单影响。
# 两条链路共用同一套去重、覆盖、排序和统计逻辑，但各自独立处理数据。
# 上游规则优先于自定义规则；自定义分组顺序保留，组内有效规则排序。
# 自定义规则完全重复时保留文件中先出现者；域名覆盖遵守 DNS 标签边界。
# IP 网段仅在地址族相同且规则选项相同时判断包含关系。
# 无法安全解析的规则不参与语义覆盖判断；格式无效行原样保留并输出 Actions warning。
# 输出内容不变时不更新时间戳；远程源获取或解析失败时终止，避免空数据覆盖旧文件。
# 统一报告包含代理与直连链路的冲突、白名单及无效规则；两份规则文件分别统计类型数量、ADDED、REMOVED 和 TOTAL。
# 排序类型顺序：DOMAIN、DOMAIN-SUFFIX、DOMAIN-KEYWORD、DOMAIN-WILDCARD、
# USER-AGENT、IP-CIDR、IP-CIDR6、IP-ASN、GEOIP。
# 域名类规则按数字前缀/字母首字符分组；组内先按完整域名长度、再按数字前缀顺序及首段长度升序，等长保持输入顺序。
# IP 网段按网络地址数值及前缀长度排序；GEOIP 位于所有类型最后。
# 自定义分组标题及先后顺序不因排序而改变。
# GITHUB_OUTPUT / GITHUB_STEP_SUMMARY 由 GitHub Actions 自动提供。

import importlib.util
import json
import urllib.request
import ipaddress
import os
import re
from collections import Counter
from datetime import datetime
from pathlib import Path
from zoneinfo import ZoneInfo

KNOWN_TYPES = {"DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "USER-AGENT", "IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP"}

def numeric_key(digits):
  # 去掉前导 0 后按长度再按字符串比较，避免 int() 的位数限制。
  stripped = digits.lstrip("0")
  return (len(stripped), stripped)

def natural_key(value):
  # 生成自然排序键，连续 ASCII 数字按数值比较，文本按不区分大小写比较。
  # 例如 item2 排在 item10 前面。
  return [(0, numeric_key(part)) if re.fullmatch(r"[0-9]+", part) else (1, part.casefold()) for part in re.split(r"([0-9]+)", value)]

def sort_key(rule):
  type_order = {"DOMAIN": 0, "DOMAIN-SUFFIX": 1, "DOMAIN-KEYWORD": 2, "DOMAIN-WILDCARD": 3, "USER-AGENT": 4, "IP-CIDR": 5, "IP-CIDR6": 6, "IP-ASN": 7, "GEOIP": 8}
  # 生成稳定的规则排序键。
  # DOMAIN / DOMAIN-SUFFIX / DOMAIN-KEYWORD / DOMAIN-WILDCARD / USER-AGENT：
  # 1. 数字开头排在字母开头之前；
  # 2. 数字开头组内先按完整域名长度升序，再按数字前缀位数、数值升序；
  # 3. 字母开头按首字母 a-z 分组，组内先按完整域名长度升序；
  # 4. 其他开头排在数字和字母开头之后，组内先按完整域名长度升序；
  # 5. 完整域名长度相同时再按首段长度升序；所有条件相同时保持原始输入顺序。
  # IP 网段按网络地址数值和前缀长度排序；其他规则（包括 GEOIP）按值长度和自然顺序排序。
  # 未知规则类型排在已知类型之后；相同排序键由稳定排序保留输入顺序。
  rule_type, sep, value = rule.partition(",")
  if not sep:
    return (99, len(rule), natural_key(rule), rule.casefold(), rule)
  rule_type = rule_type.strip()
  value = value.strip()
  type_order = type_order.get(rule_type, 98)
  if rule_type in ("DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "USER-AGENT"):
    # 只按规则值第一个点号前的首段计字数，忽略 ",no-resolve" 等后缀选项。
    domain = value.split(",", 1)[0].strip()
    # 数字开头在前：组内先按完整域名长度，再按数字前缀位数、数值升序。
    # 字母开头其次：按首字母 a-z 分组，组内先按完整域名长度升序。
    # 其他开头排最后；完整域名长度相同时再按首段长度，仍相同则依靠稳定排序保留输入顺序。
    digit_prefix = re.match(r"[0-9]+", domain)
    if digit_prefix:
      prefix = digit_prefix.group()
      return (type_order, 0, len(domain), len(prefix), numeric_key(prefix), len(domain.split(".", 1)[0]))
    if re.match(r"[A-Za-z]", domain):
      return (type_order, 1, domain[0].casefold(), len(domain), len(domain.split(".", 1)[0]))
    return (type_order, 2, "", len(domain), len(domain.split(".", 1)[0]))
  if rule_type in ("IP-CIDR", "IP-CIDR6"):
    network_info = ip_network_value(rule)
    if network_info:
      network, options = network_info
      return (type_order, 0, int(network.network_address), network.prefixlen, options, value.casefold(), value)
    return (type_order, 1, len(value), 0, natural_key(value), value.casefold(), value)
  if rule_type == "IP-ASN":
    match = re.match(r"AS\s*([0-9]+)\s*(.*)$", value, re.IGNORECASE)
    if match:
      return (type_order, 0, numeric_key(match.group(1)), match.group(2).casefold(), value.casefold(), value)
    return (type_order, 1, natural_key(value), "", value.casefold(), value)
  return (type_order, len(value), 0 if value[:1].isdigit() else 1, natural_key(value), value.casefold(), value)

# 模块一：规则解析与校验
def split_rule(rule):
  # 拆分规则类型和值，只拆分第一个逗号；无逗号返回 (None, None)。
  kind, sep, value = rule.partition(",")
  return (kind.strip(), value.strip()) if sep else (None, None)

def is_valid_rule(rule):
  # 合法格式为“类型,值”，类型必须是已知类型，值非空。
  kind, value = split_rule(rule)
  return bool(kind and value and kind in KNOWN_TYPES)

def strip_options(value):
  # 去掉附加选项（如 ",no-resolve"），返回第一段。
  return value.split(",", 1)[0].strip()

def domain_value(rule):
  # 提取并规范化 DOMAIN / DOMAIN-SUFFIX 的域名（小写、去根点、IDNA、标签校验）。
  # 不合法时返回 None。
  kind, value = split_rule(rule)
  if kind not in ("DOMAIN", "DOMAIN-SUFFIX") or not value:
    return None
  value = strip_options(value).lower()
  if value.endswith("."):
    value = value[:-1]
  if not value or "*" in value or "_" in value:
    return None
  try:
    value = value.encode("idna").decode("ascii")
  except UnicodeError:
    return None
  if len(value) > 253 or any(not label or len(label) > 63 or not re.fullmatch(r"[a-z0-9](?:[a-z0-9-]*[a-z0-9])?", label) for label in value.split(".")):
    return None
  try:
    ipaddress.ip_address(value)
    return None
  except ValueError:
    return value

def ip_network_value(rule):
  # 解析 IP-CIDR / IP-CIDR6，返回 (network, options)；解析失败返回 None。
  kind, value = split_rule(rule)
  if kind not in ("IP-CIDR", "IP-CIDR6") or not value:
    return None
  parts = [part.strip() for part in value.split(",")]
  address = parts[0]
  options = tuple(sorted(part.casefold() for part in parts[1:] if part))
  try:
    network = ipaddress.ip_network(address, strict=False)
  except ValueError:
    return None
  if (kind == "IP-CIDR" and network.version != 4) or (kind == "IP-CIDR6" and network.version != 6):
    return None
  return network, options

def canonical_key(rule):
  # 规范化比较键，用于判断完全重复。
  # DOMAIN-KEYWORD 与 USER-AGENT 按完整规则值精确比较。
  kind, value = split_rule(rule)
  if not kind:
    return ("raw", rule)
  if kind in ("DOMAIN", "DOMAIN-SUFFIX"):
    domain = domain_value(rule)
    return (kind, domain) if domain else (kind, value)
  if kind in ("DOMAIN-WILDCARD", "GEOIP"):
    return (kind, value.casefold())
  network_info = ip_network_value(rule)
  if network_info:
    network, options = network_info
    return (kind, str(network), options)
  if kind == "IP-ASN":
    match = re.fullmatch(r"AS\s*(\d+)", value, re.IGNORECASE)
    return (kind, str(int(match.group(1)))) if match else (kind, value.upper())
  return (kind, value)

def domain_covered(kind, domain, suffix):
  # 域名是否被后缀覆盖。DOMAIN 与同名后缀相同视为覆盖；
  # DOMAIN-SUFFIX 与自身相同不算覆盖；子域必须以点号作为标签边界。
  if domain == suffix:
    return kind == "DOMAIN"
  return domain.endswith("." + suffix)

def ip_covered(network, options, parent_network, parent_options):
  # 网段是否被更大的网段覆盖：地址族与选项必须一致。
  return network.version == parent_network.version and options == parent_options and network.subnet_of(parent_network)

def domain_ancestors(domain):
  # 生成域名自身及所有上级后缀，例如 a.b.com -> a.b.com, b.com, com。
  labels = domain.split(".")
  for i in range(len(labels)):
    yield ".".join(labels[i:])

# 模块一：数据读取
def load_module(name, path):
  spec = importlib.util.spec_from_file_location(name, path)
  if spec is None or spec.loader is None:
    raise RuntimeError(f"Cannot load module: {path}")
  module = importlib.util.module_from_spec(spec)
  spec.loader.exec_module(module)
  return module

def fetch_source(url):
  # 下载远程规则源；任何失败均重试后终止，禁止以空数据覆盖旧输出。
  if not isinstance(url, str) or not url.startswith(("https://", "http://")):
    raise ValueError(f"Invalid source URL: {url!r}")
  request = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0", "Accept": "*/*"})
  last_error = None
  for attempt in range(3):
    try:
      with urllib.request.urlopen(request, timeout=30) as response:
        if response.status != 200:
          raise RuntimeError(f"HTTP {response.status}")
        content = response.read().decode("utf-8-sig")
      if not content.strip():
        raise ValueError(f"Remote source is empty: {url}")
      return content
    except Exception as error:
      last_error = error
      if attempt < 2:
        import time
        time.sleep(attempt + 1)
  raise RuntimeError(f"Failed to fetch source {url}: {last_error}") from last_error

def read_data():
  # config.json 是唯一输入/输出配置入口；只读取启用且被启用输出引用的输入源。
  root = Path(__file__).resolve().parents[2]
  config_path = Path(__file__).with_name("config.json")
  config = json.loads(config_path.read_text(encoding="utf-8"))
  if not isinstance(config, dict) or not isinstance(config.get("input"), list) or not isinstance(config.get("output"), list):
    raise ValueError("config.json must contain input and output arrays")
  inputs = {}
  for item in config["input"]:
    if not isinstance(item, dict) or not isinstance(item.get("type"), str) or not isinstance(item.get("enabled"), bool):
      raise ValueError(f"Invalid input configuration: {item!r}")
    if item["type"] in inputs:
      raise ValueError(f"Duplicate input type: {item['type']}")
    inputs[item["type"]] = item
  outputs = []
  output_types = set()
  output_paths = set()
  for item in config["output"]:
    if not isinstance(item, dict) or not isinstance(item.get("type"), str) or not isinstance(item.get("enabled"), bool):
      raise ValueError(f"Invalid output configuration: {item!r}")
    if item["type"] in output_types:
      raise ValueError(f"Duplicate output type: {item['type']}")
    output_types.add(item["type"])
    args = item.get("args", {})
    path_value = args.get("path")
    sources = args.get("sources")
    if not isinstance(path_value, str) or not path_value:
      raise ValueError(f"Output {item['type']} has no valid path")
    if not isinstance(sources, list) or any(not isinstance(source, str) for source in sources):
      raise ValueError(f"Output {item['type']} has invalid sources")
    output_path = (root / path_value).resolve()
    if root not in output_path.parents:
      raise ValueError(f"Output path escapes repository: {path_value}")
    if str(output_path) in output_paths:
      raise ValueError(f"Multiple outputs target the same path: {path_value}")
    output_paths.add(str(output_path))
    for source in sources:
      if source not in inputs:
        raise ValueError(f"Output {item['type']} references unknown input: {source}")
    if item["enabled"]:
      outputs.append({**item, "_path": output_path})
  required = {source for output in outputs for source in output["args"]["sources"] if inputs[source]["enabled"]}
  parser_dir = Path(__file__).resolve().parent
  loaded = {}
  parsers = {}
  for source_type in required:
    item = inputs[source_type]
    args = item.get("args", {})
    if source_type == "greatfire":
      uri = args.get("uri")
      if not isinstance(uri, str) or not uri.startswith(("https://", "http://")):
        raise ValueError(f"Invalid GreatFire API URL: {uri!r}")
      loaded[source_type] = {"config": item}
    elif source_type == "gfwlist":
      content = fetch_source(args.get("uri"))
      loaded[source_type] = {"config": item, "content": content}
    elif source_type in ("custom_proxy", "custom_direct"):
      path_value = args.get("path")
      if not isinstance(path_value, str) or not path_value:
        raise ValueError(f"Input {source_type} has no valid path")
      source_path = (root / path_value).resolve()
      if root not in source_path.parents or not source_path.is_file():
        raise FileNotFoundError(f"Required input file not found: {source_path}")
      loaded[source_type] = {"config": item, "lines": source_path.read_text(encoding="utf-8-sig").splitlines()}
    else:
      parser_name = args.get("parser")
      parser_format = args.get("format", "standard")
      if not isinstance(parser_name, str) or not re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", parser_name):
        raise ValueError(f"Input {source_type} has no valid parser name: {parser_name!r}")
      if not isinstance(parser_format, str) or not parser_format:
        raise ValueError(f"Input {source_type} has no valid parser format: {parser_format!r}")
      parser_path = (parser_dir / f"{parser_name}.py").resolve()
      if parser_dir.resolve() not in parser_path.parents or not parser_path.is_file():
        raise FileNotFoundError(f"Parser module not found for {source_type}: {parser_path}")
      if parser_name not in parsers:
        parser = load_module(parser_name, parser_path)
        if not callable(getattr(parser, "parse_rule_list", None)):
          raise ValueError(f"Parser {parser_name} must provide parse_rule_list(content, format=...)")
        parsers[parser_name] = parser
      content = fetch_source(args.get("uri"))
      loaded[source_type] = {"config": item, "content": content, "parser": parser_name, "format": parser_format}
  return {
    "root": root,
    "config": config,
    "inputs": inputs,
    "loaded": loaded,
    "outputs": outputs,
    "parsers": parsers,
    "gfw_parser": load_module("gfwlist_parser", parser_dir / "gfwlist_parser.py") if "gfwlist" in loaded else None,
    "greatfire_parser": load_module("greatfire_parser", parser_dir / "greatfire_parser.py") if "greatfire" in loaded else None,
  }


# 模块二：上游规则处理、白名单过滤、自定义规则分组及检查
def strip_wildcard(domain):
  # 含通配符的域名保留最后一个通配符标签之后的部分；剩余少于两个标签则丢弃。
  domain = domain.strip()
  if "*" not in domain:
    return domain
  labels = domain.split(".")
  last = max(i for i, label in enumerate(labels) if "*" in label)
  rest = labels[last + 1:]
  return ".".join(rest) if len(rest) >= 2 and all(rest) else None

def parse_sections(lines):
  # 注释规则保留为注释内容；其他 # 行作为分组标题，空行忽略。
  sections = []
  current = None
  for line in lines:
    stripped = line.strip()
    commented_rule = re.match(r"^#\s*([A-Z-]+)\s*,", stripped)
    if commented_rule and commented_rule.group(1) in KNOWN_TYPES:
      if current is None:
        current = {"header": None, "rules": [], "comments": []}
        sections.append(current)
      current.setdefault("comments", []).append(line.rstrip())
    elif stripped.startswith("#"):
      current = {"header": line.rstrip(), "rules": [], "comments": []}
      sections.append(current)
    elif stripped:
      if current is None:
        current = {"header": None, "rules": [], "comments": []}
        sections.append(current)
      current["rules"].append(stripped)
  return sections

def normalize_whitelist(parser, domain_whitelist, ip_whitelist):
  # 规范化白名单：域名跳过通配符条目，IP 只保留合法网段。返回 (域名集合, 网段列表)。
  domains = set()
  for raw in domain_whitelist:
    raw = raw.strip() if raw else ""
    if not raw:
      continue
    if "*" in raw:
      print(f"::warning title=白名单通配符::白名单条目 {raw} 含通配符，已跳过。")
      continue
    value = domain_value(f"DOMAIN-SUFFIX,{raw}")
    if value:
      domains.add(value)
    else:
      print(f"::warning title=白名单无效::白名单条目 {raw} 不是合法域名，已跳过。")
  networks = []
  for rule in parser.format_ip_cidr_rules(ip_whitelist):
    info = ip_network_value(rule)
    if info:
      networks.append(info[0])
  return domains, networks

def apply_whitelist(rules, white_domains, white_networks):
  # 剔除被白名单覆盖的上游规则，并收集冲突（白名单条目位于保留的上游父规则之下）。
  # 返回 (保留规则, [(被剔除规则, 白名单条目)], [(白名单条目, 保留的父规则)])。
  kept = []
  whitelisted = []
  ordered = sorted(rules, key=sort_key)
  sorted_networks = sorted(white_networks, key=lambda n: (n.version, int(n.network_address), n.prefixlen))
  for rule in ordered:
    kind, _ = split_rule(rule)
    domain = domain_value(rule) if kind in ("DOMAIN", "DOMAIN-SUFFIX") else None
    if domain:
      cover = next((a for a in domain_ancestors(domain) if a in white_domains), None)
      if cover:
        whitelisted.append((rule, cover))
        continue
      kept.append(rule)
      continue
    info = ip_network_value(rule)
    if info:
      network, _ = info
      cover = next((w for w in sorted_networks if w.version == network.version and network.subnet_of(w)), None)
      if cover:
        whitelisted.append((rule, str(cover)))
        continue
    kept.append(rule)
  conflicts = []
  kept_suffix = {}
  for rule in kept:
    if split_rule(rule)[0] == "DOMAIN-SUFFIX":
      domain = domain_value(rule)
      if domain:
        kept_suffix.setdefault(domain, rule)
  for w in sorted(white_domains):
    parent = next((a for a in list(domain_ancestors(w))[1:] if a in kept_suffix), None)
    if parent:
      conflicts.append((w, kept_suffix[parent]))
  kept_networks = [(rule, *ip_network_value(rule)) for rule in kept if ip_network_value(rule) is not None]
  for w in sorted_networks:
    for rule, network, _ in kept_networks:
      if w.version == network.version and w.subnet_of(network) and w != network:
        conflicts.append((str(w), rule))
        break
  return kept, whitelisted, conflicts

def build_output_data(shared, output):
  # 按 output.sources 构建独立数据集；不同输出之间不共享去重、覆盖或统计状态。
  source_rules = set()
  generated_domains = set()
  generated_ips = set()
  greatfire_domains = set()
  sections = []
  whitelist_removed = 0
  whitelist_removed_rules = []
  whitelist_conflicts = []
  domain_whitelist_count = 0
  ip_whitelist_count = 0
  active_sources = []
  for source_type in output["args"]["sources"]:
    source = shared["loaded"].get(source_type)
    if source is None:
      continue
    active_sources.append(source_type)
    if source_type == "gfwlist":
      parser = shared["gfw_parser"]
      domain_blacklist, domain_whitelist, ip_blacklist, ip_whitelist = parser.parse_gfwlist(source["content"])
      stripped = {domain: strip_wildcard(domain) for domain in domain_blacklist if domain}
      for original, fixed in sorted(stripped.items()):
        if "*" in original and original != f"*.{fixed}":
          print(f"[WILDCARD] GFWList {original} -> {fixed or '(dropped)'}")
      generated_domains.update(f"DOMAIN-SUFFIX,{fixed}" for fixed in stripped.values() if fixed)
      generated_ips.update(parser.format_ip_cidr_rules(ip_blacklist))
      white_domains, white_networks = normalize_whitelist(parser, domain_whitelist, ip_whitelist)
      kept, whitelisted, conflicts = apply_whitelist(generated_domains | generated_ips, white_domains, white_networks)
      for rule, cover in whitelisted:
        print(f"[WHITELIST] upstream {rule} -> whitelist: {cover}; upstream rule excluded.")
        whitelist_removed_rules.append((rule, cover))
      source_rules.update(kept)
      whitelist_removed += len(whitelisted)
      whitelist_conflicts.extend(conflicts)
      domain_whitelist_count += len(domain_whitelist)
      ip_whitelist_count += len(ip_whitelist)
    elif source_type == "greatfire":
      shared["greatfire_parser"].API_URL = source["config"]["args"]["uri"]
      domains = shared["greatfire_parser"].parse_greatfire()
      current = {f"DOMAIN-SUFFIX,{domain}" for domain in domains}
      greatfire_domains.update(current)
      source_rules.update(current)
    elif source_type not in ("custom_proxy", "custom_direct"):
      parser = shared["parsers"][source["parser"]]
      rules = parser.parse_rule_list(source["content"], format=source["format"])
      source_rules.update(rules)
    elif source_type in ("custom_proxy", "custom_direct"):
      parsed_sections = parse_sections(source["lines"])
      for section in parsed_sections:
        section["source_type"] = source_type
      sections.extend(parsed_sections)
    else:
      raise ValueError(f"Unsupported input type: {source_type}")
  invalid = [(section["header"] or "(未分组)", rule) for section in sections for rule in section["rules"] if not is_valid_rule(rule)]
  for section_name, rule in invalid:
    print(f"::warning title=无效规则::{section_name} 中的 \"{rule}\" 不是合法的 “类型,值” 格式，已原样置于该分组顶部，不参与排序、去重和统计。")
  output_path = output["_path"]
  return {
    "paths": {"output": output_path},
    "old_lines": output_path.read_text(encoding="utf-8-sig").splitlines() if output_path.exists() else [],
    "generated_domains": generated_domains,
    "generated_ips": generated_ips,
    "greatfire_domains": greatfire_domains,
    "gfw_raw_rules": source_rules,
    "whitelist_removed": whitelist_removed,
    "whitelist_removed_rules": whitelist_removed_rules,
    "whitelist_conflicts": whitelist_conflicts,
    "domain_whitelist_count": domain_whitelist_count,
    "ip_whitelist_count": ip_whitelist_count,
    "sections": sections,
    "invalid": invalid,
    "active_sources": active_sources,
    "output_type": output["type"],
  }


# 模块三：规则合并
def merge_rules(data):
  entries = []
  for section_index, section in enumerate(data["sections"]):
    for rule_index, rule in enumerate(section["rules"]):
      entries.append({"rule": rule, "source": section["header"] or "(未分组)", "section": section_index, "index": rule_index, "valid": is_valid_rule(rule)})
  data["entries"] = entries
  return data

# 模块四：规则去重与覆盖
def find_suffix_cover(rule, suffixes):
  # 返回能覆盖该规则的最短后缀，找不到返回 None。
  kind, _ = split_rule(rule)
  domain = domain_value(rule)
  if kind not in ("DOMAIN", "DOMAIN-SUFFIX") or domain is None:
    return None
  matches = [s for s in suffixes if domain_covered(kind, domain, s)]
  return min(matches, key=lambda s: (len(s), natural_key(s))) if matches else None

def reduce_gfw_rules(rules, conflicts=None):
  # 清理上游规则内部的重复及被覆盖的规则，并记录被移除项与实际保留项。
  unique = {}
  for rule in sorted(rules, key=sort_key):
    rule = rule.strip()
    if not rule:
      continue
    key = canonical_key(rule)
    if key in unique:
      if conflicts is not None:
        conflicts.append({"type": "UPSTREAM_DUPLICATE", "rule": rule, "other": unique[key], "source": "上游", "other_source": "上游", "action": "重复规则已移除，保留首次出现的规则"})
    else:
      unique[key] = rule
  entries = list(unique.values())
  suffixes = {domain_value(rule) for rule in entries if split_rule(rule)[0] == "DOMAIN-SUFFIX" and domain_value(rule)}
  kept = []
  for rule in entries:
    suffix = find_suffix_cover(rule, suffixes)
    if suffix:
      cover = next((item for item in entries if split_rule(item)[0] == "DOMAIN-SUFFIX" and domain_value(item) == suffix), None)
      if conflicts is not None:
        conflicts.append({"type": "UPSTREAM_COVERED", "rule": rule, "other": cover or f"DOMAIN-SUFFIX,{suffix}", "source": "上游", "other_source": "上游", "action": "被上游域名后缀规则覆盖，已移除"})
    else:
      kept.append(rule)
  networks = [(rule, *ip_network_value(rule)) for rule in kept if ip_network_value(rule) is not None]
  remove = set()
  for rule, network, options in networks:
    covers = [(other, other_rule) for other_rule, other, other_options in networks if rule != other_rule and ip_covered(network, options, other, other_options) and (network != other or canonical_key(rule) != canonical_key(other_rule))]
    if covers:
      _, cover = min(covers, key=lambda pair: pair[0].num_addresses)
      remove.add(rule)
      if conflicts is not None:
        conflicts.append({"type": "UPSTREAM_COVERED", "rule": rule, "other": cover, "source": "上游", "other_source": "上游", "action": "被上游 IP 网段覆盖，已移除"})
  return [rule for rule in kept if rule not in remove]

def log_removed(rule, source, reason, cover, cover_source, conflicts=None):
  print(f"[{reason}] custom {source}: {rule} -> {cover_source}: {cover}; custom rule removed.")
  if conflicts is not None:
    conflicts.append({"type": reason, "rule": rule, "other": cover, "source": source, "other_source": cover_source, "action": "冲突规则已移除，保留覆盖规则或先出现规则"})

def deduplicate_rules(data):
  # 上游优先；自定义规则之间按分组整体判断覆盖；完全重复时保留先出现者。
  data["conflicts"] = []
  gfw_rules = reduce_gfw_rules(data["gfw_raw_rules"], data["conflicts"])
  data["gfw_rules"] = gfw_rules
  gfw_keys = {}
  for rule in gfw_rules:
    gfw_keys.setdefault(canonical_key(rule), rule)
  gfw_suffixes = {domain_value(rule) for rule in gfw_rules if split_rule(rule)[0] == "DOMAIN-SUFFIX" and domain_value(rule)}
  gfw_networks = [(rule, *ip_network_value(rule)) for rule in gfw_rules if ip_network_value(rule) is not None]
  entries = data["entries"]
  removed = set()
  # 第一轮：上游规则优先
  for i, item in enumerate(entries):
    if not item["valid"]:
      continue
    rule = item["rule"]
    key = canonical_key(rule)
    if key in gfw_keys:
      log_removed(rule, item["source"], "DUPLICATE", gfw_keys[key], "Upstream", data["conflicts"])
      removed.add(i)
      continue
    suffix = find_suffix_cover(rule, gfw_suffixes)
    if suffix:
      cover = next(r for r in gfw_rules if split_rule(r)[0] == "DOMAIN-SUFFIX" and domain_value(r) == suffix)
      log_removed(rule, item["source"], "COVERED", cover, "Upstream", data["conflicts"])
      removed.add(i)
      continue
    info = ip_network_value(rule)
    if info:
      network, options = info
      covers = [(parent_network, parent_rule) for parent_rule, parent_network, parent_options in gfw_networks if ip_covered(network, options, parent_network, parent_options)]
      if covers:
        _, cover = min(covers, key=lambda pair: pair[0].num_addresses)
        log_removed(rule, item["source"], "COVERED", cover, "Upstream", data["conflicts"])
        removed.add(i)
  # 第二轮：自定义分组整体参与覆盖判断
  suffix_entries = [(i, item, domain_value(item["rule"])) for i, item in enumerate(entries) if i not in removed and item["valid"] and split_rule(item["rule"])[0] == "DOMAIN-SUFFIX" and domain_value(item["rule"])]
  network_entries = [(i, item, *ip_network_value(item["rule"])) for i, item in enumerate(entries) if i not in removed and item["valid"] and ip_network_value(item["rule"]) is not None]
  for i, item in enumerate(entries):
    if i in removed or not item["valid"]:
      continue
    rule = item["rule"]
    kind, _ = split_rule(rule)
    domain = domain_value(rule)
    if kind in ("DOMAIN", "DOMAIN-SUFFIX") and domain:
      candidates = [(j, parent, suffix) for j, parent, suffix in suffix_entries if j != i and domain_covered(kind, domain, suffix)]
      if candidates:
        _, parent, _ = min(candidates, key=lambda row: (len(row[2]), row[1]["section"], row[1]["index"]))
        log_removed(rule, item["source"], "COVERED", parent["rule"], f"custom {parent['source']}", data["conflicts"])
        removed.add(i)
        continue
    info = ip_network_value(rule)
    if info:
      network, options = info
      candidates = [(j, parent, parent_network) for j, parent, parent_network, parent_options in network_entries if j != i and network != parent_network and ip_covered(network, options, parent_network, parent_options)]
      if candidates:
        _, parent, _ = min(candidates, key=lambda row: (row[2].num_addresses, row[1]["section"], row[1]["index"]))
        log_removed(rule, item["source"], "COVERED", parent["rule"], f"custom {parent['source']}", data["conflicts"])
        removed.add(i)
  # 第三轮：完全重复时保留先出现者
  seen = {}
  for i, item in enumerate(entries):
    if i in removed or not item["valid"]:
      continue
    key = canonical_key(item["rule"])
    if key in seen:
      previous = entries[seen[key]]
      log_removed(item["rule"], item["source"], "DUPLICATE", previous["rule"], f"custom {previous['source']}", data["conflicts"])
      removed.add(i)
    else:
      seen[key] = i
  data["removed"] = removed
  return data

# 模块五：规则排序
def sort_rules(data):
  # 保留自定义分组布局及注释内容，仅对分组内有效规则和上游规则排序。
  body = []
  cursor = 0
  for section in data["sections"]:
    if section["header"] is not None:
      if body:
        body.append("")
      body.append(section["header"])
    body.extend(section.get("comments", []))
    retained = []
    for rule in section["rules"]:
      if cursor not in data["removed"]:
        retained.append(rule)
      cursor += 1
    body.extend(rule for rule in retained if not is_valid_rule(rule))
    body.extend(sorted((rule for rule in retained if is_valid_rule(rule)), key=sort_key))
  if body:
    body.append("")
  body.append("# GFWList + GreatFire")
  body.extend(sorted(data["gfw_rules"], key=sort_key))
  data["body"] = body
  return data

# 模块六：统一冲突报告
def write_rule_conflicts_report(prepared):
  # 单一报告按输出链路和事件类型分组；使用窄屏友好的纯文本列表。
  events = []
  for output, data in prepared:
    output_name = data["paths"]["output"].name
    for event in data.get("conflicts", []):
      events.append({"output": output_name, **event})
    for rule, whitelist in data.get("whitelist_removed_rules", []):
      events.append({"output": output_name, "type": "WHITELIST_FILTER", "rule": rule, "other": whitelist, "source": "上游", "other_source": "GFWList 白名单", "action": "被白名单覆盖，已从上游规则中排除"})
    for whitelist, parent in data.get("whitelist_conflicts", []):
      events.append({"output": output_name, "type": "WHITELIST_NOT_EFFECTIVE", "rule": whitelist, "other": parent, "source": "GFWList 白名单", "other_source": "上游", "action": "白名单条目位于保留的上游父规则之下，无法完全排除"})
    for section in data.get("sections", []):
      for rule in section["rules"]:
        if not is_valid_rule(rule):
          source_type = section.get("source_type", "custom")
          source_label = {"custom_proxy": "自定义代理", "custom_direct": "自定义直连"}.get(source_type, source_type)
          events.append({"output": output_name, "type": "INVALID", "rule": rule, "other": f"分组：{section['header'] or '(未分组)'}", "source": source_label, "other_source": "", "action": "格式无效；原样保留在分组顶部，不参与排序、去重、覆盖判断和统计"})
  report_path = prepared[0][1]["paths"]["output"].parent / "report" / "rule_conflicts.md"
  report_path.parent.mkdir(parents=True, exist_ok=True)
  updated = datetime.now(ZoneInfo("Asia/Shanghai")).strftime("%Y-%m-%d %H:%M:%S")
  type_labels = {
    "DUPLICATE": "完全重复",
    "COVERED": "自定义规则被覆盖",
    "UPSTREAM_DUPLICATE": "上游内部重复",
    "UPSTREAM_COVERED": "上游内部覆盖",
    "WHITELIST_FILTER": "白名单过滤",
    "WHITELIST_NOT_EFFECTIVE": "白名单未生效",
    "INVALID": "格式无效",
  }
  output_labels = {"Proxy.txt": "Proxy", "Direct.txt": "Direct"}
  def compact(value):
    return re.sub(r"\s+", " ", str(value or "")).strip()
  def code(value):
    return "`" + compact(value).replace("`", "\\`") + "`"
  lines = [
    "## 规则冲突报告",
    f"更新：{updated}（北京时间）",
    f"总计：{len(events)} 项",
  ]
  for output, data in prepared:
    output_name = data["paths"]["output"].name
    selected = [event for event in events if event["output"] == output_name]
    counts = Counter(event["type"] for event in selected)
    lines.extend(["", f"### {output_labels.get(output_name, output_name)} · {len(selected)} 项"])
    if not selected:
      lines.append("- 无冲突或无效项")
      continue
    for event_type in sorted(counts):
      lines.extend(["", f"#### {type_labels.get(event_type, event_type)} · {counts[event_type]}"])
      for event in selected:
        if event["type"] != event_type:
          continue
        rule = code(event.get("rule"))
        other = compact(event.get("other"))
        source = compact(event.get("source"))
        action = compact(event.get("action"))
        if event_type in ("DUPLICATE", "COVERED"):
          custom_path = {"Proxy.txt": "Rules/data/proxy.txt", "Direct.txt": "Rules/data/direct.txt"}.get(output_name)
          if custom_path:
            action = f"该自定义规则已从输出中移除，请从 {custom_path} 删除此规则"
        if event_type == "INVALID":
          detail = f"{rule}（{source}；{other}；{action}）"
        else:
          detail = f"{rule} → {code(other)}"
          if source:
            detail += f"（{source}）"
          if action:
            detail += f"；{action}"
        lines.append(f"- {detail}")
  content = "\n".join(lines) + "\n"
  force_update = os.environ.get("FORCE_UPDATE") == "true"
  if report_path.exists() and not force_update:
    old = report_path.read_text(encoding="utf-8")
    if re.sub(r"更新：.*?（北京时间）", "更新：<timestamp>（北京时间）", old) == re.sub(r"更新：.*?（北京时间）", "更新：<timestamp>（北京时间）", content):
      content = old
  if force_update or not report_path.exists() or report_path.read_text(encoding="utf-8") != content:
    report_path.write_text(content, encoding="utf-8", newline="\n")
  summary_path = os.environ.get("GITHUB_STEP_SUMMARY")
  whitelist_conflicts = [
    (output, whitelist, parent)
    for output, data in prepared
    for whitelist, parent in data.get("whitelist_conflicts", [])
  ]
  if summary_path and whitelist_conflicts:
    with open(summary_path, "a", encoding="utf-8") as summary:
      summary.write("## 白名单未生效（需人工复核）\n")
      for output, whitelist, parent in whitelist_conflicts:
        summary.write(f"- {output_labels.get(output['type'], output['type'])}：{code(whitelist)} ← {code(parent)}\n")
      summary.write("\n")
  print(f"Rule conflict and invalid entries: {len(events)}")


# 模块七：文件生成
def write_github_output(line):
  path = os.environ.get("GITHUB_OUTPUT")
  if path:
    with open(path, "a", encoding="utf-8") as output:
      output.write(line + "\n")

def generate_output(data):
  output_path = data["paths"]["output"]
  old_lines = data["old_lines"]
  body = list(data["body"])
  output_name = output_path.name

  # 分组数量统计保留的有效规则及有效的注释式规则标签；普通注释、空行和无效规则不计入。
  section_counts = Counter(
    item["section"]
    for index, item in enumerate(data.get("entries", []))
    if item["valid"] and index not in data.get("removed", set())
  )
  for section_index, section in enumerate(data.get("sections", [])):
    section_counts[section_index] += sum(
      1
      for comment in section.get("comments", [])
      if is_valid_rule(re.sub(r"^#\s*", "", comment.strip()))
    )
  section_headers = [
    (index, section["header"])
    for index, section in enumerate(data.get("sections", []))
    if section["header"] is not None
  ]
  header_cursor = 0
  formatted_body = []
  upstream_count = len(data.get("gfw_rules", []))
  for line in body:
    if header_cursor < len(section_headers) and line == section_headers[header_cursor][1]:
      section_index, section_header = section_headers[header_cursor]
      formatted_body.append(f"{section_header}  {section_counts[section_index]}条")
      header_cursor += 1
    elif line.startswith("# ") and line not in {header for _, header in section_headers} and not re.match(r"^#\s*[A-Z-]+\s*,", line):
      formatted_body.append(f"{line}  {upstream_count}条")
    else:
      formatted_body.append(line)
  body = formatted_body
  if output_name == "Direct.txt" and "GEOIP,CN" in body:
    body.remove("GEOIP,CN")
    while body and not body[-1].strip():
      body.pop()
    body.extend(["", "GEOIP,CN"])

  def rule_list(lines):
    return [line.strip() for line in lines if line.strip() and not line.lstrip().startswith("#")]

  new_order = rule_list(body)
  old_rules = {rule for rule in rule_list(old_lines) if is_valid_rule(rule)}
  new_rules = {rule for rule in new_order if is_valid_rule(rule)}
  added = len(new_rules - old_rules)
  removed_count = len(old_rules - new_rules)
  total_index = next((i for i, line in enumerate(old_lines) if line.startswith("# TOTAL:")), None)
  old_body = old_lines[total_index + 2:] if total_index is not None and total_index + 1 < len(old_lines) else []
  has_metadata = any(line.startswith(f"# NAME: {output_name}") for line in old_lines[:15])
  if old_body == body and has_metadata and os.environ.get("FORCE_UPDATE") != "true":
    write_github_output(f"{data['output_type']}_changed=false")
    print(f"{output_name} unchanged; skip writing.")
    return
  counts = Counter(split_rule(rule)[0] for rule in new_rules)
  header = [
    f"# NAME: {output_name}",
    "# AUTHOR: Z0714Y",
    "# REPO: https://github.com/Z0714Y/Y",
    f"# UPDATED: {datetime.now(ZoneInfo('Asia/Shanghai')).strftime('%Y-%m-%d %H:%M:%S')}",
  ]
  stat_order = ["DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD", "USER-AGENT", "IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP"]
  types = stat_order + sorted(set(counts) - set(stat_order))
  for rule_type in types:
    if counts[rule_type]:
      header.append(f"# {rule_type}: {counts[rule_type]}")
  if added:
    header.append(f"# ADDED: {added}")
  if removed_count:
    header.append(f"# REMOVED: {removed_count}")
  header.extend([f"# TOTAL: {len(new_rules)}", ""])
  output_path.parent.mkdir(parents=True, exist_ok=True)
  output_path.write_text("\n".join(header + body).rstrip() + "\n", encoding="utf-8", newline="\n")
  write_github_output(f"{data['output_type']}_changed=true")
  print(f"Output: {output_path}")
  print(f"Added rules: {added}")
  print(f"Removed rules: {removed_count}")
  print(f"Total unique rules: {len(new_rules)}")


# 主程序入口：按模块一至模块七依次执行
def main():
  shared = read_data()
  if not shared["outputs"]:
    print("No enabled output; nothing to do.")
    return
  prepared = []
  # 先完成全部输出的数据获取、解析、去重和排序，再统一写文件，避免后一个来源解析失败时只更新一半。
  for output in shared["outputs"]:
    data = build_output_data(shared, output)
    if not data["active_sources"]:
      print(f"No enabled input sources for {output['type']}; existing output is left unchanged.")
      continue
    data = merge_rules(data)
    data = deduplicate_rules(data)
    data = sort_rules(data)
    if output["type"] == "direct":
      # GEOIP,CN 固定追加到直连文件末尾，并确保只保留一条。
      data["body"] = [line for line in data["body"] if line.strip() != "GEOIP,CN"]
      data["body"].append("GEOIP,CN")
    upstream_types = [source for source in output["args"]["sources"] if source in shared["loaded"] and source not in ("custom_proxy", "custom_direct")]
    default_labels = {"gfwlist": "GFWList", "greatfire": "GreatFire", "blackmatrix7": "BlackMatrix7"}
    labels = {
      source: shared["inputs"][source].get("label") or default_labels.get(source) or shared["inputs"][source].get("description", source)
      for source in upstream_types
    }
    heading = " + ".join(labels[source] for source in upstream_types) or "Upstream"
    data["body"] = [f"# {heading}" if line == "# GFWList + GreatFire" else line for line in data["body"]]
    prepared.append((output, data))
  if prepared:
    write_rule_conflicts_report(prepared)
  for output, data in prepared:
    generate_output(data)



if __name__ == "__main__":
  main()