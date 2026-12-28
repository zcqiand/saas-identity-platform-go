package service

// admin_users_service.go — 平台用户管理语义（镜像 rails AdminUsersController，
// M01.F05.I01）。平台级（不 tenant-scoped）：全平台 sys_user 本体查询，
// DTO 不带凭据（契约 SysUser 无 password 字段）。与 M00.F02 不同维度——
// M00.F02 管租户内成员关系，本面管全平台用户本体（REQ-2026-038）。

import (
	"gorm.io/gorm"

	"saas-identity-platform-go/internal/gen/entity"
	"saas-identity-platform-go/internal/impl/service/family"
)

// AdminUsersService 平台用户面。
type AdminUsersService struct {
	DB *gorm.DB
}

// List 平台用户列表：query contains 匹配 username/email（ILIKE 大小写不敏感）、
// 缺省列全量；分页 0 基 Page 信封；created_at DESC。
func (s *AdminUsersService) List(query string, page, pageSize int) (map[string]any, error) {
	q := s.DB.Model(&entity.SysUser{})
	if query != "" {
		pat := "%" + query + "%"
		q = q.Where("username ILIKE ? OR email ILIKE ?", pat, pat)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	var users []entity.SysUser
	if err := q.Order("created_at DESC").
		Limit(pageSize).Offset(page * pageSize).Find(&users).Error; err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(users))
	for i := range users {
		u := &users[i]
		items = append(items, map[string]any{
			"id":         u.Id,
			"username":   u.Username,
			"email":      u.Email,
			"mobile":     u.Mobile,
			"status":     family.UserStatus(u.Status),
			"created_at": u.CreatedAt,
			"updated_at": u.UpdatedAt,
		})
	}
	return map[string]any{
		"items":     items,
		"page":      page,
		"page_size": pageSize,
		"total":     total,
	}, nil
}
