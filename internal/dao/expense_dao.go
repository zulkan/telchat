package dao

import (
	"errors"
	"time"

	"telchat-go/internal/models"

	"gorm.io/gorm"
)

type ExpenseDAO struct {
	db *gorm.DB
}

func NewExpenseDAO(db *gorm.DB) *ExpenseDAO {
	return &ExpenseDAO{db: db}
}

func (d *ExpenseDAO) FindUserByTelegramID(telegramUserID string) (*models.User, error) {
	var user models.User
	err := d.db.Where("telegram_user_id = ?", telegramUserID).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *ExpenseDAO) CreateUser(user *models.User) error {
	return d.db.Create(user).Error
}

func (d *ExpenseDAO) CreateWallet(wallet *models.Wallet) error {
	return d.db.Create(wallet).Error
}

func (d *ExpenseDAO) FindDefaultWallet(userID uint) (*models.Wallet, error) {
	var wallet models.Wallet
	err := d.db.Where("user_id = ? AND is_default = ?", userID, true).First(&wallet).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (d *ExpenseDAO) FindWalletByName(userID uint, name string) (*models.Wallet, error) {
	var wallet models.Wallet
	err := d.db.Where("user_id = ? AND LOWER(name) LIKE LOWER(?)", userID, "%"+name+"%").First(&wallet).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (d *ExpenseDAO) ListWallets(userID uint) ([]models.Wallet, error) {
	var wallets []models.Wallet
	if err := d.db.Where("user_id = ?", userID).Order("created_at asc").Find(&wallets).Error; err != nil {
		return nil, err
	}
	return wallets, nil
}

func (d *ExpenseDAO) CreateTransaction(tx *models.Transaction) error {
	return d.db.Create(tx).Error
}

func (d *ExpenseDAO) CreateBotMessage(message *models.BotMessage) error {
	return d.db.Create(message).Error
}

func (d *ExpenseDAO) ListBotMessages(limit int) ([]models.BotMessage, error) {
	if limit <= 0 {
		limit = 10
	}
	var messages []models.BotMessage
	if err := d.db.Order("created_at desc").Limit(limit).Find(&messages).Error; err != nil {
		return nil, err
	}
	return messages, nil
}

func (d *ExpenseDAO) DeleteBotMessagesByChatAndType(chatID, msgType string) (bool, error) {
	res := d.db.Where("chat_id = ? AND type = ?", chatID, msgType).Delete(&models.BotMessage{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (d *ExpenseDAO) FindCategoryByID(userID uint, categoryID uint) (*models.Category, error) {
	var cat models.Category
	err := d.db.Where("id = ? AND user_id = ?", categoryID, userID).First(&cat).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &cat, nil
}

func (d *ExpenseDAO) AttachCategoryToTransaction(tx *models.Transaction, cat *models.Category) error {
	return d.db.Model(tx).Association("Categories").Append(cat)
}

func (d *ExpenseDAO) FindTransactionWithWalletByID(id uint) (*models.Transaction, error) {
	var tx models.Transaction
	if err := d.db.Preload("Wallet").First(&tx, id).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

func (d *ExpenseDAO) ListTransactions(userID uint, limit int, startDate, endDate *time.Time, walletID *uint, q string, categoryID *uint) ([]models.Transaction, error) {
	qry := d.db.Preload("Wallet").Where("user_id = ?", userID)
	if startDate != nil {
		qry = qry.Where("transaction_date >= ?", *startDate)
	}
	if endDate != nil {
		qry = qry.Where("transaction_date <= ?", *endDate)
	}
	if walletID != nil {
		qry = qry.Where("wallet_id = ?", *walletID)
	}
	if q != "" {
		qry = qry.Where("LOWER(description) LIKE LOWER(?)", "%"+q+"%")
	}
	if categoryID != nil {
		qry = qry.Joins("JOIN transaction_categories tc ON tc.transaction_id = transactions.id").Where("tc.category_id = ?", *categoryID)
	}

	var txs []models.Transaction
	if err := qry.Order("transaction_date desc").Limit(limit).Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}

func (d *ExpenseDAO) MonthlyTotal(userID uint, monthStart time.Time) (float64, error) {
	var total float64
	err := d.db.Model(&models.Transaction{}).Where("user_id = ? AND transaction_date >= ?", userID, monthStart).Select("COALESCE(SUM(amount),0)").Scan(&total).Error
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (d *ExpenseDAO) CountTransactions(userID uint) (int64, error) {
	var count int64
	if err := d.db.Model(&models.Transaction{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (d *ExpenseDAO) CountWallets(userID uint) (int64, error) {
	var count int64
	if err := d.db.Model(&models.Wallet{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (d *ExpenseDAO) ListCategories(userID uint) ([]models.Category, error) {
	var out []models.Category
	if err := d.db.Where("user_id = ?", userID).Order("created_at asc").Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (d *ExpenseDAO) CreateCategory(category *models.Category) error {
	return d.db.Create(category).Error
}

func (d *ExpenseDAO) DeleteCategory(userID, categoryID uint) (bool, error) {
	res := d.db.Where("id = ? AND user_id = ?", categoryID, userID).Delete(&models.Category{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (d *ExpenseDAO) ListRecentTransactions(userID uint, limit int) ([]models.Transaction, error) {
	var txs []models.Transaction
	if err := d.db.Where("user_id = ?", userID).Order("transaction_date desc").Limit(limit).Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}
