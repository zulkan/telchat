package services

import (
	"time"

	"telchat-go/internal/models"
)

type BudgetResponse struct {
	ID             uint      `json:"id"`
	UserID         uint      `json:"user_id"`
	CategoryID     *uint     `json:"category_id"`
	WalletID       *uint     `json:"wallet_id"`
	MonthlyLimit   float64   `json:"monthly_limit"`
	CreatedAt      time.Time `json:"created_at"`
	SpentThisMonth float64   `json:"spent_this_month"`
}

type BudgetService struct {
	budgetDAO BudgetDAOInterface
}

func NewBudgetService(budgetDAO BudgetDAOInterface) *BudgetService {
	return &BudgetService{budgetDAO: budgetDAO}
}

func (s *BudgetService) ListBudgets(userID uint) ([]BudgetResponse, error) {
	monthStart := time.Now().UTC().AddDate(0, 0, -time.Now().UTC().Day()+1).Truncate(24 * time.Hour)
	rows, err := s.budgetDAO.ListBudgetsWithSpent(userID, monthStart)
	if err != nil {
		return nil, err
	}
	out := make([]BudgetResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, BudgetResponse{
			ID:             row.Budget.ID,
			UserID:         row.Budget.UserID,
			CategoryID:     row.Budget.CategoryID,
			WalletID:       row.Budget.WalletID,
			MonthlyLimit:   row.Budget.MonthlyLimit,
			CreatedAt:      row.Budget.CreatedAt,
			SpentThisMonth: row.SpentThisMonth,
		})
	}
	return out, nil
}

func (s *BudgetService) CreateBudget(userID uint, categoryID, walletID *uint, monthlyLimit float64) (*models.Budget, error) {
	budget := models.Budget{UserID: userID, CategoryID: categoryID, WalletID: walletID, MonthlyLimit: monthlyLimit}
	if err := s.budgetDAO.CreateBudget(&budget); err != nil {
		return nil, err
	}
	return &budget, nil
}
