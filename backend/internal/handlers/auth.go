package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"findomax/backend/internal/config"
	"findomax/backend/internal/database"
	"findomax/backend/internal/models"
	"findomax/backend/internal/services"
	"findomax/backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	cfg          *config.Config
	emailService *services.EmailService
}

func NewAuthHandler(cfg *config.Config, emailService *services.EmailService) *AuthHandler {
	return &AuthHandler{
		cfg:          cfg,
		emailService: emailService,
	}
}

// RegisterRequest represents the registration request payload
type RegisterRequest struct {
	Email             string `json:"email" binding:"required,email"`
	Password          string `json:"password" binding:"required,min=8"`
	FirstName         string `json:"first_name"`
	LastName          string `json:"last_name"`
	Phone             string `json:"phone"`
	PreferredLanguage string `json:"preferred_language"`
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if user already exists
	var existingUser models.User
	if err := database.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
		return
	}

	// Create new user
	user := models.User{
		Email:             req.Email,
		Role:              models.RoleUser,
		FirstName:         req.FirstName,
		LastName:          req.LastName,
		Phone:             req.Phone,
		PreferredLanguage: req.PreferredLanguage,
		IsActive:          true,
	}

	if err := user.SetPassword(req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// Generate JWT tokens
	accessToken, err := utils.GenerateJWT(&user, h.cfg.JWT.Secret, h.cfg.JWT.Expiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	refreshToken, err := utils.GenerateRefreshToken(&user, h.cfg.JWT.Secret, h.cfg.JWT.RefreshTokenExpiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate refresh token"})
		return
	}

	// Log activity
	activity := models.Activity{
		UserID:      &user.ID,
		Action:      "user.registered",
		EntityType:  "user",
		EntityID:    &user.ID,
		Description: fmt.Sprintf("User %s registered", user.Email),
		IPAddress:   c.ClientIP(),
		UserAgent:   c.GetHeader("User-Agent"),
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusCreated, gin.H{
		"message":       "Registration successful",
		"user":          sanitizeUser(&user),
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Login handles user login with email/password
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find user
	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check if user is active
	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "Account is deactivated"})
		return
	}

	// Verify password
	if !user.CheckPassword(req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Generate JWT tokens
	accessToken, err := utils.GenerateJWT(&user, h.cfg.JWT.Secret, h.cfg.JWT.Expiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	refreshToken, err := utils.GenerateRefreshToken(&user, h.cfg.JWT.Secret, h.cfg.JWT.RefreshTokenExpiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate refresh token"})
		return
	}

	// Log activity
	activity := models.Activity{
		UserID:      &user.ID,
		Action:      "user.login",
		EntityType:  "user",
		EntityID:    &user.ID,
		Description: fmt.Sprintf("User %s logged in", user.Email),
		IPAddress:   c.ClientIP(),
		UserAgent:   c.GetHeader("User-Agent"),
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusOK, gin.H{
		"message":       "Login successful",
		"user":          sanitizeUser(&user),
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

// RequestOTPRequest represents the OTP request payload
type RequestOTPRequest struct {
	Email string           `json:"email" binding:"required,email"`
	Role  models.UserRole  `json:"role" binding:"required,oneof=admin police"`
}

// RequestOTP sends an OTP code to admin/police email
func (h *AuthHandler) RequestOTP(c *gin.Context) {
	var req RequestOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if user exists with the specified role
	var user models.User
	err := database.DB.Where("email = ? AND role = ?", req.Email, req.Role).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "No account found with this email and role"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check if user is active
	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "Account is deactivated"})
		return
	}

	// Generate OTP
	otpCode, err := services.GenerateOTP()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate OTP"})
		return
	}

	// Store OTP in database
	otp := models.OTPCode{
		Email:     req.Email,
		Code:      otpCode,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		Used:      false,
	}
	if err := database.DB.Create(&otp).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store OTP"})
		return
	}

	// Send OTP via email
	if err := h.emailService.SendOTP(req.Email, otpCode); err != nil {
		log.Printf("Failed to send OTP email: %v", err)
		// In development, log the OTP code
		if h.cfg.App.Env == "development" {
			log.Printf("🔐 OTP for %s: %s", req.Email, otpCode)
		}
		// Don't fail the request if email fails in development
		if h.cfg.App.Env != "development" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send OTP email"})
			return
		}
	}

	// Log activity
	activity := models.Activity{
		UserID:      &user.ID,
		Action:      "otp.requested",
		EntityType:  "user",
		EntityID:    &user.ID,
		Description: fmt.Sprintf("OTP requested for %s", user.Email),
		IPAddress:   c.ClientIP(),
		UserAgent:   c.GetHeader("User-Agent"),
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusOK, gin.H{
		"message": "OTP sent to your email",
	})
}

// VerifyOTPRequest represents the OTP verification payload
type VerifyOTPRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

