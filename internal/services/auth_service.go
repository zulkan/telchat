package services

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"telchat-go/internal/models"
)

type AuthService struct {
	authDAO AuthDAOInterface
	bot     BotServiceInterface
}

func NewAuthService(authDAO AuthDAOInterface, botSvc BotServiceInterface) *AuthService {
	return &AuthService{authDAO: authDAO, bot: botSvc}
}

func (s *AuthService) generateCode(length int) (string, error) {
	digits := "0123456789"
	out := make([]byte, length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		out[i] = digits[n.Int64()]
	}
	return string(out), nil
}

func (s *AuthService) IsUsernameTaken(username string) (bool, error) {
	return s.authDAO.IsUsernameTaken(username)
}

func (s *AuthService) IsPhoneTaken(phone string) (bool, error) {
	return s.authDAO.IsPhoneTaken(phone)
}

func (s *AuthService) FindUserByPhone(phone string) (*models.User, error) {
	return s.authDAO.FindUserByPhone(phone)
}

func (s *AuthService) FindUserByUsername(username string) (*models.User, error) {
	return s.authDAO.FindUserByUsername(username)
}

func (s *AuthService) CreateUser(user *models.User) error {
	return s.authDAO.CreateUser(user)
}

func (s *AuthService) CreateVerificationToken(phone, username string, mins int) (string, error) {
	code, err := s.generateCode(6)
	if err != nil {
		return "", err
	}
	if err := s.authDAO.DeleteVerificationTokensByPhone(phone); err != nil {
		return "", err
	}
	obj := models.VerificationToken{PhoneNumber: phone, Username: username, Token: code, ExpiresAt: time.Now().UTC().Add(time.Duration(mins) * time.Minute)}
	if err := s.authDAO.CreateVerificationToken(&obj); err != nil {
		return "", err
	}
	_, sendErr := s.bot.SendVerificationMessage(phone, fmt.Sprintf("Your verification code is: %s\nThis code will expire in %d minutes.", code, mins))
	if sendErr != nil {
		return code, nil
	}
	return code, nil
}

func (s *AuthService) VerifyPhoneToken(phone, code string) (*models.VerificationToken, bool, error) {
	token, err := s.authDAO.FindVerificationToken(phone, code)
	if err != nil {
		return nil, false, err
	}
	if token == nil {
		return nil, false, nil
	}
	if time.Now().UTC().After(token.ExpiresAt) {
		_ = s.authDAO.DeleteVerificationToken(token)
		return nil, false, nil
	}
	return token, true, nil
}

func (s *AuthService) DeleteVerificationToken(token *models.VerificationToken) error {
	return s.authDAO.DeleteVerificationToken(token)
}

func (s *AuthService) CreateLoginToken(phone string, mins int) (string, error) {
	code, err := s.generateCode(6)
	if err != nil {
		return "", err
	}
	if err := s.authDAO.DeleteLoginTokensByPhone(phone); err != nil {
		return "", err
	}
	obj := models.LoginToken{PhoneNumber: phone, Token: code, ExpiresAt: time.Now().UTC().Add(time.Duration(mins) * time.Minute)}
	if err := s.authDAO.CreateLoginToken(&obj); err != nil {
		return "", err
	}
	_, _ = s.bot.SendVerificationMessage(phone, fmt.Sprintf("Your login code is: %s\nThis code will expire in %d minutes.", code, mins))
	return code, nil
}

func (s *AuthService) VerifyLoginToken(phone, code string) (bool, error) {
	token, err := s.authDAO.FindLoginToken(phone, code)
	if err != nil {
		return false, err
	}
	if token == nil {
		return false, nil
	}
	if time.Now().UTC().After(token.ExpiresAt) {
		_ = s.authDAO.DeleteLoginToken(token)
		return false, nil
	}
	if err := s.authDAO.DeleteLoginToken(token); err != nil {
		return false, err
	}
	return true, nil
}
