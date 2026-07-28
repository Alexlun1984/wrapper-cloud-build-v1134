package fixture

const (
	RoleEmployee = "employee"
	RoleMaster   = "master"
	RoleHR       = "hr"
	RoleAdmin    = "admin"
	RoleStudent  = "student"
	RoleCurator  = "curator"
)

// CanActAsHR returns true when the role may use HR operational endpoints.
func CanActAsHR(role string) bool {
	return role == RoleHR || role == RoleAdmin
}

// CanActAsAdmin returns true only for the admin role.
func CanActAsAdmin(role string) bool {
	return role == RoleAdmin
}

// CanActAsCurator returns true when the role may manage the pre-hire student
// program: assign practicum tasks, review evidence, and advance a student's stage.
func CanActAsCurator(role string) bool {
	return role == RoleCurator || role == RoleHR || role == RoleAdmin
}
