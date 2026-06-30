#!/usr/bin/env python3
"""
Figma Variables vs design-system.md Token 差异校验脚本

用法：
  1. 从 Figma 导出 Variables JSON：Figma → Plugins → Design Tokens → Export
  2. 运行：python harness/diff-design-tokens.py --figma figma-tokens.json --spec design/design-system.md

检查项：
  - Token 名称是否在 Figma 和 design-system.md 中一致
  - Token 的 Light/Dark 值是否一致
  - Figma 独有但 spec 缺失的 Token（可能遗漏文档）
  - Spec 独有但 Figma 缺失的 Token（可能遗漏制作）

输出：
  - 差异报告，按严重度排序（ERROR > WARNING > INFO）
  - 退出码：0=无差异，1=有WARNING，2=有ERROR
"""

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Dict, List, Tuple


# ── 解析 design-system.md 中的 Token ──────────────────────────────

def parse_design_system(spec_path: str) -> Dict[str, Dict[str, str]]:
    """
    从 design-system.md 中提取所有 Token 定义。
    返回格式：{token_name: {"light": "#HEX", "dark": "#HEX"}}
    """
    tokens = {}
    content = Path(spec_path).read_text(encoding="utf-8")

    # 匹配表格行：| `--token-name` | light_value | dark_value | description |
    table_pattern = re.compile(
        r'\|\s*`(--[\w-]+)`\s*\|'
        r'\s*([^|]+?)\s*\|'
        r'\s*([^|]+?)\s*\|'
    )
    for match in table_pattern.finditer(content):
        name = match.group(1)
        light = match.group(2).strip()
        dark = match.group(3).strip()
        # 跳过"用途"列和其他非值行
        if light in ("Light", "Token", "值", "用途", "使用场景", "说明"):
            continue
        # 跳过纯描述行
        if any(kw in light.lower() for kw in ("用途", "场景", "使用", "说明", "渐变", "linear-gradient")):
            tokens[name] = {"light": light, "dark": dark}
        else:
            tokens[name] = {"light": light, "dark": dark}

    # 同时解析渐变 Token（在注释行中）
    gradient_pattern = re.compile(
        r'\|\s*`(--[\w-]+)`\s*\|'
        r'\s*(linear-gradient\([^)]+\))\s*\|'
        r'\s*([^|]+?)\s*\|'
    )
    for match in gradient_pattern.finditer(content):
        name = match.group(1)
        light = match.group(2).strip()
        dark = match.group(3).strip()
        if name not in tokens:
            tokens[name] = {"light": light, "dark": dark}

    return tokens


# ── 解析 Figma Variables JSON ────────────────────────────────────

def parse_figma_variables(figma_path: str) -> Dict[str, Dict[str, str]]:
    """
    从 Figma Design Tokens 导出 JSON 中提取 Token。
    支持的格式：
      - Style Dictionary 格式（推荐）
      - Figma Tokens 插件格式
      - 自定义 JSON（{ "token-name": { "$value": "#HEX", "$type": "color" } }）
    """
    tokens = {}
    data = json.loads(Path(figma_path).read_text(encoding="utf-8"))

    def _extract(obj, prefix=""):
        if isinstance(obj, dict):
            # Style Dictionary 格式：{ "value": "...", "type": "color" }
            if "$value" in obj:
                key = prefix.rstrip(".")
                if key:
                    tokens[key] = {"value": obj["$value"]}
                return
            # 嵌套结构
            for k, v in obj.items():
                new_prefix = f"{prefix}{k}." if prefix else f"{k}."
                _extract(v, new_prefix)

    _extract(data)

    # 转换为统一格式：将嵌套 key 转为 --kebab-case
    normalized = {}
    for key, val in tokens.items():
        # 如 "brand.500" → "--brand-500"
        token_name = "--" + key.replace(".", "-")
        normalized[token_name] = {"light": val.get("value", ""), "dark": ""}

    return normalized


# ── 差异比较 ────────────────────────────────────────────────────

