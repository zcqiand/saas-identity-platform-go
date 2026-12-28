package api

// admin_users_impl.go — tag: admin-users 的 ServerInterface 落地（M01.F05.I01）。
// 平台级（不 tenant-scoped）：JWT 必需、不做路径租户校验，语义锚 nextjs 正源 /
// rails 镜像（2026-11-05 人裁 shared 新 op；本仓 gen 曾停旧 commit 漏同步，
// 2026-12-28 invitations 收口批 regen 后 ServerInterface 钉出补齐——rails 同款指纹）。

import (
	"net/http"
	"strings"

	genapi "saas-identity-platform-go/internal/gen/api"
	familyerrors "saas-identity-platform-go/internal/impl/errors"
	"saas-identity-platform-go/internal/impl/render"
	"saas-identity-platform-go/internal/impl/service"
)

// AdminUsersListSysUsers GET /api/v1/admin/users —— 平台级用户列表（M01.F05.I01）。
func (s *Server) AdminUsersListSysUsers(w http.ResponseWriter, r *http.Request, params genapi.AdminUsersListSysUsersParams) {
	if _, ok := s.auth(w, r); !ok {
		return
	}
	page, pageSize, ok := pageParams(w, params.Page, params.PageSize)
	if !ok {
		return
	}
	query := ""
	if params.Query != nil {
		query = strings.TrimSpace(*params.Query)
	}
	payload, err := (&service.AdminUsersService{DB: s.DB}).List(query, page, pageSize)
	if err != nil {
		familyerrors.Write(w, err)
		return
	}
	render.WriteJSON(w, http.StatusOK, payload)
}
