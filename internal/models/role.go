package models

import "github.com/ubah-ebuka/go_project_boilerplate/internal/enums"

type Role struct {
	ModelStruct
	Name        string
	Identifier  string
	Type        enums.UserType
	Description string
	Users       []*User       `gorm:"many2many:user_roles;"`
	Permissions []*Permission `gorm:"many2many:role_permissions;"`
}
