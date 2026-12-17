// Command server 组合根：读 SERVER_PORT / DATABASE_URL，装配生成路由并起 HTTP 服务。
// 装配期 fail-fast：缺键/非法直接退出非零，不兜底不重试。
package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	_ "net/http/pprof" // ch029 画像采集：handler 落 DefaultServeMux
	"runtime"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"saas-identity-platform-go/internal/config"
	"saas-identity-platform-go/internal/impl/harness"
	"saas-identity-platform-go/internal/server"
)

func main() {
	port, err := config.Port()
	if err != nil {
		log.Fatalf("装配失败: %v", err)
	}
	dsn, err := config.DatabaseURL()
	if err != nil {
		log.Fatalf("装配失败: %v", err)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("装配失败: 数据库连接不可用: %v", err)
	}
	// ch029 画像采集：pprof 独立回环端口，不触 API mux 面（route-parity 查表不受扰）。
	// block/mutex 默认采样关闭（rate/fraction=0 采不到数），此处显式全量开启；
	// 采样开销与 patch 态口径见 xr-know-029 ch029 receipt-b1。
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)
	go func() {
		if err := http.ListenAndServe("127.0.0.1:6060", nil); err != nil {
			log.Printf("pprof 监听退出: %v", err)
		}
	}()

	// 绑全接口 ":port"（REQ-2026-002）：容器里绑 127.0.0.1 的话 host 端口映射
	// 打不进容器回环，deploy 探针必 connection refused。ktor 先例：
	// embeddedServer(Netty, port=…) 无 host 参数 = Netty 默认 0.0.0.0，dev/prod 同姿态。
	addr := fmt.Sprintf(":%d", port)
	srv := server.New(addr, harness.Assemble(db))
	slog.Info("listening", "addr", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("服务退出: %v", err)
	}
}
