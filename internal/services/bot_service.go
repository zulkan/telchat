package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"telchat-go/internal/models"
)

type TelegramUpdate struct {
	UpdateID int64            `json:"update_id"`
	Message  *TelegramMessage `json:"message,omitempty"`
}

type TelegramMessage struct {
	MessageID int64         `json:"message_id"`
	Text      string        `json:"text"`
	Date      int64         `json:"date"`
	Chat      TelegramChat  `json:"chat"`
	From      *TelegramUser `json:"from,omitempty"`
}

type TelegramChat struct {
	ID int64 `json:"id"`
}

type TelegramUser struct {
	ID int64 `json:"id"`
}

type telegramAPIResponse struct {
	OK          bool             `json:"ok"`
	Description string           `json:"description"`
	Result      *TelegramMessage `json:"result,omitempty"`
}

type telegramUpdatesResponse struct {
	OK          bool             `json:"ok"`
	Description string           `json:"description"`
	Result      []TelegramUpdate `json:"result,omitempty"`
}

type BotService struct {
	mu             sync.RWMutex
	httpClient     *http.Client
	pollHTTPClient *http.Client
	botToken       string
	updateMode     string
	expSvc         ExpenseServiceInterface
}

func NewBotService(botToken, updateMode string) *BotService {
	mode := strings.ToLower(strings.TrimSpace(updateMode))
	if mode != "webhook" {
		mode = "polling"
	}

	return &BotService{
		httpClient:     &http.Client{Timeout: 10 * time.Second},
		pollHTTPClient: &http.Client{},
		botToken:       strings.TrimSpace(botToken),
		updateMode:     mode,
	}
}

func (s *BotService) SetExpenseService(expSvc ExpenseServiceInterface) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expSvc = expSvc
}

func (s *BotService) expenseService() ExpenseServiceInterface {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.expSvc
}

func (s *BotService) Run(ctx context.Context) error {
	if s.botToken == "" {
		<-ctx.Done()
		return nil
	}

	pollTimeoutSec := 30
	var offset int64
	backoff := time.Second
	for {
		if err := ctx.Err(); err != nil {
			return nil
		}

		updates, err := s.fetchUpdates(ctx, offset, pollTimeoutSec)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
				log.Printf("bot listener getUpdates ended by context: %v", err)
			} else {
				log.Printf("bot listener getUpdates failed: %v", err)
			}
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(backoff):
			}
			if backoff < 30*time.Second {
				backoff *= 2
				if backoff > 30*time.Second {
					backoff = 30 * time.Second
				}
			}
			continue
		}

		backoff = time.Second
		if len(updates) == 0 {
			continue
		}
		log.Printf("bot listener getUpdates returned %d updates", len(updates))

		for _, update := range updates {
			if update.UpdateID >= offset {
				offset = update.UpdateID + 1
			}
			if err := s.HandleWebhookUpdate(update); err != nil {
				log.Printf("bot listener failed to handle update_id=%d: %v", update.UpdateID, err)
			}
		}
	}
}

func (s *BotService) Status() map[string]string {
	status := "disconnected"
	msg := "BOT_TOKEN is not configured"
	if s.botToken != "" {
		status = "connected"
		msg = fmt.Sprintf("Telegram bot service active (%s mode)", s.updateMode)
	}
	return map[string]string{"status": status, "message": msg, "update_mode": s.updateMode}
}

func (s *BotService) Messages(limit int) ([]models.BotMessage, error) {
	expSvc := s.expenseService()
	if expSvc == nil {
		return nil, fmt.Errorf("transaction service is not ready")
	}
	return expSvc.ListBotMessages(limit)
}

func (s *BotService) SendMessage(chatID, text string) error {
	chatID = strings.TrimSpace(chatID)
	text = strings.TrimSpace(text)
	if chatID == "" {
		return fmt.Errorf("chat_id is required")
	}
	if text == "" {
		return fmt.Errorf("text is required")
	}
	resp, err := s.sendTelegramMessage(chatID, text)
	if err != nil {
		return err
	}
	messageID := ""
	createdAt := time.Now().UTC()
	if resp.Result != nil {
		messageID = strconv.FormatInt(resp.Result.MessageID, 10)
		if resp.Result.Date > 0 {
			createdAt = time.Unix(resp.Result.Date, 0).UTC()
		}
	}
	return s.recordMessage(chatID, messageID, text, "outbound", createdAt)
}

func (s *BotService) SendVerificationMessage(phoneNumber, message string) (map[string]any, error) {
	phone := strings.TrimSpace(phoneNumber)
	if phone == "" {
		return nil, fmt.Errorf("phone number is required")
	}
	resp, err := s.sendTelegramMessage(phone, strings.TrimSpace(message))
	if err != nil {
		return nil, err
	}

	messageID := ""
	createdAt := time.Now().UTC()
	if resp.Result != nil {
		messageID = strconv.FormatInt(resp.Result.MessageID, 10)
		if resp.Result.Date > 0 {
			createdAt = time.Unix(resp.Result.Date, 0).UTC()
		}
	}
	if err := s.recordMessage(phone, messageID, message, "verification", createdAt); err != nil {
		return nil, err
	}

	result := map[string]any{
		"success":      true,
		"message_id":   messageID,
		"chat_id":      phone,
		"phone_number": phone,
	}
	return result, nil
}

func (s *BotService) DeleteVerificationMessages(phoneNumber string) bool {
	phone := strings.TrimSpace(phoneNumber)
	if phone == "" {
		return false
	}

	expSvc := s.expenseService()
	if expSvc == nil {
		return false
	}
	deleted, err := expSvc.DeleteBotMessagesByChatAndType(phone, "verification")
	if err != nil {
		log.Printf("delete verification messages failed: %v", err)
		return false
	}
	return deleted
}

