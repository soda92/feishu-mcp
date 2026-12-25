"""feishu-mcp 命令行入口。"""

from __future__ import annotations

import argparse
import json
import sys

from .config import ConfigError, load_config
from .runner import LarkCliError, run_lark_cli
from .server import mcp


def _check() -> int:
    try:
        cfg = load_config()
    except ConfigError as exc:
        print(f"配置错误: {exc}", file=sys.stderr)
        return 1
    print("config:", json.dumps(cfg.public_dict(), ensure_ascii=False))
    try:
        status = run_lark_cli(["whoami"], config=cfg)
    except LarkCliError as exc:
        print(f"lark-cli 检查失败: {exc}", file=sys.stderr)
        return 1
    print(
        "lark-cli: identity={} available={} tokenStatus={}".format(
            status.get("identity", ""),
            status.get("available", False),
            status.get("tokenStatus", ""),
        )
    )
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="feishu-mcp",
        description="Feishu 消息与云文档 MCP 服务（lark-cli 后端）",
    )
    sub = parser.add_subparsers(dest="command")
    sub.add_parser("serve", help="启动 MCP stdio 服务（默认）")
    sub.add_parser("check", help="检查配置与 lark-cli bot 身份")
    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    if args.command == "check":
        return _check()
    mcp.run(transport="stdio")
    return 0


if __name__ == "__main__":
    sys.exit(main())
