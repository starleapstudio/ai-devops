import pytest

from helpers import (
    PIPELINE_YAML,
    create_pat,
    create_project,
    create_repo,
    push_files,
    register_user,
    wait_run,
)


@pytest.mark.journey
def test_main_journey_story_pr_merge_pipeline_artifact(agent_runtime):
    """建需求 → 推分支 → 开 PR → rebase+FF 合并 → 跑管道 → 下载产物；工作项状态保持手动值。"""
    admin, user = register_user("j1")
    key = create_project(admin)["key"]

    story = admin.post(
        f"/api/v1/projects/{key}/work-items",
        json={"type": "UserStory", "title": "主旅程故事", "description": "验收"},
    )
    assert story.status_code == 201, story.text
    wi = story.json()
    admin.patch(f"/api/v1/projects/{key}/work-items/{wi['id']}", json={"state": "Active"})

    repo = create_repo(admin, key, "app")
    pat = create_pat(admin)["token"]
    push_files(key, "app", pat, {"README.md": "start\n", "pipeline.yml": PIPELINE_YAML})
    push_files(
        key,
        "app",
        pat,
        {"work.txt": f"implements #{wi['id']}\n", "pipeline.yml": PIPELINE_YAML},
        branch=f"feature/{wi['id']}-story",
        start_point="main",
        message=f"feat: #{wi['id']}",
    )

    pr = admin.post(
        f"/api/v1/projects/{key}/repos/app/pulls",
        json={
            "title": f"实现 #{wi['id']}",
            "description": f"关闭说明仅关联 #{wi['id']}",
            "sourceBranch": f"feature/{wi['id']}-story",
            "targetBranch": "main",
        },
    )
    assert pr.status_code == 201, pr.text
    n = pr.json()["number"]
    links = admin.get(f"/api/v1/projects/{key}/repos/app/pulls/{n}/links")
    assert links.status_code == 200
    assert any(item["workItemId"] == wi["id"] for item in links.json()["items"])

    admin.post(
        f"/api/v1/projects/{key}/repos/app/pulls/{n}/reviews",
        json={"state": "approved", "body": "ok"},
    )
    merged = admin.post(f"/api/v1/projects/{key}/repos/app/pulls/{n}/merge")
    assert merged.status_code == 200, merged.text
    assert merged.json()["status"] == "completed"

    after = admin.get(f"/api/v1/projects/{key}/work-items/{wi['id']}")
    assert after.json()["state"] == "Active", "工作项状态须保持手动值，不得随合并自动关闭"

    pipe = admin.post(
        f"/api/v1/projects/{key}/pipelines",
        json={"repoId": repo["id"], "name": "default", "yamlPath": "pipeline.yml", "defaultBranch": "main"},
    )
    assert pipe.status_code == 201, pipe.text
    run = admin.post(f"/api/v1/projects/{key}/pipelines/{pipe.json()['id']}/runs", json={"branch": "main"})
    body = wait_run(admin, key, run.json()["id"])
    assert body["run"]["status"] == "succeeded", body
    arts = body.get("artifacts") or []
    assert arts
    down = admin.get(f"/api/v1/projects/{key}/artifacts/{arts[0]['id']}/download")
    assert down.status_code == 200
    assert b"ok-artifact" in down.content

    still = admin.get(f"/api/v1/projects/{key}/work-items/{wi['id']}")
    assert still.json()["state"] == "Active"


@pytest.mark.journey
def test_admin_settings_journey():
    admin, _ = register_user("j4")
    key = create_project(admin)["key"]
    member_c, member = register_user("j4m")
    added = admin.post(
        f"/api/v1/projects/{key}/members",
        json={"username": member["username"], "role": "developer"},
    )
    assert added.status_code == 201
    pat = create_pat(admin)
    assert pat["token"].startswith("aidp_") or len(pat["token"]) > 8
    tok = admin.post(f"/api/v1/projects/{key}/agent-registration-tokens")
    assert tok.status_code == 201
    secret = admin.put(f"/api/v1/projects/{key}/secrets", json={"name": "CI_TOKEN", "value": "abc12345"})
    assert secret.status_code == 200
    listed = admin.get(f"/api/v1/projects/{key}/agents")
    assert listed.status_code == 200
    assert member_c.get(f"/api/v1/projects/{key}").status_code == 200
