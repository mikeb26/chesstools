package splunk

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/mikeb26/chesstools"
	"golang.org/x/sync/errgroup"
)

const (
	chessComAPIBaseURL     = "https://api.chess.com/pub"
	chessComRequestTimeout = 15 * time.Second
	chessComMaxRetries     = 3
)

type playerClubsResponse struct {
	Clubs []club `json:"clubs"`
}

type club struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type chessComResult struct {
	Username string
	Member   bool
	Err      error
}

func chessComMainWork(opts *SplunkOpts) ([]string, error) {
	target, err := normalizeChessComClub(opts.club)
	if err != nil {
		return nil, fmt.Errorf("invalid --club value: %w", err)
	}

	client := &http.Client{Timeout: chessComRequestTimeout}
	matches, failures := findChessComMembers(context.Background(), client, opts.playerList, target, splunkWorkers)
	fmt.Printf("The following players belong to Chess.com club %q:\n", target)
	for _, username := range matches {
		fmt.Printf("  %s\n", username)
	}
	if len(failures) > 0 {
		sort.Slice(failures, func(i, j int) bool {
			return strings.ToLower(failures[i].Username) < strings.ToLower(failures[j].Username)
		})
		for _, failure := range failures {
			fmt.Fprintf(os.Stderr, "warning: %s: %v\n", failure.Username, failure.Err)
		}
		return matches, fmt.Errorf("could not check %d player(s)", len(failures))
	}

	return matches, nil
}

func splitPlayerList(value string) ([]string, error) {
	var players []string
	seen := make(map[string]struct{})
	for _, value := range strings.Split(value, ",") {
		player := strings.TrimSpace(value)
		if player == "" {
			return nil, errors.New("player list contains an empty player")
		}
		key := strings.ToLower(player)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		players = append(players, player)
	}
	return players, nil
}

func readPlayerList(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	seen := make(map[string]struct{})
	var players []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024), 1024*1024)
	for scanner.Scan() {
		player := strings.TrimSpace(scanner.Text())
		if player == "" || strings.HasPrefix(player, "#") {
			continue
		}
		key := strings.ToLower(player)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		players = append(players, player)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return players, nil
}

func validateChessComUsername(username string) error {
	if len(username) > 50 {
		return fmt.Errorf("username %q is longer than 50 characters", username)
	}
	for _, char := range username {
		if !(char >= 'a' && char <= 'z') && !(char >= 'A' && char <= 'Z') && !(char >= '0' && char <= '9') && char != '-' && char != '_' {
			return fmt.Errorf("username %q contains an unsupported character", username)
		}
	}
	return nil
}

func normalizeChessComClub(input string) (string, error) {
	value := strings.TrimSpace(input)
	if value == "" {
		return "", errors.New("club cannot be empty")
	}

	if parsed, err := url.Parse(value); err == nil && parsed.Host != "" {
		host := strings.ToLower(parsed.Hostname())
		if host != "chess.com" && host != "www.chess.com" {
			return "", errors.New("URL must use chess.com")
		}
		parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
		if len(parts) == 2 && parts[0] == "club" {
			value = parts[1]
		} else {
			return "", errors.New("URL must have the form https://www.chess.com/club/<club-slug>")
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

func findChessComMembers(ctx context.Context, client *http.Client, usernames []string, target string, workers int) ([]string, []chessComResult) {
	results := make([]chessComResult, len(usernames))
	var group errgroup.Group
	group.SetLimit(workers)
	for idx, username := range usernames {
		group.Go(func() error {
			member, err := isChessComClubMember(ctx, client, username, target)
			results[idx] = chessComResult{Username: username, Member: member, Err: err}
			return nil
		})
	}
	_ = group.Wait()

	var matches []string
	var failures []chessComResult
	for _, result := range results {
		if result.Err != nil {
			failures = append(failures, result)
		} else if result.Member {
			matches = append(matches, result.Username)
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		return strings.ToLower(matches[i]) < strings.ToLower(matches[j])
	})
	return matches, failures
}

func isChessComClubMember(ctx context.Context, client *http.Client, username, target string) (bool, error) {
	endpoint := chessComAPIBaseURL + "/player/" + url.PathEscape(username) + "/clubs"
	var payload playerClubsResponse
	if err := getChessComJSON(ctx, client, endpoint, &payload); err != nil {
		return false, err
	}
	for _, club := range payload.Clubs {
		if slug, err := normalizeChessComClub(club.URL); err == nil && slug == target {
			return true, nil
		}
	}
	return false, nil
}

func getChessComJSON(ctx context.Context, client *http.Client, endpoint string, destination any) error {
	var lastErr error
	for attempt := 0; attempt < chessComMaxRetries; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}
		request.Header.Set("User-Agent", chesstools.UserAgent)
		request.Header.Set("Accept", "application/json")

		response, err := client.Do(request)
		if err != nil {
			lastErr = err
		} else {
			err = decodeChessComResponse(response, destination)
			response.Body.Close()
			if err == nil {
				return nil
			}
			lastErr = err
			if response.StatusCode < 500 && response.StatusCode != http.StatusTooManyRequests {
				return err
			}
		}
		if attempt < chessComMaxRetries-1 {
			time.Sleep(time.Duration(attempt+1) * time.Second)
		}
	}
	return lastErr
}

func decodeChessComResponse(response *http.Response, destination any) error {
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		if response.StatusCode == http.StatusNotFound {
			return fmt.Errorf("Chess.com user was not found")
		}
		return fmt.Errorf("Chess.com API returned %s: %s", response.Status, strings.TrimSpace(string(body)))
	}
	if err := json.NewDecoder(response.Body).Decode(destination); err != nil {
		return fmt.Errorf("decode Chess.com API response: %w", err)
	}
	return nil
}
