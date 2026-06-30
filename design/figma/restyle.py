#!/usr/bin/env python3
"""
restyle.py — Figma 代码主色调整（橙→紫）

策略：
1. 直接读 Figma 现状（fix_brand 已经把 theme.css 改成紫色 token）
2. 替换硬编码 hex 为 var(--xxx)，自动跟随 Dark/Light 模式
3. 替换渐变中的硬编码颜色
4. 替换 rgba 中的橙色
5. 不动 Alert/Error 等非主色（保留 destructive 红/警告黄/成功绿）
"""

import os
import re
import sys
from pathlib import Path

ROOT = Path(r"E:\ai-agent\projects\duiyou\design\figma\src")
EXTS = {".tsx", ".ts", ".jsx", ".js", ".css"}

# 颜色映射表（按优先级匹配，长的先匹配避免误替换）
# 渐变映射（精确字符串）
GRADIENTS = {
    # 旧：linear-gradient(135deg, #FF7A3D 0%, #FF4D8D 100%)
    # 1) Brand gradient (主品牌渐变)
    "linear-gradient(135deg, #FF7A3D 0%, #FF4D8D 100%)": "var(--brand-gradient)",
    "linear-gradient(135deg, #FF7A3D 0%, #FF4D8D 0%)": "var(--brand-gradient)",
    "linear-gradient(90deg, #FF7A3D, #FF4D8D)": "var(--brand-gradient)",
    "linear-gradient(90deg, #FF7A3D 0%, #FF4D8D 100%)": "var(--brand-gradient)",
    # 2) TabBar 等的渐变
    "linear-gradient(135deg, #FF6B2C, #E03131)": "var(--brand-gradient)",
    # Avatar 中多色渐变（保留多色，因为 Avatar 是装饰性的）
    # 但主橙色第一个还是改
    "linear-gradient(135deg, #FF7A3D 0%, #1FAA59 0%)": "var(--brand-gradient)",  # 跳过
}

# 单色映射
COLORS = {
    # 旧主色 → token（自动跟随主题）
    "#FF7A3D": "var(--primary)",
    "#FF6B2C": "var(--primary)",
    "#E85D1F": "var(--primary)",
    "#B8451A": "var(--accent-foreground)",
    "#FF4D8D": "var(--brand-700)",
    "#FFA86A": "var(--brand-300)",
    "#FFB47A": "var(--brand-300)",
    "#FFE3CC": "var(--brand-100)",
    "#FFF4EB": "var(--brand-50)",
    # rgba 中的橙色 (255,122,61, ...) → 紫色 (139,92,246, ...)
    "rgba(255,122,61": "rgba(139,92,246",
    "rgba(255,77,141": "rgba(124,58,237",  # 0xFF4D8D = 255,77,141 → 紫色
    # 旧的 brand 背景（light/dark 反了）
    "#3A2415": "var(--brand-100)",  # dark brand-100
    "#2A1A0E": "var(--brand-50)",   # dark brand-50
}

# 跳过（保留原色）：错误色/警告色/成功色/非品牌色
SKIP_COLORS = {
    "#E03131",  # destructive 旧版
    "#FF5A5A",  # destructive dark
    "#F87171",  # destructive dark 2
    "#1FAA59",  # success 旧版
    "#2BD171",  # success dark
    "#10B981",  # success
    "#059669",  # success light
    "#F59E0B",  # warning
    "#D97706",  # warning light
    "#FBB040",  # warning dark
    "#1C7ED6",  # info
    "#4DABF7",  # info dark
    "#60A5FA",  # info dark 2
    "#2563EB",  # info light
    "#C92A2A",  # crisis
    "#FF4D4D",  # crisis dark
    "#F472B6",  # chart-5
    "#DB2777",  # chart-5 light
    "#EC4899",  # chart-5
    "#6366F1",  # blue gradient 中间色（保留，是紫色）
    "#4F46E5",  # blue gradient end
    "#0D9488",  # green gradient end
    "#047857",  # green gradient end light
    "#8B5CF6",  # 已经是紫色（保留）
    "#7C3AED",  # 已经是紫色
    "#6D28D9",  # 已经是紫色 hover
    "#A78BFA",  # 已经是紫色 brand-300
    "#C4B5FD",  # 已经是紫色 brand-200
    "#EDE9FE",  # 已经是紫色 brand-100
    "#F5F3FF",  # 已经是紫色 brand-50
    "#2E1F47",  # 已经是紫色 brand-100 dark
    "#1E1633",  # 已经是紫色 brand-50 dark
    "#5B21B6",  # 已经是紫色 accent
}

def should_process_file(path: Path) -> bool:
    return path.suffix in EXTS and path.is_file()

def process_content(content: str) -> tuple[str, dict]:
    """处理内容，返回新内容和变更统计"""
    changes = {}
    
    # 1. 先处理精确的渐变（最长的先匹配）
    for old, new in sorted(GRADIENTS.items(), key=lambda x: -len(x[0])):
        count = content.count(old)
        if count:
            content = content.replace(old, new)
            changes[f"GRADIENT:{old[:30]}..."] = count
    
    # 2. 处理单色 hex
    for old, new in COLORS.items():
        count = content.count(old)
        if count:
            content = content.replace(old, new)
            changes[f"COLOR:{old}"] = count
    
    return content, changes

def main():
    total_files = 0
    changed_files = 0
    total_changes = 0
    all_changes = {}
    
    for root, dirs, files in os.walk(ROOT):
        for fname in files:
            fpath = Path(root) / fname
            if not should_process_file(fpath):
                continue
            total_files += 1
            
            try:
                content = fpath.read_text(encoding="utf-8")
            except UnicodeDecodeError:
                try:
                    content = fpath.read_text(encoding="gbk")
                except:
                    print(f"  [SKIP] {fpath}: encoding error")
                    continue
            
            new_content, changes = process_content(content)
            
            if changes:
                changed_files += 1
                fpath.write_text(new_content, encoding="utf-8")
                file_changes = sum(changes.values())
                total_changes += file_changes
                for k, v in changes.items():
                    all_changes[k] = all_changes.get(k, 0) + v
                print(f"  [CHANGED] {fpath.relative_to(ROOT.parent)}: {file_changes} changes")
    
    print(f"\n=== Summary ===")
    print(f"Total files scanned: {total_files}")
    print(f"Files changed: {changed_files}")
    print(f"Total replacements: {total_changes}")
    print(f"\nTop changes:")
    for k, v in sorted(all_changes.items(), key=lambda x: -x[1])[:15]:
        print(f"  {k}: {v}")

if __name__ == "__main__":
    main()