def diff_tokens(
    spec: Dict[str, Dict[str, str]],
    figma: Dict[str, Dict[str, str]]
) -> List[Tuple[str, str, str]]:
    """
    比较两组 Token，返回差异列表。
    每条差异：(严重度, Token名, 描述)
    """
    issues = []
    spec_names = set(spec.keys())
    figma_names = set(figma.keys())

    # Spec 有但 Figma 缺失
    for name in sorted(spec_names - figma_names):
        issues.append(("ERROR", name, f"Spec 中定义了 {name}，但 Figma 中缺失"))

    # Figma 有但 Spec 缺失
    for name in sorted(figma_names - spec_names):
        issues.append(("WARNING", name, f"Figma 中定义了 {name}，但 design-system.md 中缺失"))

    # 两者都有，但值不一致
    for name in sorted(spec_names & figma_names):
        s = spec[name]
        f = figma[name]
        # 比较 Light 值
        s_light = s.get("light", "").strip().upper()
        f_light = f.get("light", "").strip().upper()
        if s_light and f_light and s_light != f_light:
            issues.append((
                "ERROR", name,
                f"Light 值不一致 — Spec: {s['light']} | Figma: {f['light']}"
            ))
        # 比较 Dark 值
        s_dark = s.get("dark", "").strip().upper()
        f_dark = f.get("dark", "").strip().upper()
        if s_dark and f_dark and s_dark != f_dark:
            issues.append((
                "ERROR", name,
                f"Dark 值不一致 — Spec: {s['dark']} | Figma: {f['dark']}"
            ))

    return issues


# ── 主入口 ──────────────────────────────────────────────────────

def main():
    parser = argparse.ArgumentParser(
        description="Figma Variables vs design-system.md Token 差异校验"
    )
    parser.add_argument(
        "--figma", required=True,
        help="Figma Variables 导出 JSON 文件路径"
    )
    parser.add_argument(
        "--spec", default="design/design-system.md",
        help="design-system.md 文件路径（默认 design/design-system.md）"
    )
    parser.add_argument(
        "--output", "-o",
        help="输出报告文件路径（默认 stdout）"
    )
    args = parser.parse_args()

    # 解析
    spec_tokens = parse_design_system(args.spec)
    figma_tokens = parse_figma_variables(args.figma)

    print(f"✓ Spec 解析：{len(spec_tokens)} 个 Token")
    print(f"✓ Figma 解析：{len(figma_tokens)} 个 Token")
    print()

    # 差异比较
    issues = diff_tokens(spec_tokens, figma_tokens)

    errors = [i for i in issues if i[0] == "ERROR"]
    warnings = [i for i in issues if i[0] == "WARNING"]

    # 输出报告
    report_lines = []
    report_lines.append("=" * 60)
    report_lines.append("Figma ↔ design-system.md Token 差异报告")
    report_lines.append("=" * 60)
    report_lines.append(f"Spec Token 数：{len(spec_tokens)}")
    report_lines.append(f"Figma Token 数：{len(figma_tokens)}")
    report_lines.append(f"ERROR：{len(errors)}")
    report_lines.append(f"WARNING：{len(warnings)}")
    report_lines.append("=" * 60)
    report_lines.append("")

    if errors:
        report_lines.append("## ERROR（必须修复）")
        report_lines.append("")
        for severity, name, desc in errors:
            report_lines.append(f"  [{severity}] {name}")
            report_lines.append(f"           {desc}")
        report_lines.append("")

    if warnings:
        report_lines.append("## WARNING（建议修复）")
        report_lines.append("")
        for severity, name, desc in warnings:
            report_lines.append(f"  [{severity}] {name}")
            report_lines.append(f"           {desc}")
        report_lines.append("")

    if not issues:
        report_lines.append("✅ 所有 Token 一致，无差异。")
        report_lines.append("")

    report = "\n".join(report_lines)

    if args.output:
        Path(args.output).write_text(report, encoding="utf-8")
        print(f"报告已写入：{args.output}")
    else:
        print(report)

    # 退出码
    if errors:
        sys.exit(2)
    elif warnings:
        sys.exit(1)
    else:
        sys.exit(0)


if __name__ == "__main__":
    main()