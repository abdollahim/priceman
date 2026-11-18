package notify

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var tgClient = &http.Client{Timeout: 15 * time.Second}

type sendResponse struct {
	OK     bool `json:"ok"`
	Result struct {
		MessageID int64 `json:"message_id"`
		Chat      struct {
			ID    int64  `json:"id"`
			Title string `json:"title"`
			Type  string `json:"type"`
		} `json:"chat"`
	} `json:"result"`
}

// Send returns a short summary of where Telegram delivered the message.
func Send(token, chatID, text string) (string, error) {
	form := url.Values{
		"chat_id":    {chatID},
		"text":       {text},
		"parse_mode": {"Markdown"},
	}
	resp, err := tgClient.PostForm("https://tapi.bale.ai/bot"+token+"/sendMessage", form)
	if err != nil {
		return "", errors.New(strings.ReplaceAll(err.Error(), token, "***"))
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("telegram status %d: %s", resp.StatusCode, body)
	}

	var r sendResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	return fmt.Sprintf("message_id=%d chat_id=%d chat_type=%s title=%q",
		r.Result.MessageID, r.Result.Chat.ID, r.Result.Chat.Type, r.Result.Chat.Title), nil
}