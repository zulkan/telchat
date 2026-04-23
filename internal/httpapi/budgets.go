package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) registerBudgets(r *gin.Engine) {
	group := r.Group("/budgets")
	group.Use(s.authMiddleware())

	group.GET("/", func(c *gin.Context) {
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		responses, err := s.budgetSvc.ListBudgets(effID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, responses)
	})

	group.POST("/", func(c *gin.Context) {
		var req struct {
			CategoryID   *uint   `json:"category_id"`
			WalletID     *uint   `json:"wallet_id"`
			MonthlyLimit float64 `json:"monthly_limit"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}
		if req.CategoryID == nil && req.WalletID == nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "Either category_id or wallet_id is required"})
			return
		}
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		obj, err := s.budgetSvc.CreateBudget(effID, req.CategoryID, req.WalletID, req.MonthlyLimit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, obj)
	})
}
