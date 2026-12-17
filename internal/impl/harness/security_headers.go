// security_headers.go — app 层安全响应头中间件（xr-know-029 chapter-030 加固实做；
// B1 盘点 E1 缺口收口）：全部响应加 X-Content-Type-Options: nosniff /
// X-Frame-Options: DENY / Referrer-Policy: no-referrer；HTML 文档面（/api-docs
// 路由面）加 Content-Security-Policy。对 API JSON 响应零行为扰动（响应头纯增量）。
//
// CSP 基线：default-src 'self'，另两处放宽有因——index.html 引一段内联引导脚本
// （SwaggerUIBundle 装配）且 swagger-ui 运行时注入内联样式，故 script-src/style-src
// 加 'unsafe-inline'；favicon 为本地静态件，img-src 收 'self' data:。
// object-src/base-uri 直接封死（保守基线零放宽）。
//
// HSTS 不在 app 层加（TLS 终结=nginx 层，deploy/nginx-vps.conf.example:43 已有
// max-age=31536000；app 层明文姿态下加 HSTS 反而违规范语义）。

package harness

import (
	"net/http"
	"strings"
)

// docsFaceCSP Swagger 文档面 CSP（值在 commit message 与证据 log 同步留档）。
const docsFaceCSP = "default-src 'self'; script-src 'self' 'unsafe-inline'; " +
	"style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"object-src 'none'; base-uri 'self'"

// withSecurityHeaders 安全响应头中间件（Assemble 最外层；头在进 next 前落位，
// 404/302/204 等全部出口统一带）。CSP 仅限 /api-docs 前缀路由面，API JSON 面
// 不加（文档面专属指令，非全域语义）。
func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api-docs") {
			h.Set("Content-Security-Policy", docsFaceCSP)
		}
		next.ServeHTTP(w, r)
	})
}
