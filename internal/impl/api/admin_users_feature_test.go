package api_test

// admin_users_feature_test.go — tag: admin-users 的 Feature 测试（M01.F05.I01）。
// 语义逐 rails AdminUsersController / nextjs 正源平移：平台级（不 tenant-scoped）
// JWT 必需；query contains 匹配 username/email（大小写不敏感）；分页 0 基 Page 信封
// （默认 0/20）；created_at DESC；DTO 不带凭据（契约 SysUser 无 password 字段）。

import (
	"net/http"
	"testing"
)

func adminUsersBase() string {
	return "/api/v1/admin/users"
}

// fn: M01.F05.I01
func TestAdminUsersListEnvelopeAndQueryFilter(t *testing.T) {
	mux, fx, _ := featureMux(t)
	tok := loginForToken(t, mux, fx)

	// 无 token → 401（平台级 JWT 必需）
	if rec := getWithBearer(mux, adminUsersBase(), ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("无 token 应 401: %d", rec.Code)
	}

	// 造两个可区分用户（经成员创建链，落真 sys_user 行）
	createMember(t, mux, tok, fx, "go_adm_q")
	createMember(t, mux, tok, fx, "go_adm_r")

	rec := getWithBearer(mux, adminUsersBase(), tok)
	if rec.Code != 200 {
		t.Fatalf("list 应 200，得到 %d: %s", rec.Code, rec.Body.String())
	}
	body := decodeBody(rec)
	for _, key := range []string{"items", "page", "pageSize", "total"} {
		if _, ok := body[key]; !ok {
			t.Fatalf("分页信封缺 %s: %v", key, body)
		}
	}
	if body["page"] != float64(0) || body["pageSize"] != float64(20) {
		t.Fatalf("分页默认值应为 0/20: %v %v", body["page"], body["pageSize"])
	}
	// total 相对基线断言：种子行数不钉死（fixture 随家族种子演进），本用例只认
	// 「创建链 +2 落进平台列表」
	base, ok := body["total"].(float64)
	if !ok || base < 3 {
		t.Fatalf("total 应 >= 3（alice+2，种子行另计）: %v", body["total"])
	}

	// DTO 形状：种子用户在列、无 password、五字段齐
	found := false
	for _, it := range body["items"].([]any) {
		row, ok := it.(map[string]any)
		if !ok {
			t.Fatalf("items 元素形状不符: %v", it)
		}
		if row["username"] != fx.User.Username {
			continue
		}
		found = true
		if _, bad := row["password"]; bad {
			t.Fatalf("DTO 不应带 password: %v", row)
		}
		for _, key := range []string{"id", "email", "status", "createdAt", "updatedAt"} {
			if _, ok := row[key]; !ok {
				t.Fatalf("DTO 缺 %s: %v", key, row)
			}
		}
	}
	if !found {
		t.Fatalf("种子用户 %s 应在平台列表: %v", fx.User.Username, body["items"])
	}

	// query contains（username 片段，大小写不敏感）：命中 1、全大写片段同样命中
	for _, q := range []string{"go_adm_q", "GO_ADM_Q", "adm_q"} {
		rec := getWithBearer(mux, adminUsersBase()+"?query="+q, tok)
		if rec.Code != 200 {
			t.Fatalf("query=%s 应 200: %d %s", q, rec.Code, rec.Body.String())
		}
		qb := decodeBody(rec)
		if qb["total"] != float64(1) {
			t.Fatalf("query=%s total 应为 1: %v", q, qb["total"])
		}
		items := qb["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["username"] != "go_adm_q" {
			t.Fatalf("query=%s 命中形状不符: %v", q, items)
		}
	}

	// query 不命中 → total 0 + items 空数组
	rec = getWithBearer(mux, adminUsersBase()+"?query=zzz_no_such", tok)
	qb := decodeBody(rec)
	if qb["total"] != float64(0) {
		t.Fatalf("不命中 total 应为 0: %v", qb["total"])
	}
	if items, ok := qb["items"].([]any); !ok || len(items) != 0 {
		t.Fatalf("不命中 items 应为空数组: %v", qb["items"])
	}

	// 分页窗口：pageSize=1 → items 截 1 条，total 不变
	rec = getWithBearer(mux, adminUsersBase()+"?pageSize=1", tok)
	pb := decodeBody(rec)
	if pb["total"] != base || len(pb["items"].([]any)) != 1 {
		t.Fatalf("pageSize=1 窗口形状不符: total=%v len=%d", pb["total"], len(pb["items"].([]any)))
	}
}

// fn: M01.F05.I01
func TestAdminUsersListQueryEmailMatch(t *testing.T) {
	mux, fx, _ := featureMux(t)
	tok := loginForToken(t, mux, fx)
	createMember(t, mux, tok, fx, "go_adm_e") // email = go_adm_e@test.local

	// query contains 命中 email 片段（alice 等其余行不混入）
	rec := getWithBearer(mux, adminUsersBase()+"?query=go_adm_e@test.local", tok)
	if rec.Code != 200 {
		t.Fatalf("list 应 200: %d %s", rec.Code, rec.Body.String())
	}
	qb := decodeBody(rec)
	if qb["total"] != float64(1) {
		t.Fatalf("email 片段 total 应为 1: %v", qb["total"])
	}
	items := qb["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["username"] != "go_adm_e" {
		t.Fatalf("email 命中形状不符: %v", items)
	}
}
