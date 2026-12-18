from helpers import Client, create_project, register_user, uniq


def test_agent_registration_and_list(agent_runtime):
    admin, _ = register_user("aga")
    key = create_project(admin)["key"]
    listed = admin.get(f"/api/v1/projects/{key}/agents")
    assert listed.status_code == 200
    items = listed.json()["items"]
    assert items, "会话 Agent 应出现在组织默认池列表中"
    assert any(a.get("labels") for a in items) or any(a.get("name") for a in items)

    tok = admin.post(f"/api/v1/projects/{key}/agent-registration-tokens")
    assert tok.status_code == 201
    assert tok.json()["token"]


def test_reader_cannot_create_reg_token():
    from helpers import add_member

    admin, _ = register_user("agr")
    key = create_project(admin)["key"]
    reader_c, reader = register_user("agread")
    add_member(admin, key, reader["username"], "reader")
    r = reader_c.post(f"/api/v1/projects/{key}/agent-registration-tokens")
    assert r.status_code == 403


def test_register_bad_token():
    r = Client().post("/agent/v1/register", json={"token": "nope", "name": uniq("bad"), "labels": ["linux"]})
    assert r.status_code in {400, 401, 403, 404}


def test_poll_requires_agent_token():
    r = Client().post("/agent/v1/jobs/poll", json={})
    assert r.status_code == 401
