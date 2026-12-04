#!/usr/bin/env python3
import base64
import difflib
import http.server
import json
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
import threading
import urllib.parse

PYTHON_REFERENCE_DIR = "backup/pre-go-migration-20261130"
SCRIPT_FILES = ("rule.py", "rule_parser.py", "gfwlist_parser.py", "greatfire_parser.py")
GREATFIRE_TOTAL = 201
GREATFIRE_RETRY = {}
GREATFIRE_LOCK = threading.Lock()

GFW_LIST = "\n".join([
    "||blocked.example^",
    "@@||allowed.blocked.example^",
    "||*.wild.example^",
    "||192.0.2.1^",
    "@@||198.51.100.0/24^",
    "||203.0.113.0/24^",
    "@@||203.0.113.1^",
    "",
])
FIXTURES = {
    "/gfw": base64.b64encode(GFW_LIST.encode()).decode(),
    "/proxy": "\n".join([
        "DOMAIN-SUFFIX,example.com",
        "DOMAIN,upstream.example.net",
        "IP-CIDR,10.0.0.0/8",
        "IP-ASN,AS123",
        "",
    ]),
    "/direct": "\n".join([
        "DOMAIN-SUFFIX,cn.example",
        "IP-CIDR,192.168.0.0/16",
        "",
    ]),
    "/telegram": "\n".join([
        "192.0.2.0/24",
        "2001:db8::/32",
        "",
    ]),
    "/blackmatrix7": "\n".join([
        "example.com",
        ".sub.example.net",
        "EXAMPLE.COM.",
        "",
    ]),
}
CUSTOM_PROXY = "\n".join([
    "# Custom proxy group",
    "DOMAIN,api.example.com",
    "DOMAIN-SUFFIX,example.org",
    "DOMAIN-SUFFIX,sub.example.org",
    "DOMAIN-SUFFIX,EXAMPLE.ORG.",
    "IP-CIDR,10.1.0.0/16",
    "IP-CIDR,172.16.0.0/16",
    "IP-CIDR,172.16.1.0/24",
    "not a rule",
    "# DOMAIN,comment.example",
    "",
])
CUSTOM_DIRECT = "\n".join([
    "# Custom direct group",
    "DOMAIN,api.cn.example",
    "DOMAIN-SUFFIX,local.example",
    "DOMAIN-SUFFIX,sub.local.example",
    "IP-CIDR,192.168.1.0/24",
    "IP-CIDR,172.20.0.0/16",
    "invalid direct line",
    "",
])

class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        path = self.path.split("?", 1)[0]
        if path == "/greatfire":
            query = urllib.parse.parse_qs(urllib.parse.urlsplit(self.path).query)
            offset = int(query.get("offset", ["0"])[0])
            if offset == 200:
                with GREATFIRE_LOCK:
                    attempts = GREATFIRE_RETRY.get(offset, 0)
                    GREATFIRE_RETRY[offset] = attempts + 1
                if attempts == 0:
                    self.send_response(429)
                    self.send_header("Retry-After", "0")
                    self.send_header("Content-Length", "0")
                    self.end_headers()
                    return
            end = min(offset + 200, GREATFIRE_TOTAL)
            data = json.dumps({
                "total": GREATFIRE_TOTAL,
                "items": [
                    {"registrable": f"gf{index:03d}.example"}
                    for index in range(offset, end)
                ],
            }).encode()
            content_type = "application/json"
        else:
            body = FIXTURES.get(path)
            if body is None:
                self.send_error(404)
                return
            data = body.encode()
            content_type = "text/plain; charset=utf-8"
        self.send_response(200)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, *_):
        pass

def config_for(base_url):
    return {
        "input": [
            {"type": "gfwlist", "enabled": True, "args": {
                "uri": base_url + "/gfw", "parser": "gfwlist_parser"
            }},
            {"type": "greatfire", "enabled": True, "args": {
                "uri": base_url + "/greatfire", "parser": "greatfire_parser"
            }},
            {"type": "fixture_proxy", "enabled": True, "args": {
                "uri": base_url + "/proxy", "parser": "rule_parser", "format": "standard"
            }},
            {"type": "fixture_direct", "enabled": True, "args": {
                "uri": base_url + "/direct", "parser": "rule_parser", "format": "standard"
            }},
            {"type": "telegram_cidr", "enabled": True, "args": {
                "uri": base_url + "/telegram", "parser": "rule_parser", "format": "standard"
            }},
            {"type": "blackmatrix7", "enabled": True, "args": {
                "uri": base_url + "/blackmatrix7", "parser": "rule_parser", "format": "loon"
            }},
            {"type": "custom_proxy", "enabled": True, "args": {"path": "Rules/data/proxy.txt"}},
            {"type": "custom_direct", "enabled": True, "args": {"path": "Rules/data/direct.txt"}},
        ],
        "output": [
            {"type": "proxy", "enabled": True, "args": {
                "path": "Rules/Proxy.txt",
                "sources": ["gfwlist", "greatfire", "fixture_proxy", "telegram_cidr", "custom_proxy"],
            }},
            {"type": "direct", "enabled": True, "args": {
                "path": "Rules/Direct.txt", "sources": ["fixture_direct", "blackmatrix7", "custom_direct"]
            }},
        ],
    }

