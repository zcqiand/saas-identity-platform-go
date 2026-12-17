// Package render — 响应渲染（镜像 rails render_camel / ApiSupport::JsonCamelizeKey）。
//
// 语义：map 键 snake→camel 深变换、nil 值键直接丢弃（可选字段缺失 = 键不出现，
// 不是 "field":null）、数组保序递归、标量原样。生成 DTO（genapi models）自带
// camel JSON tag，直接编码即可；本包服务的是 service 层构造的动态 map 形状
// （login payload、菜单树等）。
package render

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
)

// Camelize 深变换 v 并返回新值（不修改入参）。
func Camelize(v any) any {
	switch typed := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for k, val := range typed {
			if val == nil {
				continue // nil 值键直接丢弃（rails 口径）
			}
			out[camelKey(k)] = Camelize(val)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, val := range typed {
			out[i] = Camelize(val)
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(typed))
		for i, val := range typed {
			out[i] = Camelize(val).(map[string]any)
		}
		return out
	default:
		return v
	}
}

// camelKeyCache — camelKey 记忆化缓存（ch029 修复实录③）。camelKey 是纯函数（同输入恒同输出），
// 键空间=service 层 map 字面量与 DTO 的固定 snake 键集合（有限集，无用户可控键路径），可安全缓存；
// 护栏=总量 camelKeyCacheMax 封顶（超限只算不存，防动态路径意外混入任意键撑爆内存）。
// pprof 实测 Camelize alloc cum 132.55MB，其中 camelKey 的 Split+ToUpper+Builder 分配为主，
// 缓存后同键仅首次计算；map 重建本身是「不修改入参、丢 nil 键」契约的一部分，不在此消。
var (
	camelKeyCache     sync.Map // map[string]string（string→string）
	camelKeyCacheSize atomic.Int64
)

const camelKeyCacheMax = 8192

func camelKey(k string) string {
	if c, ok := camelKeyCache.Load(k); ok {
		return c.(string)
	}
	if !strings.Contains(k, "_") {
		// 无下划线键旧实现 Builder 拼接结果与原串逐字节相同（i==0 原样写出），直返原串零分配
		return k
	}
	c := camelKeyCompute(k)
	if camelKeyCacheSize.Load() < camelKeyCacheMax {
		if _, loaded := camelKeyCache.LoadOrStore(k, c); !loaded {
			camelKeyCacheSize.Add(1)
		}
	}
	return c
}

func camelKeyCompute(k string) string {
	parts := strings.Split(k, "_")
	var b strings.Builder
	for i, p := range parts {
		if p == "" {
			continue
		}
		if i == 0 {
			b.WriteString(p)
		} else {
			b.WriteString(strings.ToUpper(p[:1]) + p[1:])
		}
	}
	return b.String()
}

// WriteJSON 以 camel 语义编码响应（service 层动态 map 用；DTO 直出也走此处，
// Camelize 对非 map/slice 值原样透传，无副作用）。
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	if err := enc.Encode(Camelize(v)); err != nil {
		// 头已写，只能中断半截响应——编码失败是编程错误，fail-loud 于日志侧
		panic(err)
	}
}
