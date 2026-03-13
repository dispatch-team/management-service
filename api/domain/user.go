package domain

type AuthenticatedUser struct {
	UserID        string
	Username      string
	Email         string
	EmailVerified bool
	FirstName     string
	LastName      string
	FullName      string
	ClientRoles   []string
	SessionID     string
}

func (user *AuthenticatedUser) hasRole(role UserRole) bool {
	for _, r := range user.ClientRoles {
		if r == string(role) {
			return true
		}
	}

	return false
}

func (user *AuthenticatedUser) IsMerchant() bool {
	return user.hasRole(UserRoleMerchant) || user.hasRole(UserRoleMerchantAPI)
}

func (user *AuthenticatedUser) IsAdmin() bool {
	return user.hasRole(UserRoleAdmin)
}

func (user *AuthenticatedUser) IsCourier() bool {
	return user.hasRole(UserRoleCourier)
}

func (user *AuthenticatedUser) IsDriver() bool {
	return user.hasRole(UserRoleDriver)
}
