from helpers import add_member, create_project, register_user


def test_work_item_crud_filter_and_manual_state():
    admin, user = register_user("ba")
    key = create_project(admin)["key"]

    it = admin.post(f"/api/v1/projects/{key}/iterations", json={"name": "Sprint 1"})
    assert it.status_code == 201, it.text
    ver = admin.post(f"/api/v1/projects/{key}/versions", json={"name": "v0.1.0"})
    assert ver.status_code == 201, ver.text
    iteration_id = it.json()["id"]
    version_id = ver.json()["id"]

    created = {}
    for typ, title in [
        ("Feature", "特性甲"),
        ("UserStory", "故事乙"),
        ("Bug", "缺陷丙"),
        ("Support", "支持丁"),
    ]:
        r = admin.post(
            f"/api/v1/projects/{key}/work-items",
            json={
                "type": typ,
                "title": title,
                "description": f"{title} 描述",
                "iterationId": iteration_id,
                "versionId": version_id,
                "assigneeId": user["id"],
            },
        )
        assert r.status_code == 201, r.text
        created[typ] = r.json()
        assert r.json()["state"] == "New"

    listed = admin.get(
        f"/api/v1/projects/{key}/work-items",
        params={"type": "Bug", "iteration": str(iteration_id), "version": str(version_id)},
    )
    assert listed.status_code == 200
    items = listed.json()["items"]
    assert len(items) == 1
    assert items[0]["type"] == "Bug"

    wi_id = created["UserStory"]["id"]
    patched = admin.patch(f"/api/v1/projects/{key}/work-items/{wi_id}", json={"state": "Active"})
    assert patched.status_code == 200
    assert patched.json()["state"] == "Active"
    got = admin.get(f"/api/v1/projects/{key}/work-items/{wi_id}")
    assert got.json()["state"] == "Active"

    refs = admin.post(f"/api/v1/projects/{key}/parse-refs", json={"text": f"关联 #{wi_id} 与 #999999"})
    assert refs.status_code == 200
    assert wi_id in refs.json()["items"]

    with_hash = admin.post(
        f"/api/v1/projects/{key}/work-items",
        json={"type": "Support", "title": "带编号", "description": f"见 #{wi_id}"},
    )
    assert with_hash.status_code == 201
    links = admin.get(f"/api/v1/projects/{key}/work-items/{with_hash.json()['id']}/links")
    assert links.status_code == 200, links.text
    assert any(str(item.get("targetId")) == str(wi_id) for item in links.json()["items"]), links.text
    # 关联不等于改状态
    assert admin.get(f"/api/v1/projects/{key}/work-items/{wi_id}").json()["state"] == "Active"


def test_reader_cannot_create_work_item():
    admin, _ = register_user("br")
    key = create_project(admin)["key"]
    reader_c, reader = register_user("bread")
    add_member(admin, key, reader["username"], "reader")
    r = reader_c.post(
        f"/api/v1/projects/{key}/work-items",
        json={"type": "Bug", "title": "不可写"},
    )
    assert r.status_code == 403
    listed = reader_c.get(f"/api/v1/projects/{key}/work-items")
    assert listed.status_code == 200
