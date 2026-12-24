package identity

import (
	"context"
	"time"

	"berryfresh/core/internal/common/contract"
	"berryfresh/core/internal/config"
	"berryfresh/core/internal/constants"
	"berryfresh/core/internal/database"
	"berryfresh/core/internal/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	cfg *config.Config
	db  *database.Database
}

func NewAuthHandler(cfg *config.Config, db *database.Database) *AuthHandler {
	return &AuthHandler{cfg: cfg, db: db}
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginData struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	ExpiresIn    int64    `json:"expires_in"`
	User         UserInfo `json:"user"`
}

type UserInfo struct {
	ID             string `json:"id"`
	Email          string `json:"email"`
	FullName       string `json:"full_name"`
	Role           string `json:"role"`
	OrganizationID string `json:"organization_id"`
	StoreID        string `json:"store_id"`
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := c.Bind().Body(&req); err != nil || req.Email == "" || req.Password == "" {
		return contract.SendError(c, fiber.StatusBadRequest, constants.ErrCodeValidation, "Email and password are required", nil)
	}

	ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
	defer cancel()

	var user UserInfo
	var passwordHash string
	var orgID, storeID *string

	if h.db != nil && h.db.Pool != nil {
		query := `
			SELECT u.id, u.email, u.full_name, u.password_hash, 
			       COALESCE(r.code, 'CUSTOMER') as role,
			       u.organization_id::text, u.assigned_store_id::text
			FROM identity.users u
			LEFT JOIN identity.user_roles ur ON ur.user_id = u.id
			LEFT JOIN identity.roles r ON r.id = ur.role_id
			WHERE u.email = $1 AND u.status = 'ACTIVE'
			LIMIT 1
		`
		err := h.db.Pool.QueryRow(ctx, query, req.Email).Scan(
			&user.ID, &user.Email, &user.FullName, &passwordHash,
			&user.Role, &orgID, &storeID,
		)

		if err != nil {
			return contract.SendError(c, fiber.StatusUnauthorized, constants.ErrCodeUnauthorized, "Invalid email or password", nil)
		}

		if orgID != nil {
			user.OrganizationID = *orgID
		}
		if storeID != nil {
			user.StoreID = *storeID
		}

		// Verify bcrypt password
		if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
			return contract.SendError(c, fiber.StatusUnauthorized, constants.ErrCodeUnauthorized, "Invalid email or password", nil)
		}
	} else {
		// Mock fallback for isolated development without database
		mockAccounts := map[string]struct {
			password string
			user     UserInfo
		}{
			"admin@berryfresh.com":     {password: "admin123", user: UserInfo{ID: "e0000000-0000-0000-0000-000000000001", Email: "admin@berryfresh.com", FullName: "Hendra Wijaya", Role: "ADMIN", OrganizationID: "a0000000-0000-0000-0000-000000000001"}},
			"cashier@berryfresh.com":   {password: "pos123", user: UserInfo{ID: "e0000000-0000-0000-0000-000000000002", Email: "cashier@berryfresh.com", FullName: "Siti Rahma", Role: "CASHIER", OrganizationID: "a0000000-0000-0000-0000-000000000001", StoreID: "c0000000-0000-0000-0000-000000000001"}},
			"manager@berryfresh.com":   {password: "mgr123", user: UserInfo{ID: "e0000000-0000-0000-0000-000000000003", Email: "manager@berryfresh.com", FullName: "Dewi Lestari", Role: "MANAGER", OrganizationID: "a0000000-0000-0000-0000-000000000001", StoreID: "c0000000-0000-0000-0000-000000000001"}},
			"warehouse@berryfresh.com": {password: "wh123", user: UserInfo{ID: "e0000000-0000-0000-0000-000000000004", Email: "warehouse@berryfresh.com", FullName: "Budi Santoso", Role: "WAREHOUSE", OrganizationID: "a0000000-0000-0000-0000-000000000001"}},
			"customer@berryfresh.com":  {password: "cust123", user: UserInfo{ID: "e0000000-0000-0000-0000-000000000005", Email: "customer@berryfresh.com", FullName: "Rina Kusuma", Role: "CUSTOMER", OrganizationID: "a0000000-0000-0000-0000-000000000001"}},
			"vincent@owner.com":        {password: "123", user: UserInfo{ID: "e0000000-0000-0000-0000-000000000011", Email: "vincent@owner.com", FullName: "Vincent Owner", Role: "OWNER", OrganizationID: "a0000000-0000-0000-0000-000000000001"}},
			"admin@mail.com":           {password: "123", user: UserInfo{ID: "e0000000-0000-0000-0000-000000000012", Email: "admin@mail.com", FullName: "Admin Mail", Role: "ADMIN", OrganizationID: "a0000000-0000-0000-0000-000000000001"}},
			"tests@mail.com":           {password: "123", user: UserInfo{ID: "e0000000-0000-0000-0000-000000000013", Email: "tests@mail.com", FullName: "Tests Admin", Role: "ADMIN", OrganizationID: "a0000000-0000-0000-0000-000000000001"}},
			"dino@mail.com":            {password: "123", user: UserInfo{ID: "e0000000-0000-0000-0000-000000000014", Email: "dino@mail.com", FullName: "Dino Staff", Role: "CASHIER", OrganizationID: "a0000000-0000-0000-0000-000000000001", StoreID: "c0000000-0000-0000-0000-000000000001"}},
			"dina@mail.com":            {password: "123", user: UserInfo{ID: "e0000000-0000-0000-0000-000000000015", Email: "dina@mail.com", FullName: "Dina Customer", Role: "CUSTOMER", OrganizationID: "a0000000-0000-0000-0000-000000000001"}},
		}

		acc, exists := mockAccounts[req.Email]
		if !exists {
			return contract.SendError(c, fiber.StatusUnauthorized, constants.ErrCodeUnauthorized, "User not found or database not available", nil)
		}
		if req.Password != acc.password {
			return contract.SendError(c, fiber.StatusUnauthorized, constants.ErrCodeUnauthorized, "Invalid credentials", nil)
		}
		user = acc.user
	}

	// Issue JWT token (valid for 24 hours)
	expiresIn := int64(86400)
	claims := middleware.UserClaims{
		UserID:         user.ID,
		Email:          user.Email,
		Role:           user.Role,
		OrganizationID: user.OrganizationID,
		StoreID:        user.StoreID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "Berry-Fresh-Core",
			Subject:   user.ID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(h.cfg.JWTAccessSecret))
	if err != nil {
		return contract.SendError(c, fiber.StatusInternalServerError, constants.ErrCodeInternal, "Failed to generate authentication token", nil)
	}

	return contract.OK(c, "Login successful", LoginData{
		AccessToken:  tokenString,
		RefreshToken: tokenString,
		ExpiresIn:    expiresIn,
		User:         user,
	}, nil)
}

