package lichess

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/mikeb26/chesstools/internal/config"
)

const TeamRequestTimeout = 15 * time.Second

var lichessTeamAPIBaseURL = BaseURL

var lichessTeamRetryDelay = time.Minute

type lichessTeamMember struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func NormalizeClub(input string) (string, error) {
	value := strings.TrimSpace(input)
	if value == "" {
		return "", errors.New("club cannot be empty")
	}

	if parsed, err := url.Parse(value); err == nil && parsed.Host != "" {
		host := strings.ToLower(parsed.Hostname())
		if host != "lichess.org" && host != "www.lichess.org" {
			return "", errors.New("URL must use lichess.org")
		}
		parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
		if len(parts) == 2 && parts[0] == "team" {
			value = parts[1]
		} else {
			return "", errors.New("URL must have the form https://lichess.org/team/<club-slug>")
		}
	}

	value = strings.ToLower(strings.Trim(value, "/"))
	if value == "" {
		return "", errors.New("club slug cannot be empty")
	}
	for _, char := range value {
		if !(char >= 'a' && char <= 'z') && !(char >= '0' && char <= '9') && char != '-' {
			return "", errors.New("club slug may contain only lowercase letters, numbers, and hyphens")
		}
	}
	return value, nil
}

func TeamMembers(ctx context.Context, client *http.Client, club, userAgent string) ([]string, error) {
	// Public teams must be fetched anonymously. Lichess responds with 401 to a
	// public endpoint when an expired or invalid bearer token is included.
	players, private, err := getLichessTeamMembersRequest(ctx, client, club, "", userAgent)
	if !private {
		return players, err
	}

	token, err := config.LichessToken()
	if err != nil {
		return nil, fmt.Errorf("read Lichess API token: %w", err)
	}
	if token == "" {
		return nil, errors.New("Lichess team members are unavailable: run 'ct config' with a token that has the team:read scope")
	}

	players, _, err = getLichessTeamMembersRequest(ctx, client, club, token, userAgent)
	return players, err
}

// getLichessTeamMembersRequest returns private=true only when Lichess
// rejects the request because access to the team's member list is restricted.
func getLichessTeamMembersRequest(ctx context.Context, client *http.Client, club, token, userAgent string) ([]string, bool, error) {
	endpoint := strings.TrimRight(lichessTeamAPIBaseURL, "/") + "/api/team/" + url.PathEscape(club) + "/users"
	retryCount := 0
	var response *http.Response
	for {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, false, fmt.Errorf("create Lichess team-members request: %w", err)
		}
		request.Header.Set("Accept", "application/x-ndjson")
		request.Header.Set("User-Agent", userAgent)
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}

		response, err = client.Do(request)
		if err != nil {
			return nil, false, fmt.Errorf("get Lichess team members: %w", err)
		}
		if response.StatusCode != http.StatusTooManyRequests {
			break
		}

		// https://lichess.org/page/api-tips says to wait a minute after a 429.
		fmt.Fprintf(os.Stderr, "splunk: 429 recv; sleeping 1min retry:%v...", retryCount)
		retryCount++
		_, _ = io.Copy(io.Discard, response.Body)
		response.Body.Close()
		select {
		case <-ctx.Done():
			return nil, false, fmt.Errorf("wait to retry Lichess team members: %w", ctx.Err())
		case <-time.After(lichessTeamRetryDelay):
		}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
			if token == "" {
				return nil, true, nil
			}
			return nil, false, fmt.Errorf("Lichess team members are unavailable: %s (run 'ct config' with a valid token that has the team:read scope)", response.Status)
		}
		return nil, false, fmt.Errorf("Lichess team-members API returned %s: %s", response.Status, strings.TrimSpace(string(body)))
	}

	seen := make(map[string]struct{})
	var players []string
	decoder := json.NewDecoder(response.Body)
	for {
		var member lichessTeamMember
		err := decoder.Decode(&member)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, false, fmt.Errorf("decode Lichess team-members response: %w", err)
		}
		if member.Name == "" {
			continue
		}
		key := strings.ToLower(member.Name)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		players = append(players, member.Name)
	}

	return players, false, nil
}
