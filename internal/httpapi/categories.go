package httpapi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (s *Server) registerCategories(r *gin.Engine) {
	group := r.Group("/categories")
	group.Use(s.authMiddleware())

	group.GET("/", func(c *gin.Context) {
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		cats, err := s.expSvc.ListCategories(effID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, cats)
	})

	group.POST("/", func(c *gin.Context) {
		var req struct {
			Name string `json:"name"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		cat, err := s.expSvc.CreateCategory(effID, req.Name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, cat)
	})

	group.DELETE("/:category_id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("category_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "invalid category_id"})
			return
		}
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		ok, err := s.expSvc.DeleteCategory(effID, uint(id))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"detail": "Category not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	group.GET("/suggest", func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		out, err := s.expSvc.SuggestCategories(effID, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, out)
	})

	group.POST("/auto-categorize", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"scanned": 0, "suggested": []string{}, "created": []string{}, "created_count": 0})
	})

	group.POST("/create-batch", func(c *gin.Context) {
		var body struct {
			Names []string `json:"names"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "names must be a list"})
			return
		}
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		created := make([]string, 0)
		for _, n := range body.Names {
			name := n
			if name == "" {
				continue
			}
			if _, err := s.expSvc.CreateCategory(effID, name); err == nil {
				created = append(created, name)
			}
		}
		c.JSON(http.StatusOK, gin.H{"created": created, "created_count": len(created)})
	})
}
