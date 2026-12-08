// Package chesscom provides access to the Chess.com public data API.
package chesscom

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const BaseURL = "https://api.chess.com/pub"

func ValidateUsername(username string) error {
	if len(username) > 50 {
		return fmt.Errorf("username %q is longer than 50 characters", username)
	}
	for _, c := range username {
		if !(c >= 'a' && c <= 'z') && !(c >= 'A' && c <= 'Z') && !(c >= '0' && c <= '9') && c != '-' && c != '_' {
			return fmt.Errorf("username %q contains an unsupported character", username)
		}
	}
	return nil
}

func GetJSON(ctx context.Context, client *http.Client, endpoint, userAgent string, dst any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/json")

	const attempts = 3
	for attempt := 1; ; attempt++ {
		response, err := client.Do(request)
		if err == nil {
			err = decodeResponse(response, dst)
			response.Body.Close()
			if err == nil || (response.StatusCode < 500 && response.StatusCode != http.StatusTooManyRequests) {
				return err
			}
		}
		if attempt == attempts {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt) * time.Second):
		}
	}
}

func decodeResponse(response *http.Response, dst any) error {
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		if response.StatusCode == http.StatusNotFound {
			return fmt.Errorf("Chess.com user was not found")
		}
		return fmt.Errorf("Chess.com API returned %s: %s", response.Status, strings.TrimSpace(string(body)))
	}
	if err := json.NewDecoder(response.Body).Decode(dst); err != nil {
		return fmt.Errorf("decode Chess.com API response: %w", err)
	}
	return nil
}
