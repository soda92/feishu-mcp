import asyncio

import pytest

from feishu_mcp import server
from feishu_mcp.config import Config


@pytest.fixture
def cfg():
    return Config(
        lark_cli="lark-cli",
        default_chat_id="oc_default",
        allowed_chat_ids=frozenset({"oc_default", "oc_other"}),
        default_folder_token="fld_default",
        allowed_folder_tokens=frozenset({"fld_default", "fld_other"}),
        timeout_seconds=30,
    )


def test_send_message_uses_bot_and_default_chat(monkeypatch, cfg):
    calls = []

    def fake_run(args, **kwargs):
        calls.append((args, kwargs))
        return {"ok": True, "identity": "bot", "data": {"message_id": "om_1"}}

    monkeypatch.setattr(server, "load_config", lambda: cfg)
    monkeypatch.setattr(server, "run_lark_cli", fake_run)

    result = server.send_message("hello", idempotency_key="k1")
    assert result["data"]["message_id"] == "om_1"
    args, kwargs = calls[0]
    assert args[:6] == [
        "im",
        "+messages-send",
        "--as",
        "bot",
        "--format",
        "json",
    ]
    assert "--chat-id" in args and "oc_default" in args
    assert "--markdown" in args
    assert "--idempotency-key" in args
    assert kwargs["config"] is cfg


def test_send_message_rejects_unlisted_chat(monkeypatch, cfg):
    monkeypatch.setattr(server, "load_config", lambda: cfg)
    with pytest.raises(Exception, match="白名单"):
        server.send_message("hello", chat_id="oc_blocked")


def test_reply_and_docs_commands(monkeypatch, cfg):
    calls = []

    def fake_run(args, **kwargs):
        calls.append((args, kwargs))
        return {"ok": True, "identity": "bot", "data": {}}

    monkeypatch.setattr(server, "load_config", lambda: cfg)
    monkeypatch.setattr(server, "run_lark_cli", fake_run)

    server.reply_to_message("om_root", "reply", markdown=False)
    assert "--text" in calls[-1][0]
    assert "--reply-in-thread" in calls[-1][0]

    server.create_docx("Postmortem", "# Title\n")
    create_args, create_kwargs = calls[-1]
    assert create_args[:7] == [
        "docs",
        "+create",
        "--as",
        "bot",
        "--title",
        "Postmortem",
        "--doc-format",
    ]
    assert "--parent-token" in create_args
    assert "fld_default" in create_args
    assert create_kwargs["stdin_text"] == "# Title\n"

    server.append_docx_markdown("docx_1", "more")
    update_args, update_kwargs = calls[-1]
    assert update_args[:4] == ["docs", "+update", "--as", "bot"]
    assert "append" in update_args
    assert update_kwargs["stdin_text"] == "more"


def test_mcp_server_registers_tools():
    tools = asyncio.run(server.mcp.list_tools())
    names = {tool.name for tool in tools}
    assert {
        "lark_status",
        "send_message",
        "reply_to_message",
        "create_docx",
        "append_docx_markdown",
    } <= names
