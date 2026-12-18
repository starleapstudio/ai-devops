from helpers import (
    PIPELINE_YAML,
    SECRET_PIPELINE_YAML,
    add_member,
    create_pat,
    create_project,
    create_repo,
    push_files,
    register_user,
    wait_run,
)


def test_manual_pipeline_run_logs_and_artifact(agent_runtime):
    admin, _ = register_user("pla")
    key = create_project(admin)["key"]
    repo = create_repo(admin, key, "app")
    pat = create_pat(admin)["token"]
    push_files(key, "app", pat, {"README.md": "pipe\n", "pipeline.yml": PIPELINE_YAML})

    created = admin.post(
        f"/api/v1/projects/{key}/pipelines",
        json={"repoId": repo["id"], "name": "default", "yamlPath": "pipeline.yml", "defaultBranch": "main"},
    )
    assert created.status_code == 201, created.text
    pipe_id = created.json()["id"]

    listed = admin.get(f"/api/v1/projects/{key}/pipelines")
    assert listed.status_code == 200
    assert any(p["id"] == pipe_id for p in listed.json()["items"])

    run = admin.post(f"/api/v1/projects/{key}/pipelines/{pipe_id}/runs", json={"branch": "main"})
    assert run.status_code == 201, run.text
    run_id = run.json()["id"]
    assert run.json()["status"] in {"queued", "running"}

    body = wait_run(admin, key, run_id)
    assert body["run"]["status"] == "succeeded", body
    assert body["run"]["trigger"] == "manual"

    logs = admin.get(f"/api/v1/projects/{key}/pipelines/runs/{run_id}/logs", params={"step": "1"})
    assert logs.status_code == 200
    # 至少有一步能读到日志
    log0 = admin.get(f"/api/v1/projects/{key}/pipelines/runs/{run_id}/logs", params={"step": "0"})
    assert log0.status_code == 200

    arts = body.get("artifacts") or []
    assert arts, body
    art_id = arts[0]["id"]
    down = admin.get(f"/api/v1/projects/{key}/artifacts/{art_id}/download")
    assert down.status_code == 200
    assert b"ok-artifact" in down.content

    recent = admin.get(f"/api/v1/projects/{key}/pipelines/runs", params={"scope": "recent"})
    assert recent.status_code == 200
    all_runs = admin.get(f"/api/v1/projects/{key}/pipelines/runs", params={"scope": "all"})
    assert all_runs.status_code == 200


def test_push_triggers_pipeline(agent_runtime):
    admin, _ = register_user("plp")
    key = create_project(admin)["key"]
    repo = create_repo(admin, key, "app")
    pat = create_pat(admin)["token"]
    push_files(key, "app", pat, {"README.md": "v1\n", "pipeline.yml": PIPELINE_YAML})
    created = admin.post(
        f"/api/v1/projects/{key}/pipelines",
        json={"repoId": repo["id"], "name": "pushy", "yamlPath": "pipeline.yml", "defaultBranch": "main"},
    )
    assert created.status_code == 201, created.text

    push_files(key, "app", pat, {"README.md": "v2\n", "pipeline.yml": PIPELINE_YAML}, message="trigger push")

    import time

    deadline = time.time() + 30
    run_id = None
    while time.time() < deadline:
        runs = admin.get(f"/api/v1/projects/{key}/pipelines/runs", params={"scope": "all"})
        items = runs.json()["items"]
        pushed = [r for r in items if r["trigger"] == "push"]
        if pushed:
            run_id = pushed[0]["id"]
            break
        time.sleep(1)
    assert run_id, "push 后未出现 trigger=push 的 run"
    body = wait_run(admin, key, run_id)
    assert body["run"]["status"] == "succeeded", body


def test_secret_redacted_in_logs(agent_runtime):
    admin, _ = register_user("pls")
    key = create_project(admin)["key"]
    repo = create_repo(admin, key, "app")
    pat = create_pat(admin)["token"]
    secret_value = "super-secret-at-value-xyz"
    put = admin.put(f"/api/v1/projects/{key}/secrets", json={"name": "AT_SECRET", "value": secret_value})
    assert put.status_code == 200, put.text
    listed = admin.get(f"/api/v1/projects/{key}/secrets")
    assert listed.status_code == 200
    assert all("value" not in s for s in listed.json()["items"])

    push_files(key, "app", pat, {"pipeline.yml": SECRET_PIPELINE_YAML, "README.md": "s\n"})
    pipe = admin.post(
        f"/api/v1/projects/{key}/pipelines",
        json={"repoId": repo["id"], "name": "secret", "yamlPath": "pipeline.yml", "defaultBranch": "main"},
    )
    run = admin.post(f"/api/v1/projects/{key}/pipelines/{pipe.json()['id']}/runs", json={})
    body = wait_run(admin, key, run.json()["id"])
    assert body["run"]["status"] == "succeeded", body
    logs = admin.get(
        f"/api/v1/projects/{key}/pipelines/runs/{run.json()['id']}/logs",
        params={"step": "0"},
    )
    content = logs.json().get("content") or ""
    # 自动 checkout 可能占用 step 0
    if secret_value not in content and "***" not in content:
        logs = admin.get(
            f"/api/v1/projects/{key}/pipelines/runs/{run.json()['id']}/logs",
            params={"step": "1"},
        )
        content = logs.json().get("content") or ""
    assert secret_value not in content
    assert "***" in content


def test_reader_cannot_trigger_run(agent_runtime):
    admin, _ = register_user("plr")
    key = create_project(admin)["key"]
    repo = create_repo(admin, key, "app")
    pat = create_pat(admin)["token"]
    push_files(key, "app", pat, {"pipeline.yml": PIPELINE_YAML, "README.md": "r\n"})
    pipe = admin.post(
        f"/api/v1/projects/{key}/pipelines",
        json={"repoId": repo["id"], "name": "default", "yamlPath": "pipeline.yml", "defaultBranch": "main"},
    )
    reader_c, reader = register_user("plread")
    add_member(admin, key, reader["username"], "reader")
    r = reader_c.post(f"/api/v1/projects/{key}/pipelines/{pipe.json()['id']}/runs", json={})
    assert r.status_code == 403
