package httpapi

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type createWalletRequest struct {
	Name string `json:"name"`
}

type createTransactionRequest struct {
	Description     string  `json:"description"`
	Amount          float64 `json:"amount"`
	TransactionDate string  `json:"transaction_date"`
	WalletName      string  `json:"wallet_name"`
	CategoryID      *uint   `json:"category_id"`
}

func (s *Server) effectiveUserID(uID uint, telegramID string) (uint, error) {
	if strings.TrimSpace(telegramID) == "" {
		return uID, nil
	}
	u, err := s.expSvc.GetOrCreateUserByTelegramID(telegramID)
	if err != nil {
		return 0, err
	}
	return u.ID, nil
}

func (s *Server) registerExpenses(r *gin.Engine) {
	group := r.Group("/expenses")
	group.Use(s.authMiddleware())

	group.GET("/wallets", func(c *gin.Context) {
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		wallets, err := s.expSvc.ListWallets(effID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, wallets)
	})

	group.POST("/wallets", func(c *gin.Context) {
		var req createWalletRequest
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
		wallet, err := s.expSvc.CreateWallet(effID, req.Name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, wallet)
	})

	group.GET("/transactions", func(c *gin.Context) {
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
		startDateStr := c.Query("start_date")
		endDateStr := c.Query("end_date")
		walletID, err := parseOptionalInt(c.Query("wallet_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "invalid wallet_id"})
			return
		}
		categoryID, err := parseOptionalInt(c.Query("category_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "invalid category_id"})
			return
		}
		q := c.Query("q")
		var sd, ed *time.Time
		if startDateStr != "" {
			parsed, err := time.Parse(time.RFC3339, strings.ReplaceAll(startDateStr, "Z", "+00:00"))
			if err == nil {
				sd = &parsed
			}
		}
		if endDateStr != "" {
			parsed, err := time.Parse(time.RFC3339, strings.ReplaceAll(endDateStr, "Z", "+00:00"))
			if err == nil {
				ed = &parsed
			}
		}
		txs, err := s.expSvc.ListTransactions(effID, limit, sd, ed, walletID, q, categoryID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, txs)
	})

	group.POST("/transactions", func(c *gin.Context) {
		var req createTransactionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		}
		txDate, err := time.Parse(time.RFC3339, req.TransactionDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"detail": "transaction_date must be RFC3339"})
			return
		}
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		tx, err := s.expSvc.AddTransaction(effID, req.Description, req.Amount, txDate, req.WalletName, "", req.CategoryID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, tx)
	})

	group.GET("/export", func(c *gin.Context) {
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "1000"))
		txs, err := s.expSvc.ListTransactions(effID, limit, nil, nil, nil, c.Query("q"), nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		var b strings.Builder
		w := csv.NewWriter(&b)
		_ = w.Write([]string{"date", "description", "amount", "wallet"})
		for _, t := range txs {
			_ = w.Write([]string{t.TransactionDate.Format(time.RFC3339), t.Description, strconv.FormatFloat(t.Amount, 'f', 2, 64), t.Wallet.Name})
		}
		w.Flush()
		c.Header("Content-Type", "text/csv")
		c.String(http.StatusOK, b.String())
	})

	group.GET("/summary", func(c *gin.Context) {
		u := currentUser(c)
		effID, err := s.effectiveUserID(u.ID, u.TelegramUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		summary, err := s.expSvc.Summary(effID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, summary)
	})
}
