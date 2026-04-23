package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"telchat-go/internal/auth"
	"telchat-go/internal/config"
	"telchat-go/internal/dao"
	"telchat-go/internal/models"
	"telchat-go/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Server struct {
	cfg        *config.Settings
	db         *gorm.DB
	jwtManager *auth.JWTManager
	botSvc     services.BotServiceInterface
	expSvc     services.ExpenseServiceInterface
	authSvc    services.AuthServiceInterface
	budgetSvc  services.BudgetServiceInterface
}

func NewServer(cfg *config.Settings, db *gorm.DB, botSvc services.BotServiceInterface) *Server {
	jwtManager := auth.NewJWTManager(cfg.SecretKey, cfg.Algorithm, cfg.AccessTokenMins)
	authDAO := dao.NewAuthDAO(db)
	expenseDAO := dao.NewExpenseDAO(db)
	budgetDAO := dao.NewBudgetDAO(db)
	return &Server{
		cfg:        cfg,
		db:         db,
		jwtManager: jwtManager,
		botSvc:     botSvc,
		expSvc:     services.NewExpenseService(expenseDAO),
		authSvc:    services.NewAuthService(authDAO, botSvc),
		budgetSvc:  services.NewBudgetService(budgetDAO),
	}
}

func (s *Server) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), gin.Logger(), corsMiddleware())

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Telegram Bot Web Interface is running! (Go backend)"})
	})
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	d := r.Group("/diagnostics")
	d.GET("/openai", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"timestamp": time.Now().Unix(),
			"configuration": gin.H{
				"api_key_set": s.cfg.OpenAIAPIKey != "",
				"base_url":    s.cfg.OpenAIBaseURL,
				"model":       s.cfg.OpenAIModel,
			},
			"connectivity": gin.H{"status": "not_implemented", "working": false},
		})
	})

	s.registerAuth(r)
	s.registerBot(r)
	s.registerExpenses(r)
	s.registerCategories(r)
	s.registerBudgets(r)

	return r
}

func (s *Server) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authz := c.GetHeader("Authorization")
		if authz == "" || !strings.HasPrefix(strings.ToLower(authz), "bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Could not validate credentials"})
			return
		}
		token := strings.TrimSpace(authz[7:])
		username, err := s.jwtManager.VerifyToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Could not validate credentials"})
			return
		}
		user, err := s.authSvc.FindUserByUsername(username)
		if err != nil || user == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "Could not validate credentials"})
			return
		}
		c.Set("current_user", user)
		c.Next()
	}
}

func currentUser(c *gin.Context) *models.User {
	val, _ := c.Get("current_user")
	u, _ := val.(*models.User)
	return u
}

func corsMiddleware() gin.HandlerFunc {
	allowed := map[string]bool{
		"http://localhost:3000": true,
		"http://localhost:5173": true,
		"http://127.0.0.1:3000": true,
		"http://127.0.0.1:5173": true,
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if allowed[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
		}
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Header("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func parseOptionalInt(v string) (*uint, error) {
	if strings.TrimSpace(v) == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return nil, err
	}
	u := uint(n)
	return &u, nil
}