func (s *BotService) HandleWebhookUpdate(update TelegramUpdate) error {
	if update.Message == nil {
		return nil
	}
	msg := update.Message
	chatID := fmt.Sprintf("%d", msg.Chat.ID)
	body := strings.TrimSpace(msg.Text)
	if body == "" {
		body = "[non-text message]"
	}
	ts := time.Now().UTC().Format(time.RFC3339)
	txDate := time.Now().UTC()
	if msg.Date > 0 {
		txDate = time.Unix(msg.Date, 0).UTC()
		ts = txDate.Format(time.RFC3339)
	}

	senderID := int64(0)
	if msg.From != nil {
		senderID = msg.From.ID
	}

	log.Printf(
		"bot inbound update_id=%d chat_id=%d message_id=%d sender_id=%d text=%q timestamp=%s",
		update.UpdateID,
		msg.Chat.ID,
		msg.MessageID,
		senderID,
		body,
		ts,
	)

	if err := s.recordMessage(chatID, strconv.FormatInt(msg.MessageID, 10), body, "inbound", txDate); err != nil {
		log.Printf("record inbound message failed: %v", err)
	}

	if strings.HasPrefix(body, "/") {
		if err := s.handleBotCommand(chatID, senderID, msg.MessageID, body, txDate); err != nil {
			log.Printf("bot command handling failed: %v", err)
		}
	}
	return nil
}

func (s *BotService) handleBotCommand(chatID string, senderID int64, messageID int64, body string, txDate time.Time) error {
	commandLine := strings.TrimSpace(body)
	parts := strings.Fields(commandLine)
	if len(parts) == 0 {
		return nil
	}

	command := strings.ToLower(parts[0])
	switch command {
	case "/start", "/help":
		return s.SendMessage(chatID, "Use /tx <amount> <description>. Example: /tx 12000 lunch")
	case "/tx":
		expSvc := s.expenseService()
		if expSvc == nil {
			return s.SendMessage(chatID, "Transaction service is not ready")
		}
		if senderID == 0 {
			return s.SendMessage(chatID, "Unable to identify sender")
		}
		if len(parts) < 3 {
			return s.SendMessage(chatID, "Invalid format. Use /tx <amount> <description>. Example: /tx 12000 lunch")
		}

		amount, err := strconv.ParseFloat(strings.ReplaceAll(parts[1], ",", ""), 64)
		if err != nil || amount <= 0 {
			return s.SendMessage(chatID, "Amount must be a positive number. Example: /tx 12000 lunch")
		}

		description := strings.TrimSpace(strings.Join(parts[2:], " "))
		if description == "" {
			return s.SendMessage(chatID, "Description is required. Example: /tx 12000 lunch")
		}

		telegramUserID := strconv.FormatInt(senderID, 10)
		user, err := expSvc.GetOrCreateUserByTelegramID(telegramUserID)
		if err != nil {
			return err
		}
		if user == nil {
			return fmt.Errorf("user not found")
		}

		msgRef := strconv.FormatInt(messageID, 10)
		tx, err := expSvc.AddTransaction(user.ID, description, amount, txDate, "", msgRef, nil)
		if err != nil {
			return err
		}

		return s.SendMessage(chatID, fmt.Sprintf("Transaction added: %.2f - %s", tx.Amount, tx.Description))
	default:
		return nil
	}
}

func (s *BotService) recordMessage(chatID, telegramMessageID, message, msgType string, createdAt time.Time) error {
	expSvc := s.expenseService()
	if expSvc == nil {
		return fmt.Errorf("transaction service is not ready")
	}
	return expSvc.RecordBotMessage(chatID, telegramMessageID, message, msgType, createdAt)
}

func (s *BotService) sendTelegramMessage(chatID, text string) (*telegramAPIResponse, error) {
	if s.botToken == "" {
		return nil, fmt.Errorf("bot token is not configured")
	}

	payload := map[string]any{
		"chat_id": chatID,
		"text":    text,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", s.botToken)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var out telegramAPIResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, fmt.Errorf("telegram response parse failed: %w", err)
	}
	if resp.StatusCode >= 400 || !out.OK {
		detail := strings.TrimSpace(out.Description)
		if detail == "" {
			detail = "telegram api request failed"
		}
		return nil, fmt.Errorf("telegram api error: %s", detail)
	}

	return &out, nil
}

func (s *BotService) fetchUpdates(ctx context.Context, offset int64, timeoutSec int) ([]TelegramUpdate, error) {
	if s.botToken == "" {
		return nil, fmt.Errorf("bot token is not configured")
	}

	if timeoutSec <= 0 {
		timeoutSec = 30
	}

	requestTimeout := time.Duration(timeoutSec+5) * time.Second
	log.Printf("calling telegram getUpdates with offset=%d timeout=%ds", offset, timeoutSec)

	pollCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	payload := map[string]any{
		"offset":          offset,
		"timeout":         timeoutSec,
		"allowed_updates": []string{"message"},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates", s.botToken)
	req, err := http.NewRequestWithContext(pollCtx, http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.pollHTTPClient.Do(req)
	if err != nil {
		if pollCtx.Err() != nil {
			return nil, pollCtx.Err()
		}
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var out telegramUpdatesResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, fmt.Errorf("telegram updates parse failed: %w", err)
	}
	if resp.StatusCode >= 400 || !out.OK {
		detail := strings.TrimSpace(out.Description)
		if detail == "" {
			detail = "telegram getUpdates request failed"
		}
		return nil, fmt.Errorf("telegram api error: %s", detail)
	}

	return out.Result, nil
}
