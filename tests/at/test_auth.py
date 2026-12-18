from helpers import PASSWORD, Client, create_pat, login, register_user, uniq
import subprocess


def test_register_login_logout_me():
    client, user = register_user("au")
    me = client.get("/api/v1/me")
    assert me.status_code == 200
    assert me.json()["username"] == user["username"]

    out = client.post("/api/v1/auth/logout")
    assert out.status_code == 204
    assert client.get("/api/v1/me").status_code == 401

    again = login(user["username"])
    assert again.get("/api/v1/me").json()["id"] == user["id"]

    by_email = login(user["email"])
    assert by_email.get("/api/v1/me").status_code == 200


def test_register_rejects_weak_password_and_duplicate():
    client, user = register_user("dup")
    weak = Client().post(
        "/api/v1/auth/register",
        json={"username": uniq("wk"), "email": f"{uniq('e')}@example.test", "password": "short", "displayName": "x"},
    )
    assert weak.status_code == 400

    dup = Client().post(
        "/api/v1/auth/register",
        json={"username": user["username"], "email": f"{uniq('e')}@example.test", "password": PASSWORD, "displayName": "x"},
    )
    assert dup.status_code in {400, 409}


def test_login_wrong_password():
    _, user = register_user("bad")
    r = Client().post("/api/v1/auth/login", json={"username": user["username"], "password": "WrongPass1"})
    assert r.status_code == 401


def test_patch_me():
    client, user = register_user("pf")
    r = client.patch("/api/v1/me", json={"displayName": "新名字"})
    assert r.status_code == 200
    assert r.json()["displayName"] == "新名字"
    assert client.get("/api/v1/me").json()["displayName"] == "新名字"


def test_pat_bearer_and_revoke():
    client, _ = register_user("pat")
    created = create_pat(client, ["repo:read", "project:read"])
    token = created["token"]
    listed = client.get("/api/v1/me/pats")
    assert listed.status_code == 200
    items = listed.json()["items"]
    assert any(p["id"] == created["id"] for p in items)
    assert all("token" not in p or not p.get("token") for p in items)

    bearer = Client(token=token)
    me = bearer.get("/api/v1/me")
    assert me.status_code == 200

    deleted = client.delete(f"/api/v1/me/pats/{created['id']}")
    assert deleted.status_code == 204
    assert Client(token=token).get("/api/v1/me").status_code == 401


def test_ssh_key_crud_only():
    """SSH 传输不在 main；只验收公钥入库。"""
    client, _ = register_user("ssh")
    path = f"/tmp/at-ssh-{uniq('k')}"
    gen = subprocess.run(
        ["ssh-keygen", "-t", "ed25519", "-N", "", "-f", path, "-q"],
        capture_output=True,
        text=True,
    )
    assert gen.returncode == 0, gen.stderr
    pub = open(path + ".pub", encoding="utf-8").read().strip()
    created = client.post("/api/v1/me/ssh-keys", json={"title": "laptop", "publicKey": pub})
    assert created.status_code == 201, created.text
    body = created.json()
    assert body["fingerprint"]
    listed = client.get("/api/v1/me/ssh-keys")
    assert listed.status_code == 200
    assert any(k["id"] == body["id"] for k in listed.json()["items"])
    deleted = client.delete(f"/api/v1/me/ssh-keys/{body['id']}")
    assert deleted.status_code == 204
