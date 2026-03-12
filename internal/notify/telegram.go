package notify

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// Send posts a plain-text message to a Telegram chat or channel via the Bot API.
func Send(botToken, chatID, text string) error {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	resp, err := http.PostForm(apiURL, url.Values{
		"chat_id": {chatID},
		"text":    {text},
	})
	if err != nil {
		return fmt.Errorf("telegram send: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram send status %d: %s", resp.StatusCode, body)
	}
	return nil
}
