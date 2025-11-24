package enums

type UserType string

const (
	ADMIN    UserType = "admin"
	CUSTOMER UserType = "customer"
)

var UserTypeOptions = [...]UserType{ADMIN, CUSTOMER}
