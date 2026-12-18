"""HTTP / Git helpers for acceptance tests."""

from __future__ import annotations

import os
import shutil
import subprocess
import tempfile
import time
import uuid
from pathlib import Path
from typing import Any

import requests

BASE_URL = os.environ.get("AT_BASE_URL", "http://127.0.0.1:18080").rstrip("/")
PASSWORD = "Passw0rd!"
DEFAULT_SCOPES = ["repo:read", "repo:write", "pipeline:run", "project:read", "project:write"]

PIPELINE_YAML = """name: at
on:
  manual: true
  push:
    branches: [main]
agent:
  labels: [linux]
env:
  DEMO: "1"
stages:
  - name: build
    steps:
      - name: checkout
        run: checkout
      - name: write
        run: |
          echo "hello from at"
          mkdir -p dist
          echo ok-artifact > dist/out.txt
      - name: upload
        publish:
          - path: dist/out.txt
            name: out-txt
"""

SECRET_PIPELINE_YAML = """name: secret-at
on:
  manual: true
agent:
  labels: [linux]
stages:
  - name: leakcheck
    steps:
      - name: echo-secret
        run: |
          echo "value=${AT_SECRET}"
"""


def uniq(prefix: str) -> str:
    return f"{prefix}{uuid.uuid4().hex[:10]}"


def api(path: str) -> str:
    if not path.startswith("/"):
        path = "/" + path
    return BASE_URL + path


def wait_health(timeout: float = 60) -> None:
    deadline = time.time() + timeout
    last = None
    while time.time() < deadline:
        try:
            r = requests.get(api("/healthz"), timeout=3)
            if r.status_code == 200:
                return
            last = f"status={r.status_code}"
        except requests.RequestException as exc:
            last = str(exc)
        time.sleep(1)
    raise RuntimeError(f"API 未就绪 {BASE_URL}/healthz: {last}")


class Client:
    def __init__(self, session: requests.Session | None = None, token: str | None = None):
        self.session = session or requests.Session()
        self.token = token

    def request(self, method: str, path: str, **kwargs: Any) -> requests.Response:
        headers = dict(kwargs.pop("headers", {}) or {})
        if self.token and "Authorization" not in headers:
            headers["Authorization"] = f"Bearer {self.token}"
        timeout = kwargs.pop("timeout", 30)
        return self.session.request(method, api(path), headers=headers, timeout=timeout, **kwargs)

    def get(self, path: str, **kwargs: Any) -> requests.Response:
        return self.request("GET", path, **kwargs)

    def post(self, path: str, **kwargs: Any) -> requests.Response:
        return self.request("POST", path, **kwargs)

    def patch(self, path: str, **kwargs: Any) -> requests.Response:
        return self.request("PATCH", path, **kwargs)

    def put(self, path: str, **kwargs: Any) -> requests.Response:
        return self.request("PUT", path, **kwargs)

    def delete(self, path: str, **kwargs: Any) -> requests.Response:
        return self.request("DELETE", path, **kwargs)


def register_user(prefix: str = "u") -> tuple[Client, dict[str, Any]]:
    username = uniq(prefix)
    email = f"{username}@example.test"
    c = Client()
    r = c.post(
        "/api/v1/auth/register",
        json={
            "username": username,
            "email": email,
            "displayName": username,
            "password": PASSWORD,
        },
    )
    assert r.status_code == 201, r.text
    user = r.json()
    user["password"] = PASSWORD
    user["email"] = email
    return c, user


def login(username: str, password: str = PASSWORD) -> Client:
    c = Client()
    r = c.post("/api/v1/auth/login", json={"username": username, "password": password})
    assert r.status_code == 200, r.text
    return c


def create_pat(client: Client, scopes: list[str] | None = None) -> dict[str, Any]:
    r = client.post(
        "/api/v1/me/pats",
        json={"name": uniq("pat"), "scopes": scopes or DEFAULT_SCOPES},
    )
    assert r.status_code == 201, r.text
    body = r.json()
    assert body.get("token"), body
    return body


def create_project(client: Client, key: str | None = None) -> dict[str, Any]:
    key = key or uniq("p")
    r = client.post(
        "/api/v1/projects",
        json={"key": key, "name": f"proj-{key}", "description": "at"},
    )
    assert r.status_code == 201, r.text
    return r.json()


def add_member(admin: Client, key: str, username: str, role: str) -> dict[str, Any]:
    r = admin.post(
        f"/api/v1/projects/{key}/members",
        json={"username": username, "role": role},
    )
    assert r.status_code == 201, r.text
    return r.json()


def create_repo(client: Client, key: str, name: str | None = None) -> dict[str, Any]:
    name = name or "app"
    r = client.post(
        f"/api/v1/projects/{key}/repos",
        json={"name": name, "defaultBranch": "main"},
    )
    assert r.status_code == 201, r.text
    return r.json()


