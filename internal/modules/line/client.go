package line

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	verifyIDTokenURL = "https://api.line.me/oauth2/v2.1/verify"
	multicastURL     = "https://api.line.me/v2/bot/message/multicast"
	maxMulticastSize = 500
)

var ErrInvalidIDToken = errors.New("invalid LINE ID token")

type Identity struct {
	Subject   string `json:"sub"`
	Audience  string `json:"aud"`
	Issuer    string `json:"iss"`
	ExpiresAt int64  `json:"exp"`
	Name      string `json:"name"`
	Picture   string `json:"picture"`
	Email     string `json:"email"`
}

type Client struct {
	channelID   string
	accessToken string
	httpClient  *http.Client
}

func NewClient(channelID, accessToken string) *Client {
	return &Client{
		channelID:   channelID,
		accessToken: accessToken,
		httpClient:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) VerifyIDToken(ctx context.Context, idToken string) (Identity, error) {
	form := url.Values{"id_token": {idToken}, "client_id": {c.channelID}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, verifyIDTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return Identity{}, fmt.Errorf("create LINE token verification request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Identity{}, fmt.Errorf("verify LINE ID token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized {
		_, _ = io.Copy(io.Discard, resp.Body)
		return Identity{}, ErrInvalidIDToken
	}
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return Identity{}, fmt.Errorf("LINE token verification returned status %d", resp.StatusCode)
	}

	var identity Identity
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&identity); err != nil {
		return Identity{}, fmt.Errorf("decode LINE token verification response: %w", err)
	}
	if identity.Subject == "" || identity.Audience != c.channelID || identity.Issuer != "https://access.line.me" || identity.ExpiresAt <= time.Now().Unix() {
		return Identity{}, ErrInvalidIDToken
	}
	return identity, nil
}

func (c *Client) SendText(ctx context.Context, recipients []string, text, idempotencyKey string) error {
	for start := 0; start < len(recipients); start += maxMulticastSize {
		end := start + maxMulticastSize
		if end > len(recipients) {
			end = len(recipients)
		}
		payload := struct {
			To       []string      `json:"to"`
			Messages []textMessage `json:"messages"`
		}{
			To:       recipients[start:end],
			Messages: []textMessage{{Type: "text", Text: text}},
		}
		body, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode LINE multicast: %w", err)
		}
		if err := c.sendMulticastChunk(ctx, body, multicastRetryKey(idempotencyKey, start/maxMulticastSize)); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) sendMulticastChunk(ctx context.Context, body []byte, retryKey string) error {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			timer := time.NewTimer(200 * time.Millisecond)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, multicastURL, bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("create LINE multicast request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Line-Retry-Key", retryKey)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("send LINE multicast: %w", err)
			continue
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		closeErr := resp.Body.Close()
		if closeErr != nil {
			lastErr = fmt.Errorf("close LINE multicast response: %w", closeErr)
			continue
		}
		if (resp.StatusCode >= 200 && resp.StatusCode < 300) || resp.StatusCode == http.StatusConflict {
			return nil
		}
		lastErr = fmt.Errorf("LINE multicast returned status %d", resp.StatusCode)
		if resp.StatusCode < 500 {
			return lastErr
		}
	}
	return lastErr
}

func multicastRetryKey(idempotencyKey string, chunk int) string {
	value := fmt.Sprintf("%s:%d", idempotencyKey, chunk)
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(value)).String()
}

type textMessage struct {
	Type string `json:"type"`
	Text string `json:"text"`
}
