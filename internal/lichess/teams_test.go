package lichess

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mikeb26/chesstools/internal/config"
)

func TestNormalizeLichessClub(t *testing.T) {
	slug, err := NormalizeClub("https://lichess.org/team/Boylston-Chess-Club")
	if err != nil {
		t.Fatalf("NormalizeClub() unexpected error: %v", err)
	}
	if slug != "boylston-chess-club" {
		t.Fatalf("NormalizeClub() = %q, want %q", slug, "boylston-chess-club")
	}
}

func TestGetLichessTeamMembers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/team/example-club/users" {
			t.Fatalf("request path = %q", request.URL.Path)
		}
		if got := request.Header.Get("Accept"); got != "application/x-ndjson" {
			t.Fatalf("Accept = %q", got)
		}
		_, _ = response.Write([]byte("{\"id\":\"alice\",\"name\":\"Alice\"}\n{\"id\":\"bob\",\"name\":\"Bob\"}\n{\"id\":\"alice\",\"name\":\"Alice\"}\n"))
	}))
	defer server.Close()

	oldBaseURL := lichessTeamAPIBaseURL
	lichessTeamAPIBaseURL = server.URL
	defer func() { lichessTeamAPIBaseURL = oldBaseURL }()

	players, err := TeamMembers(context.Background(), server.Client(), "example-club", "test")
	if err != nil {
		t.Fatalf("TeamMembers() unexpected error: %v", err)
	}
	if got, want := strings.Join(players, ","), "Alice,Bob"; got != want {
		t.Fatalf("TeamMembers() = %q, want %q", got, want)
	}
}

func TestGetLichessTeamMembersDoesNotSendTokenToPublicTeam(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := config.SaveLichessToken("expired-token"); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if got := request.Header.Get("Authorization"); got != "" {
			t.Fatalf("Authorization = %q, want no authorization for public team", got)
		}
		_, _ = response.Write([]byte("{\"id\":\"alice\",\"name\":\"Alice\"}\n"))
	}))
	defer server.Close()

	oldBaseURL := lichessTeamAPIBaseURL
	lichessTeamAPIBaseURL = server.URL
	defer func() { lichessTeamAPIBaseURL = oldBaseURL }()

	players, err := TeamMembers(context.Background(), server.Client(), "example-club", "test")
	if err != nil {
		t.Fatalf("TeamMembers() unexpected error: %v", err)
	}
	if got, want := strings.Join(players, ","), "Alice"; got != want {
		t.Fatalf("TeamMembers() = %q, want %q", got, want)
	}
}

func TestGetLichessTeamMembersUsesTokenForPrivateTeam(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := config.SaveLichessToken("valid-token"); err != nil {
		t.Fatal(err)
	}
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		requestCount++
		if requestCount == 1 {
			if got := request.Header.Get("Authorization"); got != "" {
				t.Fatalf("first Authorization = %q, want anonymous request", got)
			}
			response.WriteHeader(http.StatusForbidden)
			return
		}
		if got, want := request.Header.Get("Authorization"), "Bearer valid-token"; got != want {
			t.Fatalf("second Authorization = %q, want %q", got, want)
		}
		_, _ = response.Write([]byte("{\"id\":\"alice\",\"name\":\"Alice\"}\n"))
	}))
	defer server.Close()

	oldBaseURL := lichessTeamAPIBaseURL
	lichessTeamAPIBaseURL = server.URL
	defer func() { lichessTeamAPIBaseURL = oldBaseURL }()

	players, err := TeamMembers(context.Background(), server.Client(), "private-club", "test")
	if err != nil {
		t.Fatalf("TeamMembers() unexpected error: %v", err)
	}
	if requestCount != 2 {
		t.Fatalf("TeamMembers() made %d requests, want 2", requestCount)
	}
	if got, want := strings.Join(players, ","), "Alice"; got != want {
		t.Fatalf("TeamMembers() = %q, want %q", got, want)
	}
}

func TestGetLichessTeamMembersRetriesOnRateLimit(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		requestCount++
		if requestCount == 1 {
			response.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = response.Write([]byte("{\"id\":\"alice\",\"name\":\"Alice\"}\n"))
	}))
	defer server.Close()

	oldBaseURL := lichessTeamAPIBaseURL
	lichessTeamAPIBaseURL = server.URL
	defer func() { lichessTeamAPIBaseURL = oldBaseURL }()

	oldRetryDelay := lichessTeamRetryDelay
	lichessTeamRetryDelay = 0
	defer func() { lichessTeamRetryDelay = oldRetryDelay }()

	players, err := TeamMembers(context.Background(), server.Client(), "example-club", "test")
	if err != nil {
		t.Fatalf("TeamMembers() unexpected error: %v", err)
	}
	if requestCount != 2 {
		t.Fatalf("TeamMembers() made %d requests, want 2", requestCount)
	}
	if got, want := strings.Join(players, ","), "Alice"; got != want {
		t.Fatalf("TeamMembers() = %q, want %q", got, want)
	}
}
