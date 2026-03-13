package domain

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusBanned   UserStatus = "banned"
	UserStatusPending  UserStatus = "pending"
)

type UserRole string

const (
	UserRoleMerchant    UserRole = "merchant"
	UserRoleMerchantAPI UserRole = "merchant-api"
	UserRoleCourier     UserRole = "courier"
	UserRoleAdmin       UserRole = "admin"
	UserRoleDriver      UserRole = "driver"
)
