import json

import pytest

from feishu_mcp import config


def test_load_config_from_file_and_whitelist(monkeypatch, tmp_path):
    path = tmp_path / "config.json"
    path.write_text(
        json.dumps(
            {
                "default_chat_id": "oc_default",
                "allowed_chat_ids": ["oc_other"],
                "default_folder_token": "fld_default",
                "timeout_seconds": 30,
            }
        ),
        encoding="utf-8",
    )
    monkeypatch.setenv("FEISHU_MCP_CONFIG", str(path))
    for name in (
        "FEISHU_MCP_LARK_CLI",
        "FEISHU_MCP_DEFAULT_CHAT_ID",
        "FEISHU_MCP_ALLOWED_CHAT_IDS",
        "FEISHU_MCP_DEFAULT_FOLDER_TOKEN",
        "FEISHU_MCP_ALLOWED_FOLDER_TOKENS",
    ):
        monkeypatch.delenv(name, raising=False)

    cfg = config.load_config()
    assert cfg.lark_cli == "lark-cli"
    assert cfg.default_chat_id == "oc_default"
    assert cfg.allowed_chat_ids == {"oc_default", "oc_other"}
    assert cfg.resolve_chat_id(None) == "oc_default"
    assert cfg.resolve_chat_id("oc_other") == "oc_other"
    assert cfg.resolve_folder_token(None) == "fld_default"
    assert cfg.public_dict()["timeout_seconds"] == 30

    with pytest.raises(config.ConfigError):
        cfg.resolve_chat_id("oc_not_allowed")
    with pytest.raises(config.ConfigError):
        cfg.resolve_folder_token("fld_not_allowed")


def test_load_config_env_overrides(monkeypatch, tmp_path):
    monkeypatch.setenv("FEISHU_MCP_CONFIG", str(tmp_path / "missing.json"))
    monkeypatch.setenv("FEISHU_MCP_LARK_CLI", "/opt/bin/lark-cli")
    monkeypatch.setenv("FEISHU_MCP_DEFAULT_CHAT_ID", "oc_env")
    monkeypatch.setenv("FEISHU_MCP_ALLOWED_CHAT_IDS", "oc_env,oc_env2")
    monkeypatch.setenv("FEISHU_MCP_DEFAULT_FOLDER_TOKEN", "fld_env")
    monkeypatch.delenv("FEISHU_MCP_ALLOWED_FOLDER_TOKENS", raising=False)

    cfg = config.load_config()
    assert cfg.lark_cli == "/opt/bin/lark-cli"
    assert cfg.allowed_chat_ids == {"oc_env", "oc_env2"}
    assert cfg.allowed_folder_tokens == {"fld_env"}


def test_resolve_without_defaults_allows_no_folder(monkeypatch, tmp_path):
    monkeypatch.setenv("FEISHU_MCP_CONFIG", str(tmp_path / "missing.json"))
    for name in (
        "FEISHU_MCP_DEFAULT_CHAT_ID",
        "FEISHU_MCP_ALLOWED_CHAT_IDS",
        "FEISHU_MCP_DEFAULT_FOLDER_TOKEN",
        "FEISHU_MCP_ALLOWED_FOLDER_TOKENS",
    ):
        monkeypatch.delenv(name, raising=False)
    cfg = config.load_config()
    assert cfg.resolve_folder_token(None) == ""
    with pytest.raises(config.ConfigError):
        cfg.resolve_chat_id(None)
