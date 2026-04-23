package httpapi

import (
	"net/http"
	"strings"
	"time"

	"telchat-go/internal/models"
	"telchat-go/internal/services"

	"github.com/gin-gonic/gin"
)

type registerRequest struct {
	Username    string `json:"username"`
	PhoneNumber string `json:"phone_number"`
}

type loginRequest struct {
	PhoneNumber string `json:"phone_number"`
}

type verifyPhoneRequest struct {
	PhoneNumber      string `json:"phone_number"`
	VerificationCode string `json:"verification_code"`
}

type verifyLoginRequest struct {
	PhoneNumber string `json:"phone_number"`
	LoginCode   string `json:"login_code"`
}

func (s *Server) registerAuth(r *gin.Engine) {
	group := r.Group("/auth")

	group.POST("/register", func(c *gin.Context) {
		var req registerRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}
		phone, err := services.ParsePhoneNumber(req.PhoneNumber)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}
		username := strings.TrimSpace(req.Username)

		taken, err := s.authSvc.IsUsernameTaken(username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		if taken {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "Username already registered"})
			return
		}

		taken, err = s.authSvc.IsPhoneTaken(phone)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		if taken {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "Phone number already registered"})
			return
		}

		code, err := s.authSvc.CreateVerificationToken(phone, username, 10)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message":               "Verification code sent via Telegram. Fallback code: " + code,
			"verification_required": true,
		})
	})

	group.POST("/login", func(c *gin.Context) {
		var req loginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}
		phone, err := services.ParsePhoneNumber(req.PhoneNumber)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}
		user, err := s.authSvc.FindUserByPhone(phone)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		if user == nil {
			c.JSON(http.StatusNotFound, gin.H{"detail": "No account found with this phone number"})
			return
		}
		if !user.IsVerified {
			c.JSON(http.StatusForbidden, gin.H{"detail": "Account not verified. Please verify your phone number first."})
			return
		}
		code, err := s.authSvc.CreateLoginToken(phone, 5)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Login code sent via Telegram. Fallback code: " + code, "login_verification_required": true})
	})

	group.POST("/verify-phone", func(c *gin.Context) {
		var req verifyPhoneRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}
		tok, ok, err := s.authSvc.VerifyPhoneToken(req.PhoneNumber, req.VerificationCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		if !ok || tok == nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid or expired verification code"})
			return
		}
		newUser := models.User{Username: tok.Username, PhoneNumber: tok.PhoneNumber, IsVerified: true}
		if err := s.authSvc.CreateUser(&newUser); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		_ = s.authSvc.DeleteVerificationToken(tok)
		_ = s.botSvc.DeleteVerificationMessages(req.PhoneNumber)

		token, err := s.jwtManager.CreateAccessToken(newUser.Username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"access_token": token, "token_type": "bearer"})
	})

	group.POST("/verify-login", func(c *gin.Context) {
		var req verifyLoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}
		ok, err := s.authSvc.VerifyLoginToken(req.PhoneNumber, req.LoginCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "Invalid or expired login code"})
			return
		}
		user, err := s.authSvc.FindUserByPhone(req.PhoneNumber)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		if user == nil {
			c.JSON(http.StatusNotFound, gin.H{"detail": "User not found"})
			return
		}
		_ = s.botSvc.DeleteVerificationMessages(req.PhoneNumber)
		token, err := s.jwtManager.CreateAccessToken(user.Username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"access_token": token, "token_type": "bearer"})
	})

	authenticated := group.Group("")
	authenticated.Use(s.authMiddleware())
	authenticated.GET("/profile", func(c *gin.Context) {
		u := currentUser(c)
		c.JSON(http.StatusOK, gin.H{
			"id":           u.ID,
			"username":     u.Username,
			"phone_number": u.PhoneNumber,
			"is_verified":  u.IsVerified,
			"created_at":   u.CreatedAt.Format(time.RFC3339),
		})
	})
}
