package httpx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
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

func TestWriteErr_DomainErrorMapping(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"sentinel-not-found", domain.ErrNotFound, 404, "资源不存在"},
		{"wrapped-not-found", domain.ErrNotFound.Wrap(errors.New("missing path")), 404, "资源不存在"},
		{"invalid-input-wrapped", domain.ErrInvalidInput.Wrap(errors.New("bad name")), 400, "请求参数不合法"},
		{"plain-error-becomes-500", errors.New("boom"), 500, "服务器内部错误"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		WriteErr(rec, tc.err)
		if rec.Code != tc.status {
			t.Fatalf("%s: status %d, want %d", tc.name, rec.Code, tc.status)
		}
		if !strings.Contains(rec.Body.String(), tc.body) {
			t.Fatalf("%s: body %q, want %q", tc.name, rec.Body.String(), tc.body)
		}
		if strings.Contains(rec.Body.String(), "boom") || strings.Contains(rec.Body.String(), "missing path") {
			t.Fatalf("%s: cause leaked into response body", tc.name)
		}
	}
}

func TestWriteErr_LogsServerErrorCause(t *testing.T) {
	var logged error
	orig := logErr
	logErr = func(err error) { logged = err }
	defer func() { logErr = orig }()

	rec := httptest.NewRecorder()
	cause := errors.New("disk exploded")
	WriteErr(rec, domain.ErrInternal.Wrap(cause))
	if !errors.Is(logged, cause) {
		t.Fatal("root cause should be logged for 5xx")
	}
	// 4xx errors are not logged (client mistakes).
	logged = nil
	rec = httptest.NewRecorder()
	WriteErr(rec, domain.ErrNotFound.Wrap(cause))
	if logged != nil {
		t.Fatal("4xx cause should not be logged")
	}
}
