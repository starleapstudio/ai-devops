from helpers import (
    PIPELINE_YAML,
    add_member,
    create_pat,
    create_project,
    create_repo,
    push_files,
    register_user,
)


def _project_with_branches():
    admin, admin_user = register_user("pra")
    key = create_project(admin)["key"]
    create_repo(admin, key, "app")
    pat = create_pat(admin)["token"]
    push_files(key, "app", pat, {"README.md": "base\n", "conflict.txt": "main-0\n", "pipeline.yml": PIPELINE_YAML})
    push_files(
        key,
        "app",
        pat,
        {"feature.txt": "from feature\n", "conflict.txt": "feature-1\n"},
        branch="feature",
        start_point="main",
        message="feature work",
    )
    return admin, admin_user, key, pat


def test_pr_lifecycle_filters_review_merge():
    admin, user, key, _pat = _project_with_branches()
    created = admin.post(
        f"/api/v1/projects/{key}/repos/app/pulls",
        json={
            "title": "合并功能",
            "description": "请审阅",
            "sourceBranch": "feature",
            "targetBranch": "main",
            "assigneeIds": [user["id"]],
        },
    )
    assert created.status_code == 201, created.text
    pr = created.json()
    n = pr["number"]
    assert pr["status"] == "active"

    for filt in ["mine_created", "mine_assigned", "active"]:
        listed = admin.get(f"/api/v1/projects/{key}/repos/app/pulls", params={"filter": filt})
        assert listed.status_code == 200, listed.text
        assert any(p["number"] == n for p in listed.json()["items"])

    detail = admin.get(f"/api/v1/projects/{key}/repos/app/pulls/{n}")
    assert detail.status_code == 200
    diff = admin.get(f"/api/v1/projects/{key}/repos/app/pulls/{n}/diff")
    assert diff.status_code == 200
    assert "diff" in diff.json()

    review = admin.post(
        f"/api/v1/projects/{key}/repos/app/pulls/{n}/reviews",
        json={"state": "approved", "body": "LGTM"},
    )
    assert review.status_code == 201, review.text
    reviews = admin.get(f"/api/v1/projects/{key}/repos/app/pulls/{n}/reviews")
    assert any(r["state"] == "approved" for r in reviews.json()["items"])

    checks = admin.get(f"/api/v1/projects/{key}/repos/app/pulls/{n}/checks")
    assert checks.status_code == 200

    patched = admin.patch(
        f"/api/v1/projects/{key}/repos/app/pulls/{n}",
        json={"title": "合并功能（更新）"},
    )
    assert patched.status_code == 200
    assert patched.json()["title"] == "合并功能（更新）"

    merged = admin.post(f"/api/v1/projects/{key}/repos/app/pulls/{n}/merge")
    assert merged.status_code == 200, merged.text
    assert merged.json()["status"] == "completed"
    assert merged.json().get("mergeCommitSha")

    completed = admin.get(f"/api/v1/projects/{key}/repos/app/pulls", params={"filter": "completed"})
    assert any(p["number"] == n for p in completed.json()["items"])

    blob = admin.get(f"/api/v1/projects/{key}/repos/app/blob", params={"ref": "main", "path": "feature.txt"})
    assert blob.status_code == 200
    assert "from feature" in blob.json()["content"]


def test_pr_merge_conflict_returns_409():
    admin, _user, key, pat = _project_with_branches()
    created = admin.post(
        f"/api/v1/projects/{key}/repos/app/pulls",
        json={"title": "冲突", "description": "", "sourceBranch": "feature", "targetBranch": "main"},
    )
    assert created.status_code == 201, created.text
    n = created.json()["number"]

    push_files(key, "app", pat, {"conflict.txt": "main-advanced\n"}, branch="main", message="advance main")

    merged = admin.post(f"/api/v1/projects/{key}/repos/app/pulls/{n}/merge")
    assert merged.status_code == 409, merged.text
    still = admin.get(f"/api/v1/projects/{key}/repos/app/pulls/{n}")
    assert still.json()["status"] == "active"


def test_pr_abandon_and_invalid_filter():
    admin, _user, key, _pat = _project_with_branches()
    created = admin.post(
        f"/api/v1/projects/{key}/repos/app/pulls",
        json={"title": "放弃我", "sourceBranch": "feature", "targetBranch": "main"},
    )
    n = created.json()["number"]
    abandoned = admin.post(f"/api/v1/projects/{key}/repos/app/pulls/{n}/abandon")
    assert abandoned.status_code == 200
    assert abandoned.json()["status"] == "abandoned"
    listed = admin.get(f"/api/v1/projects/{key}/repos/app/pulls", params={"filter": "abandoned"})
    assert any(p["number"] == n for p in listed.json()["items"])

    bad = admin.get(f"/api/v1/projects/{key}/repos/app/pulls", params={"filter": "squash"})
    assert bad.status_code == 400


def test_reader_cannot_create_pr():
    admin, _user, key, _pat = _project_with_branches()
    reader_c, reader = register_user("prr")
    add_member(admin, key, reader["username"], "reader")
    r = reader_c.post(
        f"/api/v1/projects/{key}/repos/app/pulls",
        json={"title": "no", "sourceBranch": "feature", "targetBranch": "main"},
    )
    assert r.status_code == 403
