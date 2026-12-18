"""Session fixtures: health, bootstrap admin, host Agent process."""

from __future__ import annotations

import os
import subprocess
import tempfile
import time
from pathlib import Path

import pytest

from helpers import (
    BASE_URL,
    Client,
    create_pat,
    create_project,
    register_user,
    uniq,
    wait_health,
)


@pytest.fixture(scope="session", autouse=True)
def _require_api() -> None:
    wait_health(timeout=float(os.environ.get("AT_HEALTH_TIMEOUT", "90")))


@pytest.fixture(scope="session")
def admin_bundle():
    client, user = register_user("adm")
    pat = create_pat(client)
    return {"client": client, "user": user, "pat": pat}


@pytest.fixture(scope="session")
def agent_runtime(admin_bundle, tmp_path_factory):
    """Register one linux Agent and keep `agent run` alive for the session."""
    admin: Client = admin_bundle["client"]
    project = create_project(admin, uniq("ag"))
    tok = admin.post(f"/api/v1/projects/{project['key']}/agent-registration-tokens")
    assert tok.status_code == 201, tok.text
    reg_token = tok.json()["token"]

    bin_path = os.environ.get("AT_AGENT_BIN", str(Path(__file__).resolve().parents[2] / "bin" / "agent"))
    if not Path(bin_path).is_file():
        pytest.fail(f"Agent 二进制不存在: {bin_path}（先 go build -o bin/agent ./cmd/agent）")

    work = Path(tempfile.mkdtemp(prefix="at-agent-"))
    cfg = work / "config.json"
    env = os.environ.copy()
    env["AGENT_CONFIG"] = str(cfg)
    env["API_URL"] = BASE_URL

    reg = subprocess.run(
        [bin_path, "register", "--url", BASE_URL, "--token", reg_token, "--name", uniq("agent"), "--labels", "linux", "--config", str(cfg)],
        text=True,
        capture_output=True,
        env=env,
    )
    if reg.returncode != 0:
        pytest.fail(f"agent register 失败: {reg.stdout}\n{reg.stderr}")

    log_file = work / "agent.log"
    proc = subprocess.Popen(
        [bin_path, "run", "--config", str(cfg)],
        stdout=log_file.open("w"),
        stderr=subprocess.STDOUT,
        env=env,
    )
    # 等到项目 Agent 列表出现 online
    deadline = time.time() + 30
    seen = False
    while time.time() < deadline:
        listed = admin.get(f"/api/v1/projects/{project['key']}/agents")
        if listed.status_code == 200:
            items = listed.json().get("items") or []
            if any(a.get("status") in {"online", "busy"} for a in items):
                seen = True
                break
        if proc.poll() is not None:
            pytest.fail(f"agent 进程已退出: {log_file.read_text(encoding='utf-8', errors='replace')}")
        time.sleep(0.5)
    if not seen:
        proc.terminate()
        pytest.fail(f"Agent 未上线: {log_file.read_text(encoding='utf-8', errors='replace')}")

    yield {"proc": proc, "project": project, "log": log_file}

    proc.terminate()
    try:
        proc.wait(timeout=10)
    except subprocess.TimeoutExpired:
        proc.kill()
