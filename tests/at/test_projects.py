from helpers import add_member, create_project, register_user, uniq


def test_project_crud_and_members():
    admin, admin_user = register_user("pa")
    proj = create_project(admin)
    key = proj["key"]
    assert proj["myRole"] == "admin"

    listed = admin.get("/api/v1/projects")
    assert listed.status_code == 200
    assert any(p["key"] == key for p in listed.json()["items"])

    got = admin.get(f"/api/v1/projects/{key}")
    assert got.status_code == 200
    patched = admin.patch(f"/api/v1/projects/{key}", json={"name": "改名项目", "description": "d2"})
    assert patched.status_code == 200
    assert patched.json()["name"] == "改名项目"

    dev_c, dev = register_user("pd")
    reader_c, reader = register_user("pr")
    add_member(admin, key, dev["username"], "developer")
    add_member(admin, key, reader["username"], "reader")

    members = admin.get(f"/api/v1/projects/{key}/members")
    assert members.status_code == 200
    roles = {m["username"]: m["role"] for m in members.json()["items"]}
    assert roles[dev["username"]] == "developer"
    assert roles[reader["username"]] == "reader"

    assert dev_c.get(f"/api/v1/projects/{key}").status_code == 200
    forbidden = dev_c.patch(f"/api/v1/projects/{key}", json={"name": "hack"})
    assert forbidden.status_code == 403

    role_patch = admin.patch(f"/api/v1/projects/{key}/members/{reader['id']}", json={"role": "developer"})
    assert role_patch.status_code == 204

    removed = admin.delete(f"/api/v1/projects/{key}/members/{reader['id']}")
    assert removed.status_code == 204
    assert reader_c.get(f"/api/v1/projects/{key}").status_code in {403, 404}


def test_outsider_cannot_read_project():
    admin, _ = register_user("po")
    proj = create_project(admin)
    outsider, _ = register_user("px")
    r = outsider.get(f"/api/v1/projects/{proj['key']}")
    assert r.status_code in {403, 404}


def test_invalid_project_key():
    admin, _ = register_user("pk")
    r = admin.post("/api/v1/projects", json={"key": "1bad", "name": "n"})
    assert r.status_code == 400
