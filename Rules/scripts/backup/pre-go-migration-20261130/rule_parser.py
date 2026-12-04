#!/usr/bin/env python3
# 通用规则解析器
#
# 用途：
#   解析多个代理客户端及规则集使用的规则格式，并转换为项目统一的标准规则。
#   解析器不绑定特定客户端，输入来源可以是 Loon、Quantumult X、Egern、Shadowrocket、Surge、
#   Stash 等客户端的规则列表。
#
# 支持的标准规则：
#   DOMAIN          精确匹配域名
#   DOMAIN-SUFFIX   匹配域名及其子域名
#   DOMAIN-KEYWORD  域名关键词匹配
#   DOMAIN-WILDCARD Glob 通配符匹配完整域名
#   USER-AGENT      用户代理匹配
#   GEOIP           目标 IP 国家或地区匹配（ISO 3166-1 alpha-2）
#   IP-CIDR         IPv4 地址或网段匹配
#   IP-CIDR6        IPv6 地址或网段匹配
#   IP-ASN          自治系统编号匹配
#
# 客户端类型映射：
#   Quantumult X:
#     host          -> DOMAIN
#     host-suffix   -> DOMAIN-SUFFIX
#     host-keyword  -> DOMAIN-KEYWORD
#     user-agent    -> USER-AGENT
#     ip-cidr       -> IP-CIDR
#     ip6-cidr      -> IP-CIDR6
#     ip-asn        -> IP-ASN
#
# 输入与标准化规则：
#   1. 支持标准的“规则类型,匹配参数,策略,附加参数”格式。
#   2. 只提取规则类型和匹配参数，策略名称及客户端附加参数全部丢弃。
#   3. 裸域名转换为 DOMAIN-SUFFIX；裸 IPv4 / IPv6 地址分别转换为
#      IP-CIDR / IP-CIDR6，并补全为 /32 或 /128。
#   4. 域名使用 IDNA 2008 / UTS #46 转换，ASCII 标签保留原始大小写并验证。
#   5. IP 地址和网段通过 ipaddress 验证并规范化。
#   6. IP-ASN 按客户端语法验证并统一输出为纯数字；UNKNOWN 仅在 Egern、Surge、Stash
#      和 Standard 输入中接受。AS 前缀仅在 Egern / Surge / Standard 中接受。
#   7. GEOIP 按客户端语法验证并转为大写；UNKNOWN 仅在 Egern、Surge、Stash 和 Standard
#      中接受，LAN 仅在 Stash 中接受。普通国家代码只做两字母格式验证，具体代码
#      是否可识别由客户端 GeoIP 数据库决定。
#   8. DOMAIN-WILDCARD 保留原始 Glob 表达式，支持 *、? 和 [...] 字符集合；
#      Loon 额外支持 [!... ] / [^...] 取反字符集合，其他客户端不接受该扩展。
#   9. 空行和以 # 开头的行作为注释；解析结果自动去重。
#
# 异常处理：
#   输入内容类型错误时抛出 TypeError；遇到不支持的规则类型或无效参数时
#   抛出 ValueError，并标明行号。不会静默跳过异常规则，避免源格式变化
#   导致规则意外丢失。
#
# 说明：
#   本解析器只负责规则格式识别、验证和标准化，不负责下载资源、应用白名单、
#   判断规则优先级或生成最终输出文件。

import ipaddress
import re
from functools import partial

import idna  # 运行依赖：idna >= 3.20。

# 不同客户端规则类型到项目标准类型的映射。
RULE_TYPE_MAP = {
  "HOST": "DOMAIN",
  "HOST-SUFFIX": "DOMAIN-SUFFIX",
  "HOST-KEYWORD": "DOMAIN-KEYWORD",
  "HOST-WILDCARD": "DOMAIN-WILDCARD",
  "IP6-CIDR": "IP-CIDR6",
}

# 各输入格式支持的标准规则类型。
COMMON_RULE_TYPES = frozenset({
  "DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD",
  "USER-AGENT", "IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP",
})
DOMAIN_RULE_TYPES = frozenset({
  "DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-WILDCARD",
})

