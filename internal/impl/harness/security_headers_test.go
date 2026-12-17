package harness

// security_headers_test.go — 安全响应头中间件 feature test（xr-know-029
// chapter-030 加固实做）：三头全域（nosniff/DENY/no-referrer 出现在 200/302/404
// 全出口）；CSP 仅 /api-docs 前缀面；既有行为零回归（health 体/文档面 302/CORS
// 预检 204 不变——cors_test.go 与 docs_face_test.go 既有用例同链复验）。

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func setEnvAssemble(t *testing.T) http.Handler {
	t.Setenv("SAAS_CORS_ALLOWED_ORIGINS", "http://localhost:5101")
	return Assemble(nil)
}

func TestSecurityHeadersOnAllResponses(t *testing.T) {
	h := setEnvAssemble(t)
	for _, path := range []string{"/health", "/api-docs/index.html", "/no-such-path"} {
		req := httptest.NewRequest("GET", path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if v := rec.Header().Get("X-Content-Type-Options"); v != "nosniff" {
			t.Fatalf("GET %s X-Content-Type-Options 期望 nosniff，得到 %q", path, v)
		}
		if v := rec.Header().Get("X-Frame-Options"); v != "DENY" {
			t.Fatalf("GET %s X-Frame-Options 期望 DENY，得到 %q", path, v)
		}
		if v := rec.Header().Get("Referrer-Policy"); v != "no-referrer" {
			t.Fatalf("GET %s Referrer-Policy 期望 no-referrer，得到 %q", path, v)
		}
	}
}

func TestSecurityHeadersCSPOnlyOnDocsFace(t *testing.T) {
	h := setEnvAssemble(t)
	for _, path := range []string{"/api-docs", "/api-docs/", "/api-docs/index.html", "/api-docs/openapi.json"} {
		req := httptest.NewRequest("GET", path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		csp := rec.Header().Get("Content-Security-Policy")
		if !strings.Contains(csp, "default-src 'self'") {
			t.Fatalf("GET %s 文档面应有 CSP（default-src 'self'），得到 %q", path, csp)
		}
	}
	for _, path := range []string{"/health", "/no-such-path"} {
		req := httptest.NewRequest("GET", path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if csp := rec.Header().Get("Content-Security-Policy"); csp != "" {
			t.Fatalf("GET %s 非文档面不应带 CSP，得到 %q", path, csp)
		}
	}
}

func TestSecurityHeadersNoBehaviorRegression(t *testing.T) {
	h := setEnvAssemble(t)
	// health 体不变
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Body.String() != `{"ok":true,"mode":"go"}` {
		t.Fatalf("GET /health 应 200 + 原体，得到 %d %q", rec.Code, rec.Body.String())
	}
	// 文档面 302 语义不变
	req = httptest.NewRequest("GET", "/api-docs", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 302 || rec.Header().Get("Location") != "/api-docs/index.html" {
		t.Fatalf("GET /api-docs 应 302 → index.html，得到 %d", rec.Code)
	}
	// CORS 预检 204 链路穿透安全头层不变
	req = httptest.NewRequest("OPTIONS", "/api/me", nil)
	req.Header.Set("Origin", "http://localhost:5101")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 204 {
		t.Fatalf("预检应 204，得到 %d", rec.Code)
	}
	if v := rec.Header().Get("X-Frame-Options"); v != "DENY" {
		t.Fatalf("预检 204 也应带安全头，得到 XFO=%q", v)
	}
}
