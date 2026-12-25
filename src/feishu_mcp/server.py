"""Feishu MCP 工具定义（薄封装 lark-cli，固定 bot 身份与目标白名单）。"""

from __future__ import annotations

from typing import Any

from mcp.server.mcpserver import MCPServer

from . import __version__
from .config import Config, load_config
from .runner import LarkCliError, run_lark_cli

mcp = MCPServer(
    name="feishu-mcp",
    version=__version__,
    instructions=(
        "Bot-identity Feishu tools backed by lark-cli. Use send_message to post "
        "to an allowed group chat, reply_to_message to keep thread context, "
        "create_docx to create a Feishu document from Markdown, and "
        "append_docx_markdown to append to an existing document. All calls "
        "force --as bot and only target configured chat/folder whitelists."
    ),
)


def _cfg() -> Config:
    return load_config()


def _content_args(text: str, markdown: bool) -> list[str]:
    return ["--markdown" if markdown else "--text", text]


@mcp.tool()
def lark_status() -> dict:
    """Show configured whitelist summary and current lark-cli bot identity."""
    cfg = _cfg()
    whoami = run_lark_cli(["whoami"], config=cfg)
    return {
        "config": cfg.public_dict(),
        "lark_cli": {
            "identity": whoami.get("identity", ""),
            "available": whoami.get("available", False),
            "token_status": whoami.get("tokenStatus", ""),
            "message": whoami.get("message", ""),
        },
    }


@mcp.tool()
def send_message(
    text: str,
    chat_id: str | None = None,
    markdown: bool = True,
    idempotency_key: str | None = None,
) -> dict:
    """Send a message to an allowed Feishu group chat as the bot.

    - chat_id defaults to default_chat_id; must be in allowed_chat_ids.
    - markdown=True uses --markdown (recommended for reports/links); False uses --text.
    """
    cfg = _cfg()
    target_chat = cfg.resolve_chat_id(chat_id)
    args = [
        "im",
        "+messages-send",
        "--as",
        "bot",
        "--format",
        "json",
        "--chat-id",
        target_chat,
        *_content_args(text, markdown),
    ]
    if idempotency_key:
        args += ["--idempotency-key", idempotency_key]
    return run_lark_cli(args, config=cfg)


@mcp.tool()
def reply_to_message(
    message_id: str,
    text: str,
    markdown: bool = True,
    reply_in_thread: bool = True,
    idempotency_key: str | None = None,
) -> dict:
    """Reply to a Feishu message, keeping topic/thread context."""
    cfg = _cfg()
    message_id = (message_id or "").strip()
    if not message_id:
        raise LarkCliError("message_id 不能为空")
    args = [
        "im",
        "+messages-reply",
        "--as",
        "bot",
        "--format",
        "json",
        "--message-id",
        message_id,
        *_content_args(text, markdown),
    ]
    if reply_in_thread:
        args.append("--reply-in-thread")
    if idempotency_key:
        args += ["--idempotency-key", idempotency_key]
    return run_lark_cli(args, config=cfg)


@mcp.tool()
def create_docx(
    title: str,
    markdown: str,
    folder_token: str | None = None,
) -> dict:
    """Create a Feishu docx from Markdown as the bot.

    The target folder defaults to default_folder_token and must be whitelisted;
    if no folder is configured, the document is created in the bot's root space.
    """
    cfg = _cfg()
    target_folder = cfg.resolve_folder_token(folder_token)
    args = [
        "docs",
        "+create",
        "--as",
        "bot",
        "--title",
        title,
        "--doc-format",
        "markdown",
        "--content",
        "-",
    ]
    if target_folder:
        args += ["--parent-token", target_folder]
    return run_lark_cli(args, config=cfg, stdin_text=markdown)


@mcp.tool()
def append_docx_markdown(document_id: str, markdown: str) -> dict:
    """Append Markdown content to the end of an existing Feishu document."""
    cfg = _cfg()
    document_id = (document_id or "").strip()
    if not document_id:
        raise LarkCliError("document_id 不能为空")
    args = [
        "docs",
        "+update",
        "--as",
        "bot",
        "--doc",
        document_id,
        "--command",
        "append",
        "--doc-format",
        "markdown",
        "--content",
        "-",
    ]
    return run_lark_cli(args, config=cfg, stdin_text=markdown)


def compact_result(payload: dict[str, Any]) -> dict[str, Any]:
    """Extract the most useful fields from a lark-cli JSON envelope."""
    return {
        "ok": payload.get("ok", False),
        "identity": payload.get("identity", ""),
        "data": payload.get("data") or {},
    }
