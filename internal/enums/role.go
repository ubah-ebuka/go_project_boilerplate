package enums

type Role string

const (
	ADMIN_ROLE       Role = "admin"
	CUSTOMER_ROLE    Role = "customer"
	SUPER_ADMIN_ROLE Role = "super_admin"
)

type RoleProperties struct {
	Type        UserType
	Description string
	Label       string
}

var RoleMeta = map[Role]RoleProperties{
	ADMIN_ROLE: {
		Type:        ADMIN,
		Description: "Administrator with admin dashboard access",
		Label:       "Admin",
	},
	CUSTOMER_ROLE: {
		Type:        CUSTOMER,
		Description: "Customer with access to basic customer features",
		Label:       "Customer",
	},
	SUPER_ADMIN_ROLE: {
		Type:        ADMIN,
		Description: "Super Administrator with full access to all features",
		Label:       "Super Admin",
	},
}