# 客户端规则能力与语法差异集中配置。
CLIENT_CONFIG = {
  "loon": {
    "types": COMMON_RULE_TYPES,
    "error_name": "Loon",
    "allow_wildcard_negation": True,
  },
  "quantumult-x": {
    "types": {
      "HOST", "HOST-SUFFIX", "HOST-KEYWORD", "HOST-WILDCARD",
      "USER-AGENT", "IP-CIDR", "IP6-CIDR", "IP-ASN", "GEOIP",
    },
    "error_name": "Quantumult X",
    "missing_name": "Quantumult X rule",
    "reject_wildcard_classes": {"HOST-WILDCARD"},
  },
  "egern": {
    "types": COMMON_RULE_TYPES,
    "error_name": "Egern",
    "missing_name": "Egern rule",
    "allow_asn_names": True,
    "allow_as_prefix": True,
  },
  "shadowrocket": {
    "types": COMMON_RULE_TYPES,
    "error_name": "Shadowrocket",
    "missing_name": "Shadowrocket rule",
    "reject_wildcard_classes": {"DOMAIN-WILDCARD"},
  },
  "surge": {
    "types": COMMON_RULE_TYPES,
    "error_name": "Surge",
    "missing_name": "Surge rule",
    "allow_geoip_unknown": True,
    "allow_asn_unknown": True,
    "allow_as_prefix": True,
  },
  "stash": {
    "types": COMMON_RULE_TYPES,
    "error_name": "Stash",
    "missing_name": "Stash classical rule",
    "reject_wildcard_classes": {"DOMAIN-WILDCARD"},
    "allow_geoip_lan": True,
    "allow_geoip_unknown": True,
    "allow_asn_unknown": True,
  },
  "standard": {
    "types": COMMON_RULE_TYPES,
    "error_name": "standard",
    "allow_geoip_unknown": True,
    "allow_asn_unknown": True,
    "allow_as_prefix": True,
  },
  "clash": {
    "types": {"DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "IP-CIDR", "IP-CIDR6", "GEOIP"},
    "error_name": "Clash",
    "missing_name": "Clash classical rule",
  },
  "mihomo": {
    "types": COMMON_RULE_TYPES - {"USER-AGENT"},
    "error_name": "Mihomo classical",
    "missing_name": "Mihomo classical rule",
    "wildcard_error_name": "Mihomo",
    "reject_wildcard_classes": {"DOMAIN-WILDCARD"},
  },
}

DOMAIN_LIST_CONFIG = {
  "Stash": {"suffix_prefix": "+.", "reject_dot_prefix": True},
  "Mihomo": {"suffix_prefix": "+.", "dot_prefix": True},
}

# 验证并规范化域名；无效值返回 None。
def normalize_domain(value):
  if not isinstance(value, str):
    return None

  domain = value.strip()
  if not domain or any(char in domain for char in ("/", "\\", ":", "*", "_", ",")):
    return None

  # 允许单个末尾根点；其他异常点号结构直接拒绝，避免改变域名含义。
  if domain.endswith("."):
    domain = domain[:-1]
  if not domain or domain.startswith(".") or domain.endswith(".") or ".." in domain:
    return None

  try:
    ipaddress.ip_address(domain)
    return None
  except ValueError:
    pass

  try:
    # UTS #46 非过渡性映射，并启用 STD3 ASCII 规则。
    encoded = idna.encode(domain, uts46=True, std3_rules=True).decode("ascii")
  except (idna.IDNAError, UnicodeError):
    return None

  # 保留原始 ASCII 标签大小写；Unicode 标签使用规范化 A-label。
  original_labels = domain.split(".")
  encoded_labels = encoded.split(".")
  if len(original_labels) == len(encoded_labels):
    for index, label in enumerate(original_labels):
      if label.isascii():
        encoded_labels[index] = label
    encoded = ".".join(encoded_labels)

  if not encoded or len(encoded) > 253:
    return None

  labels = encoded.split(".")
  if any(not label or len(label) > 63 for label in labels):
    return None

  # UTS #46 映射后再检查一次，防止全角数字等映射成 IP 地址。
  try:
    ipaddress.ip_address(encoded)
    return None
  except ValueError:
    pass

  return encoded

# 规范化并验证 IPv4 或 IPv6 地址/网段。
def normalize_ip(value, version):
  if not isinstance(value, str):
    return None

  try:
    if "/" in value:
      network = ipaddress.ip_network(value, strict=False)
    else:
      address = ipaddress.ip_address(value)
      network = ipaddress.ip_network(
        f"{address}/{32 if address.version == 4 else 128}",
        strict=False,
      )
  except ValueError:
    return None

  if network.version != version:
    return None

  return str(network)

# 验证通用 Glob 域名表达式；拒绝异常点号，不静默改写匹配值。
def normalize_domain_wildcard(value, allow_negation=False):
  if not isinstance(value, str):
    return None

  source = value.strip()
  if not source or any(char.isspace() for char in source):
    return None

  # 逐字符扫描，避免修改 [...] 内部作为普通成员的点号。
  chars = []
  in_set = False
  for char in source:
    if char == "[" and not in_set:
      in_set = True
      chars.append(char)
    elif char == "]" and in_set:
      in_set = False
      chars.append(char)
    elif char == "." and not in_set:
      if not chars or chars[-1] == ".":
        return None
      chars.append(char)
    else:
      chars.append(char)

  if in_set or (chars and chars[-1] == "."):
    return None

  pattern = "".join(chars)
  if not pattern or len(pattern) > 253:
    return None

  allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.-_*?[]"
  if allow_negation:
    allowed += "!^"
  if any(char not in allowed for char in pattern):
    return None

  # 验证字符集合及其中的升序字母/数字范围。
  index = 0
  while index < len(pattern):
    char = pattern[index]
    if char in "]!^":
      return None
    if char != "[":
      index += 1
      continue

    end = pattern.find("]", index + 1)
    if end == -1:
      return None

    expression = pattern[index + 1:end]
    if not expression or "[" in expression:
      return None

    # 仅 Loon 允许字符集合以 ! 或 ^ 开头表示取反。
    if expression.startswith(("!", "^")):
      if not allow_negation:
        return None
      expression = expression[1:]
    if not expression or any(item in "!^" for item in expression):
      return None
    if any(
      item not in "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-"
      for item in expression
    ):
      return None

    range_endpoints = set()
    for position, item in enumerate(expression):
      if item != "-":
        continue
      if position == 0 or position == len(expression) - 1:
        return None

      left = expression[position - 1]
      right = expression[position + 1]
      if not left.isalnum() or not right.isalnum():
        return None
      if left.isdigit() != right.isdigit():
        return None
      if left.isalpha() and left.isupper() != right.isupper():
        return None
      if ord(left.lower()) >= ord(right.lower()):
        return None
      if position - 1 in range_endpoints or position + 1 in range_endpoints:
        return None
      range_endpoints.update((position - 1, position + 1))

    index = end + 1

  return pattern

# 验证 ASN，并统一移除可选的 AS 前缀。
def normalize_asn(value, allow_prefix=True, allow_unknown=True, allow_name=False):
  if not isinstance(value, str):
    return None

  original = value.strip()
  asn = original.upper()
  if asn == "UNKNOWN":
    return "UNKNOWN" if allow_unknown else None
  if asn == "AS":
    return None

  if re.fullmatch(r"AS[0-9]+", asn):
    if not allow_prefix:
      return None
    asn = asn[2:]

  if re.fullmatch(r"[0-9]+", asn):
    asn = asn.lstrip("0") or "0"
    if len(asn) > 10:
      return None

    number = int(asn)
    if not 1 <= number <= 4294967295:
      return None

    return str(number)

  # Egern 允许使用 ASN 所属组织名称；其他格式仍只接受 ASN 数字。
  if allow_name:
    if original and original[0].isalnum() and any(char.isalpha() for char in original):
      if all(char.isalnum() or char in " .,&()'/_-+" for char in original):
        return original

  return None

# 按规则类型验证并生成标准规则。
def normalize_rule(
  rule_type,
  value,
  line_number,
  allow_wildcard_negation=False,
  allow_geoip_lan=False,
  allow_geoip_unknown=False,
  allow_asn_unknown=False,
  allow_as_prefix=True,
  allow_asn_names=False,
):
  if not value:
    raise ValueError(f"Missing rule value at line {line_number}")

  if rule_type in ("DOMAIN", "DOMAIN-SUFFIX"):
    normalized = normalize_domain(value)
    if not normalized:
      raise ValueError(f"Invalid domain at line {line_number}: {value}")
    return f"{rule_type},{normalized}"

  if rule_type == "DOMAIN-WILDCARD":
    pattern = normalize_domain_wildcard(value, allow_negation=allow_wildcard_negation)
    if not pattern:
      raise ValueError(f"Invalid domain wildcard at line {line_number}: {value}")
    return f"{rule_type},{pattern}"

  if rule_type == "DOMAIN-KEYWORD":
    keyword = value.strip()
    if not keyword or any(char.isspace() or char in (",", "\\") for char in keyword):
      raise ValueError(f"Invalid domain keyword at line {line_number}: {value}")
    return f"{rule_type},{keyword}"

  if rule_type == "USER-AGENT":
    user_agent = value.strip()
    if not user_agent or any(char in user_agent for char in ("\\", "\n", "\r")):
      raise ValueError(f"Invalid user-agent at line {line_number}: {value}")
    if "," in user_agent or '"' in user_agent:
      user_agent = '"' + user_agent.replace('"', '""') + '"'
    return f"{rule_type},{user_agent}"

  if rule_type in ("IP-CIDR", "IP-CIDR6"):
    version = 4 if rule_type == "IP-CIDR" else 6
    network = normalize_ip(value, version)
    if not network:
      address_type = "IPv4" if version == 4 else "IPv6"
      raise ValueError(f"Invalid {address_type} address or network at line {line_number}: {value}")
    return f"{rule_type},{network}"

  if rule_type == "IP-ASN":
    asn = normalize_asn(
      value,
      allow_prefix=allow_as_prefix,
      allow_unknown=allow_asn_unknown,
      allow_name=allow_asn_names,
    )
    if not asn:
      raise ValueError(f"Invalid ASN at line {line_number}: {value}")
    return f"{rule_type},{asn}"

  if rule_type == "GEOIP":
    region = value.strip().upper()
    if region == "LAN" and allow_geoip_lan:
      pass
    elif region == "UNKNOWN" and allow_geoip_unknown:
      pass
    elif not re.fullmatch(r"[A-Z]{2}", region):
      raise ValueError(f"Invalid GeoIP country or region code at line {line_number}: {value}")
    return f"{rule_type},{region}"

  raise ValueError(f"Unsupported rule type at line {line_number}: {rule_type}")

# 拆分逗号分隔字段；拒绝匹配值中的引号，避免带逗号的引用字段被错误截断。
def split_rule_fields(line, line_number):
  parts = [part.strip() for part in line.split(",")]
  if len(parts) > 1 and any(quote in parts[1] for quote in ('"', "'")):
    raise ValueError(f"Quoted rule values are not supported at line {line_number}")
  return parts

# 移除 Surge 规则行末注释；引号内部的注释标记作为匹配值保留。
def strip_surge_inline_comment(line):
  quote = None
  at_field_start = True
  index = 0

  while index < len(line):
    char = line[index]
    if quote:
      if char == quote:
        if index + 1 < len(line) and line[index + 1] == quote:
          index += 1
        else:
          quote = None
    elif char == ",":
      at_field_start = True
    elif char.isspace() and at_field_start:
      pass
    elif char in ('"', "'") and at_field_start:
      quote = char
      at_field_start = False
    elif char in ("#", ";") or line.startswith("//", index):
      return line[:index].rstrip()
    else:
      at_field_start = False
    index += 1

  return line.rstrip()

# Standard 格式允许用双引号包裹包含逗号的字段，并以双引号转义双引号。
def split_standard_rule_fields(line, line_number):
  fields = []
  field = []
  quote = False
  closed_quote = False
  index = 0

  while index < len(line):
    char = line[index]
    if quote:
      if char == '"':
        if index + 1 < len(line) and line[index + 1] == '"':
          field.append('"')
          index += 1
        else:
          quote = False
          closed_quote = True
      else:
        field.append(char)
    elif closed_quote:
      if char == ",":
        fields.append("".join(field).strip())
        field = []
        closed_quote = False
      elif not char.isspace():
        raise ValueError(f"Invalid quoted field at line {line_number}")
    elif char == '"' and not "".join(field).strip():
      quote = True
      field = []
    elif char == '"':
      raise ValueError(f"Unexpected quote at line {line_number}")
    elif char == ",":
      fields.append("".join(field).strip())
      field = []
    else:
      field.append(char)
    index += 1

  if quote:
    raise ValueError(f"Unclosed quoted field at line {line_number}")
  fields.append("".join(field).strip())
  return fields

# Surge 支持用单引号或双引号包裹含逗号的匹配值。
def split_surge_rule_fields(line, line_number):
  fields = []
  field = []
  quote = None
  closed_quote = False
  index = 0

  while index < len(line):
    char = line[index]
    if quote:
      if char == quote:
        if index + 1 < len(line) and line[index + 1] == quote:
          field.append(char)
          index += 1
        else:
          quote = None
          closed_quote = True
      else:
        field.append(char)
    elif closed_quote:
      if char == ",":
        fields.append("".join(field).strip())
        fields.append(line[index + 1:].strip())
        return fields
      elif not char.isspace():
        raise ValueError(f"Invalid quoted field at line {line_number}")
    elif char in ('"', "'") and not "".join(field).strip():
      quote = char
      field = []
    elif char == '"':
      raise ValueError(f"Unexpected quote at line {line_number}")
    elif char == "'":
      field.append(char)
    elif char == ",":
      fields.append("".join(field).strip())
      field = []
      if len(fields) == 2:
        fields.append(line[index + 1:].strip())
        return fields
    else:
      field.append(char)
    index += 1

  if quote:
    raise ValueError(f"Unclosed quoted field at line {line_number}")
  fields.append("".join(field).strip())
  return fields

# 按客户端配置解析逗号分隔的规则。
def normalize_client_fields(parts, line_number, client):
  options = CLIENT_CONFIG[client]
  source_type = parts[0].upper()

  if source_type not in options["types"]:
    raise ValueError(
      f"Unsupported {options.get('error_name', client)} rule type "
      f"at line {line_number}: {source_type}"
    )
  if len(parts) < 2 or not parts[1]:
    if "missing_name" in options:
      raise ValueError(
        f"Invalid {options['missing_name']} at line {line_number}: "
        "expected type,value[,policy][,parameters]"
      )
    raise ValueError(f"Missing rule value at line {line_number}")
  if len(parts) > 2 and any(not field.strip() for field in ",".join(parts[2:]).split(",")):
    raise ValueError(f"Empty policy or parameter at line {line_number}")

  if source_type in options.get("reject_wildcard_classes", set()) and any(char in parts[1] for char in "[]"):
    raise ValueError(
      f"Unsupported {options.get('wildcard_error_name', options.get('error_name', client))} "
      f"domain wildcard syntax at line {line_number}: {parts[1]}"
    )

  return normalize_rule(
    RULE_TYPE_MAP.get(source_type, source_type),
    parts[1],
    line_number,
    allow_wildcard_negation=options.get("allow_wildcard_negation", False),
    allow_geoip_lan=options.get("allow_geoip_lan", False),
    allow_geoip_unknown=options.get("allow_geoip_unknown", False),
    allow_asn_unknown=options.get("allow_asn_unknown", False),
    allow_as_prefix=options.get("allow_as_prefix", False),
    allow_asn_names=options.get("allow_asn_names", False),
  )

def parse_client_rule(line, line_number, client):
  return normalize_client_fields(split_rule_fields(line, line_number), line_number, client)

def parse_domain_list_rule(line, line_number, client):
  options = DOMAIN_LIST_CONFIG[client]
  if options.get("reject_dot_prefix") and line.startswith("."):
    raise ValueError(
      f"Invalid {client} domain rule at line {line_number}: "
      "use +. for suffix matching"
    )
  if "," in line:
    message = "one domain per line" if client == "Mihomo" else "one domain or wildcard per line"
    raise ValueError(f"Invalid {client} domain rule at line {line_number}: expected {message}")

  if line.startswith(options["suffix_prefix"]):
    domain = normalize_domain(line[2:])
    if not domain:
      raise ValueError(f"Invalid {client} domain suffix at line {line_number}: {line}")
    return f"DOMAIN-SUFFIX,{domain}"

  if options.get("dot_prefix") and line.startswith("."):
    domain = normalize_domain(line[1:])
    if not domain:
      raise ValueError(f"Invalid Mihomo subdomain rule at line {line_number}: {line}")
    return f"DOMAIN-WILDCARD,*.{domain}"

  if "*" in line or "?" in line:
    if any(char in line for char in "[]"):
      raise ValueError(f"Unsupported {client} domain wildcard syntax at line {line_number}: {line}")
    pattern = normalize_domain_wildcard(line)
    if not pattern:
      raise ValueError(f"Invalid {client} domain wildcard at line {line_number}: {line}")
    return f"DOMAIN-WILDCARD,{pattern}"

  domain = normalize_domain(line)
  if not domain:
    raise ValueError(f"Invalid {client} domain at line {line_number}: {line}")
  return f"DOMAIN,{domain}"

def parse_ipcidr_list_rule(line, line_number, client):
  if "/" not in line:
    raise ValueError(
      f"Invalid {client} IP-CIDR rule at line {line_number}: "
      "CIDR prefix is required"
    )
  if "," in line:
    raise ValueError(
      f"Invalid {client} IP-CIDR rule at line {line_number}: "
      "expected one IP address or network per line"
    )

  version = 6 if ":" in line else 4
  network = normalize_ip(line, version)
  if network:
    return f"{'IP-CIDR6' if version == 6 else 'IP-CIDR'},{network}"

  raise ValueError(f"Invalid {client} IP-CIDR address or network at line {line_number}: {line}")

# 解析 Egern / Surge 共用的规则语法。
def parse_surge_compatible_rule(line, line_number, client):
  line = strip_surge_inline_comment(line)
  parts = split_surge_rule_fields(line, line_number)
  return normalize_client_fields(parts, line_number, client)

# 一、Loon 规则解析
def parse_loon_rule(line, line_number):
  if "," not in line:
    if line.startswith("."):
      domain = normalize_domain(line[1:])
      if not domain:
        raise ValueError(f"Invalid Loon domain suffix at line {line_number}: {line}")
      return f"DOMAIN-SUFFIX,{domain}"

    domain = normalize_domain(line)
    if not domain:
      raise ValueError(f"Invalid Loon domain at line {line_number}: {line}")
    return f"DOMAIN,{domain}"

  parts = split_rule_fields(line, line_number)
  return normalize_client_fields(parts, line_number, "loon")

# 七、Standard 规则解析
def parse_standard_rule(line, line_number):
  if "," not in line:
    domain = normalize_domain(line)
    if domain:
      return f"DOMAIN-SUFFIX,{domain}"

    ipv4 = normalize_ip(line, 4)
    if ipv4:
      return f"IP-CIDR,{ipv4}"

    ipv6 = normalize_ip(line, 6)
    if ipv6:
      return f"IP-CIDR6,{ipv6}"

    raise ValueError(f"Invalid standalone domain or IP at line {line_number}: {line}")

  parts = split_standard_rule_fields(line, line_number)
  if len(parts) != 2:
    raise ValueError(f"Standard rules must contain exactly two fields at line {line_number}")
  return normalize_client_fields(parts, line_number, "standard")

# 输入格式到对应解析函数的统一映射。
FORMAT_PARSERS = {
  "loon": parse_loon_rule,
  "quantumult-x": partial(parse_client_rule, client="quantumult-x"),
  "egern": partial(parse_surge_compatible_rule, client="egern"),
  "shadowrocket": partial(parse_client_rule, client="shadowrocket"),
  "surge": partial(parse_surge_compatible_rule, client="surge"),
  "stash": partial(parse_client_rule, client="stash"),
  "standard": parse_standard_rule,
  "clash": partial(parse_client_rule, client="clash"),
  "mihomo": partial(parse_client_rule, client="mihomo"),
  "mihomo-domain": partial(parse_domain_list_rule, client="Mihomo"),
  "mihomo-ipcidr": partial(parse_ipcidr_list_rule, client="Mihomo"),
  "stash-domain": partial(parse_domain_list_rule, client="Stash"),
  "stash-ipcidr": partial(parse_ipcidr_list_rule, client="Stash"),
}

# 十、统一解析入口
def parse_rule_list(content, format="standard"):
  if not isinstance(content, str):
    raise TypeError("Rule list content must be a string")
  if not isinstance(format, str):
    raise TypeError("Rule list format must be a string")

  content = content.removeprefix("\ufeff")

  # 阶段一：确认调用方指定的输入格式。
  format = format.strip().lower()
  parser = FORMAT_PARSERS.get(format)
  if not parser:
    raise ValueError(f"Unsupported input format: {format}")

  # 阶段二：逐行预处理，调用对应客户端解析函数。
  rules = {}
  for line_number, raw_line in enumerate(content.splitlines(), 1):
    line = raw_line.strip()
    if not line or line.startswith("#"):
      continue
    if format in ("quantumult-x", "surge", "egern") and line.startswith(("//", ";")):
      continue

    rule = parser(line, line_number)
    rule_type, value = rule.split(",", 1)
    if rule_type in DOMAIN_RULE_TYPES:
      key = (rule_type, value.casefold())
    else:
      key = rule
    rules.setdefault(key, rule)

  # 阶段三：统一去重并返回有序规则列表，保留首次出现的原始大小写。
  return list(rules.values())

# 保留旧函数名，兼容后续规则生成脚本的调用接口。
def parse_domain_list(content):
  return parse_rule_list(content, format="loon")