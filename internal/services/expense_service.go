package services

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"telchat-go/internal/models"
)

type ExpenseService struct {
	expenseDAO ExpenseDAOInterface
}

func NewExpenseService(expenseDAO ExpenseDAOInterface) *ExpenseService {
	return &ExpenseService{expenseDAO: expenseDAO}
}

func (s *ExpenseService) GetOrCreateUserByTelegramID(telegramUserID string) (*models.User, error) {
	user, err := s.expenseDAO.FindUserByTelegramID(telegramUserID)
	if err != nil {
		return nil, err
	}
	if user != nil {
		return user, nil
	}

	newUser := models.User{
		Username:       fmt.Sprintf("user_%s", telegramUserID),
		PhoneNumber:    fmt.Sprintf("+%s", telegramUserID),
		TelegramUserID: telegramUserID,
		IsVerified:     true,
	}
	if err := s.expenseDAO.CreateUser(&newUser); err != nil {
		return nil, err
	}
	if _, err := s.CreateDefaultWallet(newUser.ID); err != nil {
		return nil, err
	}
	return &newUser, nil
}

func (s *ExpenseService) CreateDefaultWallet(userID uint) (*models.Wallet, error) {
	w := models.Wallet{Name: "Default", UserID: userID, IsDefault: true}
	if err := s.expenseDAO.CreateWallet(&w); err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *ExpenseService) GetDefaultWallet(userID uint) (*models.Wallet, error) {
	return s.expenseDAO.FindDefaultWallet(userID)
}

func (s *ExpenseService) GetWalletByName(userID uint, name string) (*models.Wallet, error) {
	return s.expenseDAO.FindWalletByName(userID, name)
}

func (s *ExpenseService) CreateWallet(userID uint, name string) (*models.Wallet, error) {
	if existing, err := s.GetWalletByName(userID, name); err != nil {
		return nil, err
	} else if existing != nil {
		return existing, nil
	}
	w := models.Wallet{Name: name, UserID: userID}
	if err := s.expenseDAO.CreateWallet(&w); err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *ExpenseService) ListWallets(userID uint) ([]models.Wallet, error) {
	return s.expenseDAO.ListWallets(userID)
}

func (s *ExpenseService) AddTransaction(userID uint, description string, amount float64, txDate time.Time, walletName, telegramMessageID string, categoryID *uint) (*models.Transaction, error) {
	var wallet *models.Wallet
	var err error
	if strings.TrimSpace(walletName) != "" {
		wallet, err = s.GetWalletByName(userID, walletName)
		if err != nil {
			return nil, err
		}
		if wallet == nil {
			wallet, err = s.CreateWallet(userID, walletName)
			if err != nil {
				return nil, err
			}
		}
	} else {
		wallet, err = s.GetDefaultWallet(userID)
		if err != nil {
			return nil, err
		}
		if wallet == nil {
			wallet, err = s.CreateDefaultWallet(userID)
			if err != nil {
				return nil, err
			}
		}
	}

	tx := models.Transaction{
		UserID:            userID,
		WalletID:          wallet.ID,
		Description:       description,
		Amount:            amount,
		TransactionDate:   txDate,
		TelegramMessageID: telegramMessageID,
	}
	if err := s.expenseDAO.CreateTransaction(&tx); err != nil {
		return nil, err
	}
	if categoryID != nil {
		cat, err := s.expenseDAO.FindCategoryByID(userID, *categoryID)
		if err != nil {
			return nil, err
		}
		if cat != nil {
			if err := s.expenseDAO.AttachCategoryToTransaction(&tx, cat); err != nil {
				return nil, err
			}
		}
	}
	loaded, err := s.expenseDAO.FindTransactionWithWalletByID(tx.ID)
	if err != nil {
		return nil, err
	}
	return loaded, nil
}

func (s *ExpenseService) ListTransactions(userID uint, limit int, startDate, endDate *time.Time, walletID *uint, q string, categoryID *uint) ([]models.Transaction, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.expenseDAO.ListTransactions(userID, limit, startDate, endDate, walletID, q, categoryID)
}

