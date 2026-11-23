package notify

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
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

// Send posts a text message. A 200 status means Telegram accepted the message,
// so an unparsable response body is logged as a note, not treated as a failure.
func Send(base, token, chatID, text string) (string, error) {
	form := url.Values{
		"chat_id":    {chatID},
		"text":       {text},
		"parse_mode": {"Markdown"},
	}
	resp, err := tgClient.PostForm(base+"/bot"+token+"/sendMessage", form)
	if err != nil {
		return "", errors.New(strings.ReplaceAll(err.Error(), token, "***"))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("telegram status %d: %s", resp.StatusCode, body)
	}

	var r sendResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return fmt.Sprintf("accepted (status 200, %d-byte response not parsed)", len(body)), nil
	}
	return fmt.Sprintf("message_id=%d chat_id=%d chat_type=%s title=%q",
		r.Result.MessageID, r.Result.Chat.ID, r.Result.Chat.Type, r.Result.Chat.Title), nil
}

// SendPhoto uploads a PNG with a caption to one chat.
func SendPhoto(base, token, chatID string, png []byte, caption string) error {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	mw.WriteField("chat_id", chatID)
	mw.WriteField("caption", caption)
	fw, err := mw.CreateFormFile("photo", "chart.png")
	if err != nil {
		return err
	}
	fw.Write(png)
	mw.Close()

	req, err := http.NewRequest(http.MethodPost, base+"/bot"+token+"/sendPhoto", &buf)
	if err != nil {
		return errors.New(strings.ReplaceAll(err.Error(), token, "***"))
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := tgClient.Do(req)
	if err != nil {
		return errors.New(strings.ReplaceAll(err.Error(), token, "***"))
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram photo status %d: %s", resp.StatusCode, body)
	}
	return nil
}

// BaseURL returns the Bot API base for a provider. An explicit override wins.
func BaseURL(provider, override string) string {
	if override != "" {
		return strings.TrimRight(override, "/")
	}
	switch strings.ToLower(provider) {
	case "bale":
		return "https://tapi.bale.ai"
	default:
		return "https://api.telegram.org"
	}
}