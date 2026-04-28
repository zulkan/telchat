package httpapi

import (
	"net/http"
	"strings"

	"telchat-go/internal/services"

	"github.com/gin-gonic/gin"
)

type sendMessageRequest struct {
	Text string `json:"text"`
}

func (s *Server) registerBot(r *gin.Engine) {
	group := r.Group("/bot")

	group.GET("/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, s.botSvc.Status())
	})

	group.GET("/messages", func(c *gin.Context) {
		messages, err := s.botSvc.Messages(10)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"messages": messages})
	})

	group.POST("/send-message/:user_id", func(c *gin.Context) {
		var req sendMessageRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}

		chatID := strings.TrimSpace(c.Param("user_id"))
		if chatID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "chat_id is required"})
			return
		}
		if strings.TrimSpace(req.Text) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "text is required"})
			return
		}

		if err := s.botSvc.SendMessage(chatID, req.Text); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "sent", "message": req.Text, "chat_id": chatID})
	})

	group.POST("/webhook", func(c *gin.Context) {
		var update services.TelegramUpdate
		if err := c.ShouldBindJSON(&update); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}
		if err := s.botSvc.HandleWebhookUpdate(update); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
}
