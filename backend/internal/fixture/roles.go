package fixture

const (
	RoleEmployee = "employee"
	RoleMaster   = "master"
	RoleHR       = "hr"
	RoleAdmin    = "admin"
)

// CanActAsHR returns true when the role may use HR operational endpoints.
func CanActAsHR(role string) bool {
	return role == RoleHR || role == RoleAdmin
}

// CanActAsAdmin returns true only for the admin role.
func CanActAsAdmin(role string) bool {
	return role == RoleAdmin
}
