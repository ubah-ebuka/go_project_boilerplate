package models

type UserPermission struct {
	ModelStruct
	UserId       uint `json:"user_id"`
	PermissionId uint `json:"permission_id"`
}
