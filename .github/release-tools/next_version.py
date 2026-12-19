#!/usr/bin/env python3
"""根据 Agent 选定的正式发行基线和审查等级，只读计算候选版本。"""
import argparse
import re

LEVELS = ('none', 'patch', 'minor', 'major')
NUMBER = r'(0|[1-9][0-9]*)'
BASE = re.compile(rf'v?{NUMBER}\.{NUMBER}\.{NUMBER}(?:-custom\.[0-9]+)?')


def candidate(base, level):
    major, minor, patch = map(int, base)
    if level == 'major':
        return f'{major + 1}.0.0 需确认'
    if level == 'minor':
        return f'{major}.{minor + 1}.0'
    if level == 'patch':
        return f'{major}.{minor}.{patch + 1}'
    return f'{major}.{minor}.{patch} 不发版'


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument('--base', required=True, action='append',
                        help='正式发行版本：[v]X.Y.Z[-custom.N]')
    parser.add_argument('levels', nargs='+', choices=LEVELS)
    args = parser.parse_args()
    if len(args.base) != 1:
        parser.error('--base 只能指定一次')
    match = BASE.fullmatch(args.base[0])
    if not match:
        parser.error('--base 格式应为 [v]X.Y.Z[-custom.N]')

    level = max(args.levels, key=LEVELS.index)
    try:
        version = candidate(match.groups(), level)
    except ValueError:
        parser.error('--base 数字段过长')
    print(level, version)


if __name__ == '__main__':
    main()
