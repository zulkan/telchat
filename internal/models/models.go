package models

import "time"

type User struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Username       string    `gorm:"uniqueIndex;not null" json:"username"`
	PhoneNumber    string    `gorm:"uniqueIndex;not null" json:"phone_number"`
	IsVerified     bool      `gorm:"default:false" json:"is_verified"`
	TelegramUserID string    `gorm:"index" json:"telegram_user_id"`
	CreatedAt      time.Time `json:"created_at"`

	Wallets      []Wallet      `json:"-"`
	Transactions []Transaction `json:"-"`
}

type BotMessage struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	ChatID            string    `gorm:"index;not null" json:"chat_id"`
	TelegramMessageID string    `gorm:"index" json:"telegram_message_id"`
	Message           string    `json:"message"`
	Type              string    `gorm:"index;not null" json:"type"`
	CreatedAt         time.Time `gorm:"index" json:"created_at"`
}

type VerificationToken struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	PhoneNumber string    `gorm:"index;not null" json:"phone_number"`
	Token       string    `gorm:"index;not null" json:"token"`
	Username    string    `gorm:"index;not null" json:"username"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type LoginToken struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	PhoneNumber string    `gorm:"index;not null" json:"phone_number"`
	Token       string    `gorm:"index;not null" json:"token"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type Wallet struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"index;not null" json:"name"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	IsDefault bool      `gorm:"default:false" json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
}

type Transaction struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	UserID            uint      `gorm:"index;not null" json:"user_id"`
	WalletID          uint      `gorm:"index;not null" json:"wallet_id"`
	Description       string    `json:"description"`
	Amount            float64   `gorm:"type:numeric(10,2)" json:"amount"`
	TransactionDate   time.Time `gorm:"index" json:"transaction_date"`
	TelegramMessageID string    `gorm:"index" json:"telegram_message_id"`
	CreatedAt         time.Time `json:"created_at"`

	Wallet     Wallet     `gorm:"foreignKey:WalletID" json:"wallet"`
	Categories []Category `gorm:"many2many:transaction_categories" json:"categories,omitempty"`
}

type Category struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"index;not null" json:"name"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Budget struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index;not null" json:"user_id"`
	CategoryID   *uint     `gorm:"index" json:"category_id"`
	WalletID     *uint     `gorm:"index" json:"wallet_id"`
	MonthlyLimit float64   `gorm:"type:numeric(10,2)" json:"monthly_limit"`
	CreatedAt    time.Time `json:"created_at"`
}

type Rule struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index;not null" json:"user_id"`
	Pattern    string    `gorm:"index;not null" json:"pattern"`
	CategoryID *uint     `gorm:"index" json:"category_id"`
	CreatedAt  time.Time `json:"created_at"`
}
