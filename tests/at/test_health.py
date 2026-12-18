from helpers import Client, assert_status


def test_healthz():
    r = Client().get("/healthz")
    body = assert_status(r, 200)
    assert body["status"] == "ok"


def test_api_ping():
    r = Client().get("/api/v1/ping")
    body = assert_status(r, 200)
    assert "message" in body


def test_agent_ping():
    r = Client().get("/agent/v1/ping")
    assert_status(r, 200)


def test_me_requires_auth():
    r = Client().get("/api/v1/me")
    assert r.status_code == 401
    assert "error" in r.json()
