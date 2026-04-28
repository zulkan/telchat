package services

import (
	"context"
	"time"

	"telchat-go/internal/dao"
	"telchat-go/internal/models"
)

type BotServiceInterface interface {
	Run(ctx context.Context) error
	Status() map[string]string
	Messages(limit int) ([]models.BotMessage, error)
	SendMessage(chatID, text string) error
	SendVerificationMessage(phoneNumber, message string) (map[string]any, error)
	DeleteVerificationMessages(phoneNumber string) bool
	HandleWebhookUpdate(update TelegramUpdate) error
	SetExpenseService(expSvc ExpenseServiceInterface)
}

type AuthServiceInterface interface {
	IsUsernameTaken(username string) (bool, error)
	IsPhoneTaken(phone string) (bool, error)
	FindUserByPhone(phone string) (*models.User, error)
	FindUserByUsername(username string) (*models.User, error)
	CreateUser(user *models.User) error
	CreateVerificationToken(phone, username string, mins int) (string, error)
	VerifyPhoneToken(phone, code string) (*models.VerificationToken, bool, error)
	DeleteVerificationToken(token *models.VerificationToken) error
	CreateLoginToken(phone string, mins int) (string, error)
	VerifyLoginToken(phone, code string) (bool, error)
}

type ExpenseServiceInterface interface {
	GetOrCreateUserByTelegramID(telegramUserID string) (*models.User, error)
	CreateWallet(userID uint, name string) (*models.Wallet, error)
	ListWallets(userID uint) ([]models.Wallet, error)
	AddTransaction(userID uint, description string, amount float64, txDate time.Time, walletName, telegramMessageID string, categoryID *uint) (*models.Transaction, error)
	ListTransactions(userID uint, limit int, startDate, endDate *time.Time, walletID *uint, q string, categoryID *uint) ([]models.Transaction, error)
	Summary(userID uint) (map[string]any, error)
	ListCategories(userID uint) ([]models.Category, error)
	CreateCategory(userID uint, name string) (*models.Category, error)
	DeleteCategory(userID, categoryID uint) (bool, error)
	SuggestCategories(userID uint, limit int) (map[string]any, error)
	ListBotMessages(limit int) ([]models.BotMessage, error)
	RecordBotMessage(chatID, telegramMessageID, message, msgType string, createdAt time.Time) error
	DeleteBotMessagesByChatAndType(chatID, msgType string) (bool, error)
}

type BudgetServiceInterface interface {
	ListBudgets(userID uint) ([]BudgetResponse, error)
	CreateBudget(userID uint, categoryID, walletID *uint, monthlyLimit float64) (*models.Budget, error)
}

type AuthDAOInterface interface {
	IsUsernameTaken(username string) (bool, error)
	IsPhoneTaken(phone string) (bool, error)
	FindUserByPhone(phone string) (*models.User, error)
	FindUserByUsername(username string) (*models.User, error)
	CreateUser(user *models.User) error
	DeleteVerificationTokensByPhone(phone string) error
	CreateVerificationToken(token *models.VerificationToken) error
	FindVerificationToken(phone, code string) (*models.VerificationToken, error)
	DeleteVerificationToken(token *models.VerificationToken) error
	DeleteLoginTokensByPhone(phone string) error
	CreateLoginToken(token *models.LoginToken) error
	FindLoginToken(phone, code string) (*models.LoginToken, error)
	DeleteLoginToken(token *models.LoginToken) error
}

type ExpenseDAOInterface interface {
	FindUserByTelegramID(telegramUserID string) (*models.User, error)
	CreateUser(user *models.User) error
	CreateWallet(wallet *models.Wallet) error
	FindDefaultWallet(userID uint) (*models.Wallet, error)
	FindWalletByName(userID uint, name string) (*models.Wallet, error)
	ListWallets(userID uint) ([]models.Wallet, error)
	CreateTransaction(tx *models.Transaction) error
	FindCategoryByID(userID uint, categoryID uint) (*models.Category, error)
	AttachCategoryToTransaction(tx *models.Transaction, cat *models.Category) error
	FindTransactionWithWalletByID(id uint) (*models.Transaction, error)
	ListTransactions(userID uint, limit int, startDate, endDate *time.Time, walletID *uint, q string, categoryID *uint) ([]models.Transaction, error)
	MonthlyTotal(userID uint, monthStart time.Time) (float64, error)
	CountTransactions(userID uint) (int64, error)
	CountWallets(userID uint) (int64, error)
	ListCategories(userID uint) ([]models.Category, error)
	CreateCategory(category *models.Category) error
	DeleteCategory(userID, categoryID uint) (bool, error)
	ListRecentTransactions(userID uint, limit int) ([]models.Transaction, error)
	CreateBotMessage(message *models.BotMessage) error
	ListBotMessages(limit int) ([]models.BotMessage, error)
	DeleteBotMessagesByChatAndType(chatID, msgType string) (bool, error)
}

type BudgetDAOInterface interface {
	ListBudgetsWithSpent(userID uint, monthStart time.Time) ([]dao.BudgetWithSpent, error)
	CreateBudget(budget *models.Budget) error
}

var _ BotServiceInterface = (*BotService)(nil)
var _ AuthServiceInterface = (*AuthService)(nil)
var _ ExpenseServiceInterface = (*ExpenseService)(nil)
var _ BudgetServiceInterface = (*BudgetService)(nil)

var _ AuthDAOInterface = (*dao.AuthDAO)(nil)
var _ ExpenseDAOInterface = (*dao.ExpenseDAO)(nil)
var _ BudgetDAOInterface = (*dao.BudgetDAO)(nil)
