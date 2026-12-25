"""配置读取：环境变量优先，其次 ~/.config/feishu-mcp/config.json。

飞书应用凭证由 lark-cli 自己管理（~/.lark-cli/config.json 或系统 keychain），
本配置只保存白名单和默认目标，避免重复保存 app_secret。
"""

from __future__ import annotations

import json
import os
from dataclasses import dataclass, field
from pathlib import Path

DEFAULT_CONFIG_PATH = "~/.config/feishu-mcp/config.json"


class ConfigError(RuntimeError):
    """配置缺失或格式错误。"""


@dataclass(frozen=True)
class Config:
    lark_cli: str = "lark-cli"
    default_chat_id: str = ""
    allowed_chat_ids: frozenset[str] = field(default_factory=frozenset)
    default_folder_token: str = ""
    allowed_folder_tokens: frozenset[str] = field(default_factory=frozenset)
    timeout_seconds: int = 60

    def public_dict(self) -> dict:
        return {
            "lark_cli": self.lark_cli,
            "default_chat_id": self.default_chat_id,
            "allowed_chat_ids": sorted(self.allowed_chat_ids),
            "default_folder_token": self.default_folder_token,
            "allowed_folder_tokens": sorted(self.allowed_folder_tokens),
            "timeout_seconds": self.timeout_seconds,
        }

    def resolve_chat_id(self, chat_id: str | None) -> str:
        target = (chat_id or self.default_chat_id or "").strip()
        if not target:
            raise ConfigError(
                "缺少目标 chat_id：请传 chat_id，或配置 default_chat_id"
            )
        if target not in self.allowed_chat_ids:
            raise ConfigError(f"目标 chat_id 不在白名单中: {target}")
        return target

    def resolve_folder_token(self, folder_token: str | None) -> str:
        target = (folder_token or self.default_folder_token or "").strip()
        if not target:
            return ""
        if target not in self.allowed_folder_tokens:
            raise ConfigError(f"目标 folder_token 不在白名单中: {target}")
        return target


def config_path() -> Path:
    raw = os.environ.get("FEISHU_MCP_CONFIG") or DEFAULT_CONFIG_PATH
    return Path(raw).expanduser()


def _clean_list(value: object, name: str) -> list[str]:
    if value is None:
        return []
    if not isinstance(value, list):
        raise ConfigError(f"配置字段 {name} 必须是数组")
    return [str(item).strip() for item in value if str(item).strip()]


def load_config() -> Config:
    data: dict = {}
    path = config_path()
    if path.is_file():
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError) as exc:
            raise ConfigError(f"无法读取配置文件 {path}: {exc}") from exc
        if not isinstance(data, dict):
            raise ConfigError(f"配置文件格式错误 {path}: 顶层必须是对象")

    lark_cli = str(
        os.environ.get("FEISHU_MCP_LARK_CLI") or data.get("lark_cli") or "lark-cli"
    ).strip()
    if not lark_cli:
        raise ConfigError("lark_cli 不能为空")

    default_chat_id = str(
        os.environ.get("FEISHU_MCP_DEFAULT_CHAT_ID")
        or data.get("default_chat_id")
        or ""
    ).strip()
    allowed_chats = set(_clean_list(data.get("allowed_chat_ids"), "allowed_chat_ids"))
    env_allowed_chats = os.environ.get("FEISHU_MCP_ALLOWED_CHAT_IDS")
    if env_allowed_chats:
        allowed_chats = {
            item.strip() for item in env_allowed_chats.split(",") if item.strip()
        }
    if default_chat_id:
        allowed_chats.add(default_chat_id)

    default_folder = str(
        os.environ.get("FEISHU_MCP_DEFAULT_FOLDER_TOKEN")
        or data.get("default_folder_token")
        or ""
    ).strip()
    allowed_folders = set(
        _clean_list(data.get("allowed_folder_tokens"), "allowed_folder_tokens")
    )
    env_allowed_folders = os.environ.get("FEISHU_MCP_ALLOWED_FOLDER_TOKENS")
    if env_allowed_folders:
        allowed_folders = {
            item.strip() for item in env_allowed_folders.split(",") if item.strip()
        }
    if default_folder:
        allowed_folders.add(default_folder)

    try:
        timeout = int(data.get("timeout_seconds") or 60)
    except (TypeError, ValueError) as exc:
        raise ConfigError("timeout_seconds 必须是整数") from exc

    return Config(
        lark_cli=lark_cli,
        default_chat_id=default_chat_id,
        allowed_chat_ids=frozenset(allowed_chats),
        default_folder_token=default_folder,
        allowed_folder_tokens=frozenset(allowed_folders),
        timeout_seconds=max(5, timeout),
    )
