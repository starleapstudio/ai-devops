package crypto

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPasswordHasher(t *testing.T) {
	h := NewPasswordHasher()
	hash, err := h.Hash("Password1!")
	if err != nil || hash == "" {
		t.Fatal(err)
	}
	if !h.Check(hash, "Password1!") || h.Check(hash, "nope") {
		t.Fatal("check")
	}
}

func TestTokenHasher(t *testing.T) {
	th := NewTokenHasher()
	p, hash, prefix, err := th.NewPAT()
	if err != nil || len(p) < 10 || hash != th.Hash(p) || len(prefix) != 12 {
		t.Fatalf("%s %s %s %v", p, hash, prefix, err)
	}
	ap, ah, _, err := th.NewAgentToken("agnt_")
	if err != nil || ah != th.Hash(ap) || ap[:5] != "agnt_" {
		t.Fatal(err)
	}
}

func TestSessionManager(t *testing.T) {
	sm := NewSessionManager("secret", false)
	rec := httptest.NewRecorder()
	if err := sm.Issue(rec, 42); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	uid, err := sm.Parse(req)
	if err != nil || uid != 42 {
		t.Fatal(err, uid)
	}
	sm.Clear(rec)
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	if _, err := sm.Parse(req2); err == nil {
		t.Fatal("expected unauthorized")
	}
}

func TestSecretBox(t *testing.T) {
	if _, err := NewSecretBox(""); err == nil {
		t.Fatal("empty key")
	}
	box, err := NewSecretBox("dev-secrets-key")
	if err != nil {
		t.Fatal(err)
	}
	ct, err := box.EncryptString("hello-secret")
	if err != nil || len(ct) < 12 {
		t.Fatal(err, len(ct))
	}
	pt, err := box.DecryptString(ct)
	if err != nil || pt != "hello-secret" {
		t.Fatal(err, pt)
	}
	if _, err := box.Decrypt([]byte("short")); err == nil {
		t.Fatal("short ciphertext")
	}
	if KeyFingerprint("dev-secrets-key") == "" {
		t.Fatal("fingerprint")
	}
}
