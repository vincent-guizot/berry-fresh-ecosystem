package constants

// Standard API response messages and defaults.
const (
	AppVersion        = "1.0.0"
	ServiceName       = "berryfresh-core"
	DefaultPage       = 1
	DefaultPageLimit  = 20
	MaxPageLimit      = 100
	HeaderRequestID   = "X-Request-Id"
	LocalRequestIDKey = "request_id"
	MsgOK             = "Request processed successfully"
	MsgCreated        = "Resource created successfully"
	MsgUpdated        = "Resource updated successfully"
	MsgDeleted        = "Resource deleted successfully"
)

// Error codes returned inside the standardized error envelope.
const (
	ErrCodeBadRequest   = "BAD_REQUEST"
	ErrCodeUnauthorized = "UNAUTHORIZED"
	ErrCodeForbidden    = "FORBIDDEN"
	ErrCodeNotFound     = "NOT_FOUND"
	ErrCodeConflict     = "CONFLICT"
	ErrCodeValidation   = "VALIDATION_ERROR"
	ErrCodeInternal     = "INTERNAL_ERROR"
	ErrCodeUnavailable  = "SERVICE_UNAVAILABLE"
)

// Role codes supported by Berry Fresh governance.
const (
	RoleOwner     = "OWNER"
	RoleAdmin     = "ADMIN"
	RoleManager   = "MANAGER"
	RoleWarehouse = "WAREHOUSE"
	RoleCashier   = "CASHIER"
	RoleFarmer    = "FARMER"
	RoleCustomer  = "CUSTOMER"
)
