import json

import pytest

from feishu_mcp import runner
from feishu_mcp.config import Config


class FakeCompleted:
    def __init__(self, stdout="", stderr="", returncode=0):
        self.stdout = stdout
        self.stderr = stderr
        self.returncode = returncode


def test_run_lark_cli_parses_ok(monkeypatch):
    captured = {}

    def fake_run(cmd, **kwargs):
        captured["cmd"] = cmd
        captured.update(kwargs)
        return FakeCompleted(
            stdout=json.dumps({"ok": True, "identity": "bot", "data": {"x": 1}})
        )

    monkeypatch.setattr(runner.subprocess, "run", fake_run)
    cfg = Config(lark_cli="/usr/bin/lark-cli", timeout_seconds=10)
    result = runner.run_lark_cli(["whoami"], config=cfg)
    assert result["data"] == {"x": 1}
    assert captured["cmd"] == ["/usr/bin/lark-cli", "whoami"]
    assert captured["env"]["LARKSUITE_CLI_NO_UPDATE_NOTIFIER"] == "1"


def test_run_lark_cli_reports_error_hint(monkeypatch):
    def fake_run(cmd, **kwargs):
        return FakeCompleted(
            stdout=json.dumps(
                {
                    "ok": False,
                    "error": {
                        "type": "permission",
                        "subtype": "missing_scope",
                        "message": "missing scope",
                        "hint": "add im:message:send_as_bot",
                    },
                }
            ),
            returncode=1,
        )

    monkeypatch.setattr(runner.subprocess, "run", fake_run)
    cfg = Config(lark_cli="lark-cli")
    with pytest.raises(runner.LarkCliError) as exc:
        runner.run_lark_cli(["whoami"], config=cfg)
    assert "missing scope" in str(exc.value)
    assert "im:message:send_as_bot" in str(exc.value)


def test_run_lark_cli_handles_non_json(monkeypatch):
    monkeypatch.setattr(
        runner.subprocess, "run", lambda cmd, **kwargs: FakeCompleted(stdout="oops")
    )
    with pytest.raises(runner.LarkCliError):
        runner.run_lark_cli(["whoami"], config=Config())


def test_run_lark_cli_accepts_whoami_payload_without_ok(monkeypatch):
    monkeypatch.setattr(
        runner.subprocess,
        "run",
        lambda cmd, **kwargs: FakeCompleted(
            stdout=json.dumps(
                {
                    "identity": "bot",
                    "available": True,
                    "tokenStatus": "ready",
                    "message": "Bot identity: ready",
                }
            )
        ),
    )
    result = runner.run_lark_cli(["whoami"], config=Config())
    assert result["identity"] == "bot"
    assert result["tokenStatus"] == "ready"
