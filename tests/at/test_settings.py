from helpers import (
    add_member,
    create_pat,
    create_project,
    create_repo,
    push_files,
    register_user,
    try_push,
)


def test_secrets_admin_only_and_no_plaintext():
    admin, _ = register_user("sa")
    key = create_project(admin)["key"]
    put = admin.put(f"/api/v1/projects/{key}/secrets", json={"name": "DB_PASS", "value": "plain-should-hide"})
    assert put.status_code == 200, put.text
    assert "plain-should-hide" not in put.text
    listed = admin.get(f"/api/v1/projects/{key}/secrets")
    assert listed.status_code == 200
    assert any(s["name"] == "DB_PASS" for s in listed.json()["items"])
    assert "plain-should-hide" not in listed.text

    dev_c, dev = register_user("sd")
    add_member(admin, key, dev["username"], "developer")
    denied = dev_c.put(f"/api/v1/projects/{key}/secrets", json={"name": "X", "value": "y"})
    assert denied.status_code == 403
    # 成员可读元数据
    assert dev_c.get(f"/api/v1/projects/{key}/secrets").status_code == 200

    deleted = admin.delete(f"/api/v1/projects/{key}/secrets/DB_PASS")
    assert deleted.status_code == 204


def test_repo_permission_override():
    admin, _ = register_user("spa")
    key = create_project(admin)["key"]
    create_repo(admin, key, "app")
    admin_pat = create_pat(admin)["token"]
    push_files(key, "app", admin_pat, {"README.md": "base\n"})

    dev_c, dev = register_user("spd")
    add_member(admin, key, dev["username"], "developer")
    reader_c, reader = register_user("spr")
    add_member(admin, key, reader["username"], "reader")

    down = admin.put(
        f"/api/v1/projects/{key}/repos/app/permissions/{dev['id']}",
        json={"level": "read"},
    )
    assert down.status_code == 204, down.text
    listed = admin.get(f"/api/v1/projects/{key}/repos/app/permissions")
    assert listed.status_code == 200
    all_perms = admin.get(f"/api/v1/projects/{key}/repo-permissions")
    assert all_perms.status_code == 200

    dev_pat = create_pat(dev_c, ["repo:read", "repo:write"])["token"]
    denied = try_push(key, "app", dev_pat, {"from-dev.txt": "no\n"})
    assert denied.returncode != 0

    up = admin.put(
        f"/api/v1/projects/{key}/repos/app/permissions/{reader['id']}",
        json={"level": "write"},
    )
    assert up.status_code == 204, up.text
    reader_pat = create_pat(reader_c, ["repo:read", "repo:write"])["token"]
    push_files(key, "app", reader_pat, {"from-reader.txt": "yes\n"}, message="reader write override")

    restored = admin.delete(f"/api/v1/projects/{key}/repos/app/permissions/{reader['id']}")
    assert restored.status_code == 204
    denied_again = try_push(key, "app", reader_pat, {"from-reader.txt": "nope\n"})
    assert denied_again.returncode != 0
