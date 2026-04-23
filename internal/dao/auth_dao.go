package dao

import (
	"errors"
	"time"

	"telchat-go/internal/models"

	"gorm.io/gorm"
)

type AuthDAO struct {
	db *gorm.DB
}

func NewAuthDAO(db *gorm.DB) *AuthDAO {
	return &AuthDAO{db: db}
}

func (d *AuthDAO) IsUsernameTaken(username string) (bool, error) {
	var user models.User
	err := d.db.Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (d *AuthDAO) IsPhoneTaken(phone string) (bool, error) {
	var user models.User
	err := d.db.Where("phone_number = ?", phone).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (d *AuthDAO) FindUserByPhone(phone string) (*models.User, error) {
	var user models.User
	err := d.db.Where("phone_number = ?", phone).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *AuthDAO) FindUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := d.db.Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *AuthDAO) CreateUser(user *models.User) error {
	return d.db.Create(user).Error
}

func (d *AuthDAO) DeleteVerificationTokensByPhone(phone string) error {
	return d.db.Where("phone_number = ?", phone).Delete(&models.VerificationToken{}).Error
}

func (d *AuthDAO) CreateVerificationToken(token *models.VerificationToken) error {
	return d.db.Create(token).Error
}

func (d *AuthDAO) FindVerificationToken(phone, code string) (*models.VerificationToken, error) {
	var token models.VerificationToken
	err := d.db.Where("phone_number = ? AND token = ?", phone, code).First(&token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (d *AuthDAO) DeleteVerificationToken(token *models.VerificationToken) error {
	return d.db.Delete(token).Error
}

func (d *AuthDAO) DeleteLoginTokensByPhone(phone string) error {
	return d.db.Where("phone_number = ?", phone).Delete(&models.LoginToken{}).Error
}

func (d *AuthDAO) CreateLoginToken(token *models.LoginToken) error {
	return d.db.Create(token).Error
}

func (d *AuthDAO) FindLoginToken(phone, code string) (*models.LoginToken, error) {
	var token models.LoginToken
	err := d.db.Where("phone_number = ? AND token = ?", phone, code).First(&token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (d *AuthDAO) IsTokenExpired(expiresAt time.Time) bool {
	return time.Now().UTC().After(expiresAt)
}

func (d *AuthDAO) DeleteLoginToken(token *models.LoginToken) error {
	return d.db.Delete(token).Error
}
