package models

type RolePermission struct {
	ModelStruct
	RoleId       uint `json:"role_id"`
	PermissionId uint `json:"permission_id"`
}