def git_url(project_key: str, repo: str, token: str) -> str:
    # Basic：用户名任意，密码为 PAT
    host = BASE_URL.split("://", 1)[1]
    scheme = BASE_URL.split("://", 1)[0]
    return f"{scheme}://pat:{token}@{host}/git/{project_key}/{repo}.git"


def _git(args: list[str], cwd: str | None = None, check: bool = True) -> subprocess.CompletedProcess[str]:
    env = os.environ.copy()
    env["GIT_TERMINAL_PROMPT"] = "0"
    env["GIT_AUTHOR_NAME"] = env["GIT_COMMITTER_NAME"] = "AT Bot"
    env["GIT_AUTHOR_EMAIL"] = env["GIT_COMMITTER_EMAIL"] = "at@example.test"
    proc = subprocess.run(
        ["git", *args],
        cwd=cwd,
        env=env,
        text=True,
        capture_output=True,
    )
    if check and proc.returncode != 0:
        raise AssertionError(f"git {' '.join(args)} failed: {proc.stdout}\n{proc.stderr}")
    return proc


def push_files(
    project_key: str,
    repo: str,
    token: str,
    files: dict[str, str],
    branch: str = "main",
    message: str = "at commit",
    start_point: str | None = None,
) -> str:
    """Clone, write files on branch, push. Empty remotes are allowed."""
    url = git_url(project_key, repo, token)
    tmp = tempfile.mkdtemp(prefix="at-git-")
    try:
        cloned = _git(["clone", url, tmp], check=False)
        if cloned.returncode != 0:
            # 空仓：clone 可能仍成功；若失败则本地 init 再推
            _git(["init", "-b", branch, tmp])
            _git(["remote", "add", "origin", url], cwd=tmp)
        else:
            _git(["fetch", "origin"], cwd=tmp, check=False)
            remote_branch = _git(["rev-parse", "--verify", f"origin/{branch}"], cwd=tmp, check=False)
            if remote_branch.returncode == 0:
                _git(["checkout", "-B", branch, f"origin/{branch}"], cwd=tmp)
            elif start_point:
                _git(["checkout", "-B", branch, f"origin/{start_point}"], cwd=tmp)
            else:
                head_ok = _git(["rev-parse", "--verify", "HEAD"], cwd=tmp, check=False)
                if head_ok.returncode == 0:
                    _git(["checkout", "-B", branch], cwd=tmp)
                else:
                    _git(["checkout", "-B", branch], cwd=tmp)
        for rel, content in files.items():
            path = Path(tmp) / rel
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(content, encoding="utf-8")
        _git(["add", "-A"], cwd=tmp)
        status = _git(["status", "--porcelain"], cwd=tmp)
        if status.stdout.strip():
            _git(["commit", "-m", message], cwd=tmp)
        pushed = _git(["push", "-u", "origin", f"HEAD:refs/heads/{branch}"], cwd=tmp, check=False)
        if pushed.returncode != 0:
            raise AssertionError(f"git push failed: {pushed.stdout}\n{pushed.stderr}")
        sha = _git(["rev-parse", "HEAD"], cwd=tmp).stdout.strip()
        return sha
    finally:
        shutil.rmtree(tmp, ignore_errors=True)


def try_push(
    project_key: str,
    repo: str,
    token: str,
    files: dict[str, str],
    branch: str = "main",
) -> subprocess.CompletedProcess[str]:
    url = git_url(project_key, repo, token)
    tmp = tempfile.mkdtemp(prefix="at-git-fail-")
    try:
        _git(["clone", url, tmp], check=False)
        if not (Path(tmp) / ".git").exists():
            _git(["init", "-b", branch, tmp])
            _git(["remote", "add", "origin", url], cwd=tmp)
        else:
            _git(["checkout", "-B", branch], cwd=tmp, check=False)
        for rel, content in files.items():
            path = Path(tmp) / rel
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(content, encoding="utf-8")
        _git(["add", "-A"], cwd=tmp)
        _git(["commit", "-m", "should fail"], cwd=tmp, check=False)
        return _git(["push", "origin", f"HEAD:refs/heads/{branch}"], cwd=tmp, check=False)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)


def clone_repo(project_key: str, repo: str, token: str, dest: str) -> None:
    _git(["clone", git_url(project_key, repo, token), dest])


def wait_run(client: Client, project_key: str, run_id: int, timeout: float = 120) -> dict[str, Any]:
    deadline = time.time() + timeout
    last: dict[str, Any] | None = None
    while time.time() < deadline:
        r = client.get(f"/api/v1/projects/{project_key}/pipelines/runs/{run_id}")
        assert r.status_code == 200, r.text
        body = r.json()
        run = body["run"]
        last = run
        if run["status"] in {"succeeded", "failed", "canceled"}:
            return body
        time.sleep(1)
    raise AssertionError(f"run {run_id} 未在 {timeout}s 内结束: {last}")


def assert_status(resp: requests.Response, code: int) -> Any:
    assert resp.status_code == code, f"expected {code}, got {resp.status_code}: {resp.text}"
    if resp.content and "application/json" in resp.headers.get("Content-Type", ""):
        return resp.json()
    return None
