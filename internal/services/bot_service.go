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
	"strings"
	"sync"
	"time"
)

type BotMessage struct {
	From      string `json:"from"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
}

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
	mu                   sync.RWMutex
	messages             []BotMessage
	httpClient           *http.Client
	botToken             string
	updateMode           string
	verificationMessages map[string][]string
}

func NewBotService(botToken, updateMode string) *BotService {
	mode := strings.ToLower(strings.TrimSpace(updateMode))
	if mode != "webhook" {
		mode = "polling"
	}

	return &BotService{
		messages:             make([]BotMessage, 0, 32),
		httpClient:           &http.Client{Timeout: 10 * time.Second},
		botToken:             strings.TrimSpace(botToken),
		updateMode:           mode,
		verificationMessages: make(map[string][]string),
	}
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

func (s *BotService) Messages(limit int) []BotMessage {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.messages) {
		limit = len(s.messages)
	}
	start := len(s.messages) - limit
	if start < 0 {
		start = 0
	}
	out := make([]BotMessage, 0, len(s.messages[start:]))
	out = append(out, s.messages[start:]...)
	return out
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
	s.recordMessage(chatID, text, "outbound")
	if resp.Result != nil {
		s.recordMessage(chatID, fmt.Sprintf("telegram_message_id=%d", resp.Result.MessageID), "delivery")
	}
	return nil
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
	if resp.Result != nil {
		messageID = fmt.Sprintf("%d", resp.Result.MessageID)
	}
	s.recordMessage(phone, message, "verification")
	if messageID != "" {
		s.mu.Lock()
		s.verificationMessages[phone] = append(s.verificationMessages[phone], messageID)
		s.mu.Unlock()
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

	s.mu.Lock()
	ids := append([]string(nil), s.verificationMessages[phone]...)
	delete(s.verificationMessages, phone)
	s.mu.Unlock()

	deleted := false
	for range ids {
		deleted = true
	}

	s.mu.Lock()
	filtered := s.messages[:0]
	for _, m := range s.messages {
		if m.From == phone && m.Type == "verification" {
			deleted = true
			continue
		}
		filtered = append(filtered, m)
	}
	s.messages = filtered
	s.mu.Unlock()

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
	if msg.Date > 0 {
		ts = time.Unix(msg.Date, 0).UTC().Format(time.RFC3339)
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

	s.mu.Lock()
	s.messages = append(s.messages, BotMessage{
		From:      chatID,
		Message:   body,
		Timestamp: ts,
		Type:      "inbound",
	})
	s.mu.Unlock()
	return nil
}

func (s *BotService) recordMessage(from, message, msgType string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages = append(s.messages, BotMessage{
		From:      from,
		Message:   message,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Type:      msgType,
	})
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

	requestTimeout := time.Duration(timeoutSec) * time.Second
	log.Printf("calling telegram getUpdates with offset=%d timeout=%ds", offset, requestTimeout)

	pollCtx, cancel := context.WithCancel(ctx)
	//pollCtx, cancel := context.WithTimeout(ctx, requestTimeout)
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

	resp, err := s.httpClient.Do(req)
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
