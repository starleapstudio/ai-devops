package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSONErrorDecode(t *testing.T) {
	rec := httptest.NewRecorder()
	JSON(rec, 201, map[string]string{"ok": "1"})
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), "ok") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	Error(rec, 400, "bad")
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "bad") {
		t.Fatal(rec.Body.String())
	}
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"a":1}`))
	var dst struct {
		A int `json:"a"`
	}
	if err := DecodeJSON(req, &dst); err != nil || dst.A != 1 {
		t.Fatal(err, dst)
	}
	req = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"x":1}`))
	if err := DecodeJSON(req, &dst); err == nil {
		t.Fatal("expected unknown field error")
	}
}
