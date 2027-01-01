package reports

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type Reporter struct {
	botToken string
	chatID   string
	client   *http.Client
}

func NewReporter(botToken, chatID string) *Reporter {
	return &Reporter{
		botToken: botToken,
		chatID:   chatID,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (r *Reporter) SendReport(reason, details string) error {
	if r.botToken == "" || r.chatID == "" {
		return errors.New("telegram bot token or chat ID not configured")
	}

	apiURL := "https://api.telegram.org/bot" + r.botToken + "/sendMessage"

	msg := map[string]string{
		"chat_id":    r.chatID,
		"text":       "🚨 *VibeKotha Safety Report*\n\n*Reason:* " + reason + "\n*Details:* " + details + "\n*Time:* " + time.Now().UTC().Format(time.RFC3339),
		"parse_mode": "Markdown",
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	resp, err := r.client.Post(apiURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("telegram api error: status " + resp.Status)
	}

	return nil
}
