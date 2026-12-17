#!/usr/bin/env python3
"""Generate tianyan-hosts-blacklist.txt from internal/block/defaults.go.

The Go source is the single source of truth for the built-in blocklist. This
script extracts the Sites slice, normalizes it the same way block.normalizeSites
does, and writes the hosts mapping (domain + www.domain -> 127.0.0.1).

Usage:
    python3 scripts/gen-hosts-blacklist.py            # writes ../tianyan-hosts-blacklist.txt
    python3 scripts/gen-hosts-blacklist.py -o out.txt # custom output
"""
import argparse
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(HERE)
SOURCE = os.path.join(ROOT, "internal", "block", "defaults.go")
DEFAULT_OUT = os.path.join(os.path.dirname(ROOT), "tianyan-hosts-blacklist.txt")


def extract_sites(path):
    with open(path, encoding="utf-8") as f:
        src = f.read()
    # Sites: []string{ ... },  —— 取第一个匹配的切片体
    m = re.search(r"Sites:\s*\[\]string\{(.*?)\n\s*\}", src, re.S)
    if not m:
        raise SystemExit("cannot locate Sites slice in " + path)
    # 只取带引号的域名字符串，跳过 // 注释行
    body = re.sub(r"//[^\n]*", "", m.group(1))
    return re.findall(r'"([^"]+)"', body)


def normalize(sites):
    """Mirrors block.normalizeSites: lowercase, strip scheme/wildcard/path."""
    out, seen = [], set()
    for site in sites:
        s = site.strip().lower()
        for p in ("https://", "http://", "*."):
            if s.startswith(p):
                s = s[len(p):]
        s = re.split(r"[/?#]", s)[0].rstrip(".")
        if not s or any(c in s for c in '\\\r\n\t @:'):
            continue
        # 只接受域名形态（含 punycode/中文），拒绝 IP 与畸形标签
        if re.match(r"^\d+\.\d+\.\d+\.\d+$", s):
            continue
        labels = s.split(".")
        if any(not lab or lab.startswith("-") or lab.endswith("-") for lab in labels):
            continue
        if s not in seen:
            seen.add(s)
            out.append(s)
    if len(out) > 500:
        raise SystemExit(f"block.normalizeSites caps at 500 domains, got {len(out)}")
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("-o", "--output", default=DEFAULT_OUT)
    args = ap.parse_args()

    sites = normalize(extract_sites(SOURCE))
    lines = [
        "# TianYan classroom web blacklist (generated from internal/block/defaults.go)",
        "# Review before use. Merge these entries into a test hosts file; do not replace the system hosts file.",
        f"# Domains: {len(sites)}; host mappings: {len(sites) * 2}",
        "",
    ]
    for d in sites:
        lines.append(f"127.0.0.1 {d}")
        lines.append(f"127.0.0.1 www.{d}")
    with open(args.output, "w", encoding="utf-8", newline="\n") as f:
        f.write("\n".join(lines) + "\n")
    print(f"wrote {len(sites)} domains / {len(sites) * 2} mappings -> {args.output}")


if __name__ == "__main__":
    main()