// VerifyOTP verifies OTP and returns JWT tokens
func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var req VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find OTP
	var otp models.OTPCode
	err := database.DB.Where("email = ? AND code = ? AND used = ?", req.Email, req.Code, false).
		Order("created_at DESC").
		First(&otp).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired OTP"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check if OTP is expired
	if time.Now().After(otp.ExpiresAt) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "OTP has expired"})
		return
	}

	// Mark OTP as used
	otp.Used = true
	database.DB.Save(&otp)

	// Get user
	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
		return
	}

	// Generate JWT tokens
	accessToken, err := utils.GenerateJWT(&user, h.cfg.JWT.Secret, h.cfg.JWT.Expiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	refreshToken, err := utils.GenerateRefreshToken(&user, h.cfg.JWT.Secret, h.cfg.JWT.RefreshTokenExpiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate refresh token"})
		return
	}

	// Log activity
	activity := models.Activity{
		UserID:      &user.ID,
		Action:      "user.login.otp",
		EntityType:  "user",
		EntityID:    &user.ID,
		Description: fmt.Sprintf("User %s logged in via OTP", user.Email),
		IPAddress:   c.ClientIP(),
		UserAgent:   c.GetHeader("User-Agent"),
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusOK, gin.H{
		"message":       "Login successful",
		"user":          sanitizeUser(&user),
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

// PasswordResetRequestRequest represents password reset request payload
type PasswordResetRequestRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// PasswordResetRequest initiates password reset process
func (h *AuthHandler) PasswordResetRequest(c *gin.Context) {
	var req PasswordResetRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find user
	var user models.User
	err := database.DB.Where("email = ?", req.Email).First(&user).Error
	if err != nil {
		// Don't reveal if email exists or not
		c.JSON(http.StatusOK, gin.H{
			"message": "If the email exists, a password reset link has been sent",
		})
		return
	}

	// Generate reset token
	resetToken, err := services.GenerateResetToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate reset token"})
		return
	}

	// Store reset token
	passwordReset := models.PasswordReset{
		UserID:    user.ID,
		Token:     resetToken,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		Used:      false,
	}
	if err := database.DB.Create(&passwordReset).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store reset token"})
		return
	}

	// Send reset email
	if err := h.emailService.SendPasswordReset(user.Email, resetToken, h.cfg.App.FrontendURL); err != nil {
		log.Printf("Failed to send password reset email: %v", err)
		if h.cfg.App.Env == "development" {
			log.Printf("🔑 Password reset token for %s: %s", user.Email, resetToken)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "If the email exists, a password reset link has been sent",
	})
}

// PasswordResetRequest represents password reset payload
type PasswordResetRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// PasswordReset resets the user password
func (h *AuthHandler) PasswordReset(c *gin.Context) {
	var req PasswordResetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find reset token
	var passwordReset models.PasswordReset
	err := database.DB.Where("token = ? AND used = ?", req.Token, false).
		Preload("User").
		First(&passwordReset).Error
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired reset token"})
		return
	}

	// Check if token is expired
	if time.Now().After(passwordReset.ExpiresAt) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Reset token has expired"})
		return
	}

	// Update password
	if err := passwordReset.User.SetPassword(req.NewPassword); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	if err := database.DB.Save(&passwordReset.User).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
		return
	}

	// Mark token as used
	passwordReset.Used = true
	database.DB.Save(&passwordReset)

	// Log activity
	activity := models.Activity{
		UserID:      &passwordReset.UserID,
		Action:      "user.password_reset",
		EntityType:  "user",
		EntityID:    &passwordReset.UserID,
		Description: "Password was reset",
		IPAddress:   c.ClientIP(),
		UserAgent:   c.GetHeader("User-Agent"),
	}
	database.DB.Create(&activity)

	c.JSON(http.StatusOK, gin.H{
		"message": "Password reset successful",
	})
}

// RefreshTokenRequest represents refresh token request payload
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshToken generates a new access token from refresh token
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate refresh token
	claims, err := utils.ValidateJWT(req.RefreshToken, h.cfg.JWT.Secret)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	}

	// Get user
	var user models.User
	if err := database.DB.First(&user, claims.UserID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	// Generate new access token
	accessToken, err := utils.GenerateJWT(&user, h.cfg.JWT.Secret, h.cfg.JWT.Expiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": accessToken,
	})
}

// sanitizeUser removes sensitive information from user object
func sanitizeUser(user *models.User) gin.H {
	return gin.H{
		"id":                 user.ID,
		"email":              user.Email,
		"role":               user.Role,
		"first_name":         user.FirstName,
		"last_name":          user.LastName,
		"phone":              user.Phone,
		"preferred_language": user.PreferredLanguage,
		"is_active":          user.IsActive,
		"verified_by_admin":  user.VerifiedByAdmin,
		"created_at":         user.CreatedAt,
	}
}
