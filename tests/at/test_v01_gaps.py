"""Acceptance coverage for remaining v0.1 browse / ops APIs."""

from datetime import datetime, timedelta, timezone

from helpers import PIPELINE_YAML, create_pat, create_project, create_repo, push_files, register_user


def _seed_repo():
    admin, _ = register_user("v01")
    key = create_project(admin)["key"]
    create_repo(admin, key, "app")
    pat = create_pat(admin)["token"]
    sha = push_files(
        key,
        "app",
        pat,
        {"README.md": "hello v01\n", "src/app.go": "package main\n"},
        message="init repo",
    )
    return admin, key, pat, sha


def test_commit_detail_and_diff():
    admin, key, _pat, sha = _seed_repo()
    info = admin.get(f"/api/v1/projects/{key}/repos/app/commits/{sha}")
    assert info.status_code == 200, info.text
    body = info.json()
    assert body["sha"] == sha
    assert "init repo" in body["message"]

    diff = admin.get(f"/api/v1/projects/{key}/repos/app/commits/{sha}/diff")
    assert diff.status_code == 200, diff.text
    payload = diff.json()
    assert payload["sha"] == sha
    assert "README.md" in payload["diff"]
    assert "hello v01" in payload["diff"]

    missing = admin.get(f"/api/v1/projects/{key}/repos/app/commits/{'0' * 40}")
    assert missing.status_code == 404


def test_tree_includes_last_commit_summary():
    admin, key, _pat, sha = _seed_repo()
    tree = admin.get(f"/api/v1/projects/{key}/repos/app/tree", params={"ref": "main"})
    assert tree.status_code == 200, tree.text
    entries = {e["name"]: e for e in tree.json()["entries"]}
    assert "README.md" in entries
    readme = entries["README.md"]
    assert readme.get("lastCommitSha")
    assert readme.get("lastCommitMessage")
    assert readme["lastCommitSha"]


def test_commit_message_hash_creates_work_item_link():
    admin, key, pat, _sha = _seed_repo()
    wi = admin.post(
        f"/api/v1/projects/{key}/work-items",
        json={"type": "Bug", "title": "提交关联"},
    )
    assert wi.status_code == 201, wi.text
    wi_id = wi.json()["id"]
    sha = push_files(
        key,
        "app",
        pat,
        {"README.md": "linked\n"},
        message=f"Fixes #{wi_id}",
    )
    links = admin.get(f"/api/v1/projects/{key}/work-items/{wi_id}/links")
    assert links.status_code == 200, links.text
    items = links.json()["items"]
    assert any(
        item.get("linkType") == "commit" and item.get("targetId") == sha for item in items
    ), items
    # 关联不改状态
    assert admin.get(f"/api/v1/projects/{key}/work-items/{wi_id}").json()["state"] == "New"


def test_iteration_and_version_patch():
    admin, _ = register_user("v01b")
    key = create_project(admin)["key"]
    it = admin.post(f"/api/v1/projects/{key}/iterations", json={"name": "Sprint A"})
    assert it.status_code == 201, it.text
    iid = it.json()["id"]
    patched = admin.patch(
        f"/api/v1/projects/{key}/iterations/{iid}",
        json={"name": "Sprint A2", "startDate": "2026-01-01", "endDate": "2026-01-14"},
    )
    assert patched.status_code == 200, patched.text
    assert patched.json()["name"] == "Sprint A2"
    assert str(patched.json().get("startDate") or "").startswith("2026-01-01")

    ver = admin.post(f"/api/v1/projects/{key}/versions", json={"name": "v0.1.0"})
    assert ver.status_code == 201, ver.text
    vid = ver.json()["id"]
    renamed = admin.patch(
        f"/api/v1/projects/{key}/versions/{vid}",
        json={"name": "v0.1.1"},
    )
    assert renamed.status_code == 200, renamed.text
    assert renamed.json()["name"] == "v0.1.1"


def test_pipeline_cancel_queued_run():
    admin, _ = register_user("v01p")
    key = create_project(admin)["key"]
    repo = create_repo(admin, key, "app")
    pat = create_pat(admin)["token"]
    push_files(key, "app", pat, {"README.md": "p\n", "pipeline.yml": PIPELINE_YAML})
    created = admin.post(
        f"/api/v1/projects/{key}/pipelines",
        json={"repoId": repo["id"], "name": "default", "yamlPath": "pipeline.yml", "defaultBranch": "main"},
    )
    assert created.status_code == 201, created.text
    pipe_id = created.json()["id"]
    run = admin.post(f"/api/v1/projects/{key}/pipelines/{pipe_id}/runs", json={"branch": "main"})
    assert run.status_code == 201, run.text
    run_id = run.json()["id"]
    canceled = admin.post(f"/api/v1/projects/{key}/pipelines/runs/{run_id}/cancel")
    assert canceled.status_code == 200, canceled.text
    assert canceled.json()["status"] == "canceled"
    rerun = admin.post(f"/api/v1/projects/{key}/pipelines/runs/{run_id}/rerun")
    assert rerun.status_code == 201, rerun.text
    assert rerun.json()["id"] != run_id
    assert rerun.json()["status"] == "queued"


def test_pat_expiry_roundtrip():
    admin, _ = register_user("v01t")
    expires = (datetime.now(timezone.utc) + timedelta(days=7)).replace(microsecond=0).isoformat()
    created = admin.post(
        "/api/v1/me/pats",
        json={"name": "expiring", "scopes": ["repo:read"], "expiresAt": expires},
    )
    assert created.status_code == 201, created.text
    listed = admin.get("/api/v1/me/pats")
    assert listed.status_code == 200, listed.text
    row = next(p for p in listed.json()["items"] if p["name"] == "expiring")
    assert row.get("expiresAt")


def test_pull_list_includes_check_status():
    admin, _ = register_user("v01r")
    key = create_project(admin)["key"]
    create_repo(admin, key, "app")
    pat = create_pat(admin)["token"]
    push_files(key, "app", pat, {"README.md": "base\n"})
    push_files(
        key,
        "app",
        pat,
        {"feature.txt": "f\n"},
        branch="feature",
        start_point="main",
        message="feature",
    )
    created = admin.post(
        f"/api/v1/projects/{key}/repos/app/pulls",
        json={
            "title": "feat",
            "description": "",
            "sourceBranch": "feature",
            "targetBranch": "main",
        },
    )
    assert created.status_code == 201, created.text
    listed = admin.get(f"/api/v1/projects/{key}/repos/app/pulls", params={"filter": "active"})
    assert listed.status_code == 200, listed.text
    pr = next(p for p in listed.json()["items"] if p["number"] == created.json()["number"])
    assert pr.get("checkStatus") in {"none", "running", "succeeded", "failed"}
