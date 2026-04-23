package dao

import (
	"time"

	"telchat-go/internal/models"

	"gorm.io/gorm"
)

type BudgetWithSpent struct {
	Budget         models.Budget
	SpentThisMonth float64
}

type BudgetDAO struct {
	db *gorm.DB
}

func NewBudgetDAO(db *gorm.DB) *BudgetDAO {
	return &BudgetDAO{db: db}
}

func (d *BudgetDAO) ListBudgetsWithSpent(userID uint, monthStart time.Time) ([]BudgetWithSpent, error) {
	var budgets []models.Budget
	if err := d.db.Where("user_id = ?", userID).Order("created_at asc").Find(&budgets).Error; err != nil {
		return nil, err
	}

	out := make([]BudgetWithSpent, 0, len(budgets))
	for _, b := range budgets {
		query := d.db.Model(&models.Transaction{}).Where("user_id = ? AND transaction_date >= ?", userID, monthStart)
		if b.WalletID != nil {
			query = query.Where("wallet_id = ?", *b.WalletID)
		}
		if b.CategoryID != nil {
			query = query.Joins("JOIN transaction_categories tc ON tc.transaction_id = transactions.id").Where("tc.category_id = ?", *b.CategoryID)
		}
		var spent float64
		if err := query.Select("COALESCE(SUM(amount),0)").Scan(&spent).Error; err != nil {
			return nil, err
		}
		out = append(out, BudgetWithSpent{Budget: b, SpentThisMonth: spent})
	}

	return out, nil
}

func (d *BudgetDAO) CreateBudget(budget *models.Budget) error {
	return d.db.Create(budget).Error
}