func (s *ExpenseService) ListBotMessages(limit int) ([]models.BotMessage, error) {
	return s.expenseDAO.ListBotMessages(limit)
}

func (s *ExpenseService) RecordBotMessage(chatID, telegramMessageID, message, msgType string, createdAt time.Time) error {
	botMessage := models.BotMessage{
		ChatID:            chatID,
		TelegramMessageID: telegramMessageID,
		Message:           message,
		Type:              msgType,
		CreatedAt:         createdAt,
	}
	return s.expenseDAO.CreateBotMessage(&botMessage)
}

func (s *ExpenseService) DeleteBotMessagesByChatAndType(chatID, msgType string) (bool, error) {
	return s.expenseDAO.DeleteBotMessagesByChatAndType(chatID, msgType)
}

func (s *ExpenseService) Summary(userID uint) (map[string]any, error) {
	monthStart := time.Now().UTC().AddDate(0, 0, -time.Now().UTC().Day()+1).Truncate(24 * time.Hour)
	monthlyTotal, err := s.expenseDAO.MonthlyTotal(userID, monthStart)
	if err != nil {
		return nil, err
	}
	txCount, err := s.expenseDAO.CountTransactions(userID)
	if err != nil {
		return nil, err
	}
	walletCount, err := s.expenseDAO.CountWallets(userID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"monthly_total": monthlyTotal, "total_transactions": txCount, "wallet_count": walletCount, "user_id": userID}, nil
}

func (s *ExpenseService) ListCategories(userID uint) ([]models.Category, error) {
	return s.expenseDAO.ListCategories(userID)
}

func (s *ExpenseService) CreateCategory(userID uint, name string) (*models.Category, error) {
	c := models.Category{UserID: userID, Name: strings.TrimSpace(name)}
	if err := s.expenseDAO.CreateCategory(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *ExpenseService) DeleteCategory(userID, categoryID uint) (bool, error) {
	return s.expenseDAO.DeleteCategory(userID, categoryID)
}

func (s *ExpenseService) SuggestCategories(userID uint, limit int) (map[string]any, error) {
	if limit <= 0 {
		limit = 100
	}
	txs, err := s.expenseDAO.ListRecentTransactions(userID, limit)
	if err != nil {
		return nil, err
	}
	keywords := map[string]string{"coffee": "Coffee", "uber": "Transport", "grab": "Transport", "lunch": "Food", "dinner": "Food", "grocer": "Groceries", "market": "Groceries", "netflix": "Subscriptions", "spotify": "Subscriptions", "rent": "Rent", "electric": "Utilities", "water": "Utilities"}
	type source struct {
		ID          string `json:"id"`
		Description string `json:"description"`
	}
	suggestions := map[string][]source{}
	for _, t := range txs {
		desc := strings.ToLower(t.Description)
		for k, cat := range keywords {
			if strings.Contains(desc, k) {
				arr := suggestions[cat]
				if len(arr) < 5 {
					arr = append(arr, source{ID: strconv.FormatUint(uint64(t.ID), 10), Description: t.Description})
					suggestions[cat] = arr
				}
				break
			}
		}
	}
	names := make([]string, 0, len(suggestions))
	for k := range suggestions {
		names = append(names, k)
	}
	sort.Strings(names)
	result := make([]map[string]any, 0, len(names))
	for _, n := range names {
		result = append(result, map[string]any{"name": n, "sources": suggestions[n]})
	}
	return map[string]any{"scanned": len(txs), "suggestions": result}, nil
}

func ParsePhoneNumber(phone string) (string, error) {
	clean := strings.NewReplacer(" ", "", "-", "").Replace(phone)
	re := regexp.MustCompile(`^\+?[1-9]\d{1,14}$`)
	if !re.MatchString(clean) {
		return "", fmt.Errorf("invalid phone number format")
	}
	return clean, nil
}