func (h *AuthHandler) Me(c fiber.Ctx) error {
	userID, _ := c.Locals("user_id").(string)
	email, _ := c.Locals("email").(string)
	role, _ := c.Locals("role").(string)
	orgID, _ := c.Locals("organization_id").(string)
	storeID, _ := c.Locals("store_id").(string)

	fullName := "Authenticated User"
	if h.db != nil && h.db.Pool != nil && userID != "" {
		ctx, cancel := context.WithTimeout(c.Context(), 3*time.Second)
		defer cancel()
		_ = h.db.Pool.QueryRow(ctx, "SELECT full_name FROM identity.users WHERE id = $1", userID).Scan(&fullName)
	} else {
		fallbackNames := map[string]string{
			"admin@berryfresh.com":     "Hendra Wijaya",
			"cashier@berryfresh.com":   "Siti Rahma",
			"manager@berryfresh.com":   "Dewi Lestari",
			"warehouse@berryfresh.com": "Budi Santoso",
			"customer@berryfresh.com":  "Rina Kusuma",
			"vincent@owner.com":        "Vincent Owner",
			"admin@mail.com":           "Admin Mail",
			"tests@mail.com":           "Tests Admin",
			"dino@mail.com":            "Dino Staff",
			"dina@mail.com":            "Dina Customer",
		}
		if name, ok := fallbackNames[email]; ok {
			fullName = name
		}
	}

	return contract.OK(c, "Authenticated user retrieved successfully", UserInfo{
		ID:             userID,
		Email:          email,
		FullName:       fullName,
		Role:           role,
		OrganizationID: orgID,
		StoreID:        storeID,
	}, nil)
}
