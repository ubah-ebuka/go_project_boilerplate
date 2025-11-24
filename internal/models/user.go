package models

import (
	"time"

	"github.com/ubah-ebuka/go_project_boilerplate/config"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/enums"
)

type User struct {
	ModelStruct
	Type            enums.UserType         `json:"type"`
	FirstName       string                 `json:"first_name"`
	LastName        string                 `json:"last_name"`
	Email           string                 `json:"email"`
	Phone           string                 `json:"phone"`
	Password        string                 `json:"-"`
	Status          string                 `json:"status"`
	CurrencyCode    enums.CurrencyCode     `json:"currency_code"`
	EmailVerifiedAt *time.Time             `json:"email_verified_at"`
	PhoneVerifiedAt *time.Time             `json:"phone_verified_at"`
	LastLoginAt     *time.Time             `json:"last_login_at"`
	Roles           []*Role                `gorm:"many2many:user_roles;"`
	Permissions     []*Permission          `gorm:"many2many:user_permissions;"`
	AllPermissions  *map[string]Permission `gorm:"-" json:"permissions"`
}

func (u *User) AttachPermissions() {
	var roles []uint

	for _, role := range u.Roles {
		roles = append(roles, role.Id)
	}

	var permissionsByRole []Permission
	config.DB.Model(&Permission{}).
		Joins("Join role_permissions ON permissions.id = role_permissions.permission_id").
		Where("permissions.type", u.Type).
		Where("role_permissions.role_id IN (?)", roles).
		Find(&permissionsByRole)

	var permissionsByUser []Permission
	config.DB.Model(&Permission{}).
		Joins("Join user_permissions ON permissions.id = user_permissions.permission_id").
		Where("permissions.type", u.Type).
		Where("user_permissions.user_id=?", u.Id).
		Find(&permissionsByUser)

	allPermissions := append(permissionsByRole, permissionsByUser...)
	permissionMap := make(map[string]Permission, len(allPermissions))

	for _, permission := range allPermissions {
		permissionMap[permission.Identifier] = permission
	}

	u.AllPermissions = &permissionMap
}
