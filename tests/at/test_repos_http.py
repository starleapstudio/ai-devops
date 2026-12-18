import tempfile
from pathlib import Path

from helpers import (
    add_member,
    clone_repo,
    create_pat,
    create_project,
    create_repo,
    push_files,
    register_user,
    try_push,
)


def _seed(admin, key, token):
    return push_files(key, "app", token, {"README.md": "hello at\n", "src/app.txt": "v1\n"})


def test_repo_create_push_browse():
    admin, _ = register_user("ra")
    key = create_project(admin)["key"]
    repo = create_repo(admin, key, "app")
    assert repo["cloneUrl"]
    pat = create_pat(admin)
    sha = _seed(admin, key, pat["token"])
    assert sha

    listed = admin.get(f"/api/v1/projects/{key}/repos")
    assert listed.status_code == 200
    assert any(r["name"] == "app" for r in listed.json()["items"])

    tree = admin.get(f"/api/v1/projects/{key}/repos/app/tree", params={"ref": "main"})
    assert tree.status_code == 200, tree.text
    names = {e["name"] for e in tree.json()["entries"]}
    assert "README.md" in names

    blob = admin.get(f"/api/v1/projects/{key}/repos/app/blob", params={"ref": "main", "path": "README.md"})
    assert blob.status_code == 200
    assert "hello at" in blob.json()["content"]

    commits = admin.get(f"/api/v1/projects/{key}/repos/app/commits", params={"ref": "main"})
    assert commits.status_code == 200
    assert len(commits.json()["items"]) >= 1

    branches = admin.get(f"/api/v1/projects/{key}/repos/app/branches")
    assert branches.status_code == 200
    assert any(b["name"] == "main" for b in branches.json()["items"])

    dest = tempfile.mkdtemp(prefix="at-clone-")
    clone_repo(key, "app", pat["token"], dest)
    assert (Path(dest) / "README.md").read_text(encoding="utf-8") == "hello at\n"


def test_git_http_auth_and_read_scope():
    admin, _ = register_user("rg")
    key = create_project(admin)["key"]
    create_repo(admin, key, "app")
    write_pat = create_pat(admin, ["repo:write", "repo:read"])
    push_files(key, "app", write_pat["token"], {"README.md": "x\n"})

    no_auth = try_push(key, "app", "not-a-token", {"README.md": "nope\n"})
    assert no_auth.returncode != 0

    read_pat = create_pat(admin, ["repo:read"])
    dest = tempfile.mkdtemp(prefix="at-ro-")
    clone_repo(key, "app", read_pat["token"], dest)
    denied = try_push(key, "app", read_pat["token"], {"README.md": "write?\n"})
    assert denied.returncode != 0


def test_reader_can_clone_cannot_push():
    admin, _ = register_user("rr")
    key = create_project(admin)["key"]
    admin_pat = create_pat(admin)
    create_repo(admin, key, "app")
    push_files(key, "app", admin_pat["token"], {"README.md": "base\n"})

    reader_c, reader = register_user("rread")
    add_member(admin, key, reader["username"], "reader")
    reader_pat = create_pat(reader_c, ["repo:read", "repo:write"])

    dest = tempfile.mkdtemp(prefix="at-reader-")
    clone_repo(key, "app", reader_pat["token"], dest)
    denied = try_push(key, "app", reader_pat["token"], {"README.md": "hack\n"})
    assert denied.returncode != 0

    tree = reader_c.get(f"/api/v1/projects/{key}/repos/app/tree")
    assert tree.status_code == 200
