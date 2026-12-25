"""调用 lark-cli 子进程并解析统一 JSON 输出。"""

from __future__ import annotations

import json
import os
import subprocess
from typing import Any

from .config import Config


class LarkCliError(RuntimeError):
    """lark-cli 调用失败或返回非 JSON。"""


def _base_env() -> dict[str, str]:
    env = dict(os.environ)
    env.setdefault("LARKSUITE_CLI_NO_UPDATE_NOTIFIER", "1")
    env.setdefault("LARKSUITE_CLI_NO_SKILLS_NOTIFIER", "1")
    return env


def run_lark_cli(
    args: list[str],
    *,
    config: Config,
    stdin_text: str | None = None,
    timeout: int | None = None,
) -> dict[str, Any]:
    cmd = [config.lark_cli, *args]
    try:
        proc = subprocess.run(
            cmd,
            input=stdin_text,
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            timeout=timeout or config.timeout_seconds,
            env=_base_env(),
            check=False,
        )
    except FileNotFoundError as exc:
        raise LarkCliError(
            f"找不到 lark-cli 可执行文件: {config.lark_cli}；请先安装 "
            "`npx @larksuite/cli@latest install` 或配置 lark_cli"
        ) from exc
    except subprocess.TimeoutExpired as exc:
        raise LarkCliError(f"lark-cli 执行超时: {' '.join(args[:3])}") from exc

    output = (proc.stdout or "").strip()
    payload: dict[str, Any] | None = None
    if output:
        try:
            parsed = json.loads(output)
            if isinstance(parsed, dict):
                payload = parsed
        except ValueError:
            payload = None

    if payload is None:
        detail = (proc.stderr or output or "").strip()[:1000]
        raise LarkCliError(
            f"lark-cli 返回非 JSON（exit={proc.returncode}）: {detail}"
        )

    # 普通命令返回 {"ok": true, ...}；`lark-cli whoami` 等身份命令直接返回
    # 身份字段，没有顶层 ok，因此这里同时接受无 error 的零退出返回。
    ok = payload.get("ok")
    succeeded = ok is True or (
        ok is None and "error" not in payload and proc.returncode == 0
    )
    if proc.returncode != 0 or not succeeded:
        error = payload.get("error") or {}
        message = error.get("message") or payload.get("message") or "未知错误"
        hint = error.get("hint") or ""
        subtype = error.get("subtype") or error.get("type") or ""
        parts = [str(message)]
        if subtype:
            parts.append(f"type={subtype}")
        if hint:
            parts.append(f"hint={hint}")
        raise LarkCliError("; ".join(parts))

    return payload