def prepare_root(repo_root, base_url):
    temp = tempfile.TemporaryDirectory(prefix="rule-parity-")
    root = pathlib.Path(temp.name)
    script_dir = root / "Rules" / "scripts"
    data_dir = root / "Rules" / "data"
    script_dir.mkdir(parents=True)
    data_dir.mkdir(parents=True)
    for name in SCRIPT_FILES:
        shutil.copy2(repo_root / "Rules" / "scripts" / PYTHON_REFERENCE_DIR / name, script_dir / name)
    (script_dir / "config.json").write_text(
        json.dumps(config_for(base_url), ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    (data_dir / "proxy.txt").write_text(CUSTOM_PROXY, encoding="utf-8")
    (data_dir / "direct.txt").write_text(CUSTOM_DIRECT, encoding="utf-8")
    return temp, root

def normalize(text):
    text = re.sub(r"(?m)^# UPDATED: .*$", "# UPDATED: <timestamp>", text)
    text = re.sub(r"(?m)^更新：.*?（北京时间）$", "更新：<timestamp>（北京时间）", text)
    return text

def normalize_rule_file(text):
    lines = normalize(text).splitlines()
    header_index = None
    for index, line in enumerate(lines):
        if line.startswith("# ") and line.endswith("条"):
            header_index = index
    if header_index is not None:
        for old, new in (
            ("gfwlist", "GFWList"),
            ("greatfire", "GreatFire"),
            ("blackmatrix7", "BlackMatrix7"),
            ("telegram_cidr", "Telegram CIDR"),
        ):
            lines[header_index] = lines[header_index].replace(old, new)
        lines[header_index + 1:] = sorted(lines[header_index + 1:])
    return "\n".join(lines)

def compare_file(py_root, go_root, relative, go_relative=None):
    py_path = py_root / relative
    go_path = go_root / (go_relative or relative)
    if relative in ("Rules/Proxy.txt", "Rules/Direct.txt"):
        py_text = normalize_rule_file(py_path.read_text(encoding="utf-8"))
        go_text = normalize_rule_file(go_path.read_text(encoding="utf-8"))
    else:
        py_text = normalize(py_path.read_text(encoding="utf-8"))
        go_text = normalize(go_path.read_text(encoding="utf-8"))
    if py_text != go_text:
        diff = difflib.unified_diff(
            py_text.splitlines(), go_text.splitlines(),
            fromfile="Python/" + relative, tofile="Go/" + relative, lineterm="",
        )
        raise AssertionError("\n".join(diff))

def assert_output_contains(root, relative, expected):
    content = (root / relative).read_text(encoding="utf-8")
    missing = [rule for rule in expected if rule not in content.splitlines()]
    if missing:
        raise AssertionError(f"{relative} is missing expected fixture rules: {missing}")

def main():
    if len(sys.argv) != 2:
        raise SystemExit("usage: rule_parity_test.py /path/to/rule-generator")
    repo_root = pathlib.Path(__file__).resolve().parent.parent.parent
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    base_url = "http://127.0.0.1:" + str(server.server_port)
    py_temp, py_root = prepare_root(repo_root, base_url)
    go_temp, go_root = prepare_root(repo_root, base_url)
    try:
        python_script = py_root / "Rules" / "scripts" / "rule.py"
        with GREATFIRE_LOCK:
            GREATFIRE_RETRY.clear()
        py = subprocess.run(
            [sys.executable, str(python_script)], cwd=py_root,
            text=True, capture_output=True,
        )
        if py.returncode:
            raise RuntimeError("Python generator failed:\n" + py.stdout + py.stderr)
        if GREATFIRE_RETRY.get(200, 0) != 2:
            raise AssertionError("Python GreatFire fixture did not exercise exactly one 429 retry")
        with GREATFIRE_LOCK:
            GREATFIRE_RETRY.clear()
        go = subprocess.run(
            [sys.argv[1]], cwd=go_root, text=True, capture_output=True,
        )
        if go.returncode:
            raise RuntimeError("Go generator failed:\n" + go.stdout + go.stderr)
        for relative in ("Rules/Proxy.txt", "Rules/Direct.txt"):
            if not (go_root / relative).is_file():
                raise RuntimeError(
                    f"Go generator did not create {relative}.\n"
                    + "stdout:\n" + go.stdout + "\nstderr:\n" + go.stderr
                )
        if GREATFIRE_RETRY.get(200, 0) != 2:
            raise AssertionError("Go GreatFire fixture did not exercise exactly one 429 retry")
        for relative in (
            "Rules/Proxy.txt",
            "Rules/Direct.txt",
        ):
            compare_file(py_root, go_root, relative)
        compare_file(
            py_root, go_root,
            "Rules/report/rule_conflicts.md",
            "Rules/reports/rule_conflicts.md",
        )
        assert_output_contains(go_root, "Rules/Proxy.txt", [
            "IP-CIDR,192.0.2.0/24",
            "IP-CIDR6,2001:db8::/32",
            "DOMAIN-SUFFIX,gf200.example",
        ])
        assert_output_contains(go_root, "Rules/Direct.txt", [
            "DOMAIN,example.com",
            "DOMAIN-SUFFIX,sub.example.net",
        ])
        print("Python/Go parity passed: GFWList, GreatFire pagination and 429 retry, standard/Loon parsers, custom rules, outputs and conflict report")
    finally:
        server.shutdown()
        server.server_close()
        py_temp.cleanup()
        go_temp.cleanup()

if __name__ == "__main__":
    main()
