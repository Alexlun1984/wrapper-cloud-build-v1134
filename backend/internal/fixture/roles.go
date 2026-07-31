package fixture

import "strings"

const (
	RoleEmployee = "employee"
	RoleMaster   = "master"
	RoleHR       = "hr"
	RoleAdmin    = "admin"
	RoleStudent  = "student"
	RoleCurator  = "curator"
	RoleApprover = "approver"
)

// DefaultRegistrationApproverEmail is the bootstrap owner of the invite/Google queue.
const DefaultRegistrationApproverEmail = "marsianinp6@gmail.com"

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

// NormalizeEmailAllowlist lowercases and trims a CSV-style email list.
func NormalizeEmailAllowlist(emails []string) []string {
	out := make([]string, 0, len(emails))
	seen := make(map[string]struct{}, len(emails))
	for _, email := range emails {
		email = strings.ToLower(strings.TrimSpace(email))
		if email == "" {
			continue
		}
		if _, ok := seen[email]; ok {
			continue
		}
		seen[email] = struct{}{}
		out = append(out, email)
	}
	return out
}

// EmailInAllowlist reports whether email is present in the fixed approver list.
func EmailInAllowlist(email string, allowedEmails []string) bool {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return false
	}
	for _, allowed := range NormalizeEmailAllowlist(allowedEmails) {
		if allowed == email {
			return true
		}
	}
	return false
}

// CanApproveRegistrations grants access to the invite/Google approval queue.
// Only a fixed allowlist of emails may approve — never the platform HR role alone.
func CanApproveRegistrations(actor ReviewActor, allowedEmails []string) bool {
	return EmailInAllowlist(actor.Email, allowedEmails)
}
