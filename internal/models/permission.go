package models

import "github.com/ubah-ebuka/go_project_boilerplate/internal/enums"

type Permission struct {
	ModelStruct
	Name        string
	Identifier  string
	Type        enums.UserType
	Description string
	Users       []*User `gorm:"many2many:user_permissions;"`
	Roles       []*Role `gorm:"many2many:role_permissions;"`
}
