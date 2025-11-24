package models

type UserRole struct {
	ModelStruct
	UserId uint `json:"user_id"`
	RoleId uint `json:"role_id"`
}
