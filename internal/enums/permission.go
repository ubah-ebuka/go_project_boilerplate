package enums

type Permission string

const (
	ACCESS_CUSTOMER_DASHBOARD     Permission = "access_customer_dashboard"
	ACCESS_ADMIN_DASHBOARD        Permission = "access_admin_dashboard"
	ADD_ADMIN                     Permission = "add_admin"
	ADMIN_UPDATE_APP_SETTINGS     Permission = "admin_update_app_settings"
	MAP_ROLE_PERMISSIONS          Permission = "map_role_permissions"
	MAP_USER_PERMISSIONS          Permission = "map_user_permissions"
	ADMIN_GET_PAGINATED_CUSTOMERS Permission = "admin_get_paginated_customers"
	ADMIN_GET_PAGINATED_ADMINS    Permission = "admin_get_paginated_admins"
	ADMIN_ADD_ROLE                Permission = "admin_add_role"
	ADMIN_UPDATE_USER_STATUS      Permission = "admin_update_user_status"
	ADMIN_ADD_PERMISSION          Permission = "admin_add_permission"
	ADMIN_CHANGE_CUSTOMER_ROLE    Permission = "admin_change_customer_role"
	ADMIN_CHANGE_ADMIN_ROLE       Permission = "admin_change_admin_role"
)

type PermissionProperties struct {
	Type        UserType
	Description string
	Label       string
	Roles       []Role
}

var PermissionMeta = map[Permission]PermissionProperties{
	ACCESS_CUSTOMER_DASHBOARD: {
		Type:        CUSTOMER,
		Description: "Allows access to the customer dashboard",
		Label:       "Customer Dashboard Access",
		Roles:       []Role{CUSTOMER_ROLE},
	},
	ACCESS_ADMIN_DASHBOARD: {
		Type:        ADMIN,
		Description: "Allows access to the admin dashboard",
		Label:       "Admin Dashboard Access",
		Roles:       []Role{ADMIN_ROLE, SUPER_ADMIN_ROLE},
	},
	ADD_ADMIN: {
		Type:        ADMIN,
		Description: "Allows access to add admin",
		Label:       "Add Admin",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
	ADMIN_UPDATE_APP_SETTINGS: {
		Type:        ADMIN,
		Description: "Allows access to update app settings",
		Label:       "Update App Settings",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
	MAP_ROLE_PERMISSIONS: {
		Type:        ADMIN,
		Description: "Allows admin to map permissions to roles",
		Label:       "Map Role Permissions",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
	MAP_USER_PERMISSIONS: {
		Type:        ADMIN,
		Description: "Allows admin to map permissions to user",
		Label:       "Map User Permissions",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
	ADMIN_GET_PAGINATED_CUSTOMERS: {
		Type:        ADMIN,
		Description: "Allows admin to get paginated list of customers",
		Label:       "Get Paginated List of Customers",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
	ADMIN_GET_PAGINATED_ADMINS: {
		Type:        ADMIN,
		Description: "Allows admin to get paginated list of admins",
		Label:       "Get Paginated List of Admins",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
	ADMIN_ADD_ROLE: {
		Type:        ADMIN,
		Description: "Allows admin to add new roles",
		Label:       "Add New Role",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
	ADMIN_UPDATE_USER_STATUS: {
		Type:        ADMIN,
		Description: "Allows admin to update user status",
		Label:       "Admin Update User Status",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
	ADMIN_ADD_PERMISSION: {
		Type:        ADMIN,
		Description: "Allows admin to add new permissions",
		Label:       "Add New Permission",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
	ADMIN_CHANGE_CUSTOMER_ROLE: {
		Type:        ADMIN,
		Description: "Allows admin to change customer role",
		Label:       "Change Customer Role",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
	ADMIN_CHANGE_ADMIN_ROLE: {
		Type:        ADMIN,
		Description: "Allows admin to change admin role",
		Label:       "Change Admin Role",
		Roles:       []Role{SUPER_ADMIN_ROLE},
	},
}
