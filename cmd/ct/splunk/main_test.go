package splunk

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    SplunkOpts
		wantErr string
	}{
		{
			name: "lichess player list",
			args: []string{"--site", "lichess.org", "--playerlist", "alice,bob"},
			want: SplunkOpts{site: LichessSite, playerList: []string{"alice", "bob"}},
		},
		{
			name:    "site required",
			args:    []string{"--playerlist", "alice"},
			wantErr: "--site must be either",
		},
		{
			name:    "positional arguments are not supported",
			args:    []string{"--site", "chess.com", "--club", "club", "club", "--playerlist", "alice"},
			wantErr: "unexpected positional argument \"club\"",
		},
		{
			name:    "player list inputs are exclusive",
			args:    []string{"--site", "lichess.org", "--playerlist", "alice", "--playerlist-file", "players.txt"},
			wantErr: "mutually exclusive",
		},
		{
			name: "lichess club and player list",
			args: []string{"--site", "lichess.org", "--playerlist", "alice", "--club", "club"},
			want: SplunkOpts{site: LichessSite, playerList: []string{"alice"}, club: "club"},
		},
		{
			name: "lichess club without player list",
			args: []string{"--site", "lichess.org", "--club", "club"},
			want: SplunkOpts{site: LichessSite, playerList: []string{}, club: "club"},
		},
		{
			name:    "fen not supported by chess com",
			args:    []string{"--site", "chess.com", "--playerlist", "alice", "--club", "club", "--fencolorlist", "fen:white"},
			wantErr: "--fencolorlist is only supported",
		},
		{
			name:    "chess com requires club",
			args:    []string{"--site", "chess.com", "--playerlist", "alice"},
			wantErr: "--club is required",
		},
		{
			name:    "chess com requires a player list",
			args:    []string{"--site", "chess.com", "--club", "club"},
			wantErr: "--playerlist or --playerlist-file is required",
		},
		{
			name:    "chess com player validation",
			args:    []string{"--site", "chess.com", "--club", "club", "--playerlist", "invalid player"},
			wantErr: "unsupported character",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opts SplunkOpts
			err := parseArgs(tt.args, &opts)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("parseArgs() error = %v, want error containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs() unexpected error: %v", err)
			}
			if opts.site != tt.want.site || opts.club != tt.want.club || strings.Join(opts.playerList, ",") != strings.Join(tt.want.playerList, ",") {
				t.Fatalf("parseArgs() opts = %#v, want %#v", opts, tt.want)
			}
		})
	}
}

func TestNormalizeLichessClub(t *testing.T) {
	slug, err := normalizeLichessClub("https://lichess.org/team/Boylston-Chess-Club")
	if err != nil {
		t.Fatalf("normalizeLichessClub() unexpected error: %v", err)
	}
	if slug != "boylston-chess-club" {
		t.Fatalf("normalizeLichessClub() = %q, want %q", slug, "boylston-chess-club")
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

	players, err := getLichessTeamMembers(context.Background(), server.Client(), "example-club")
	if err != nil {
		t.Fatalf("getLichessTeamMembers() unexpected error: %v", err)
	}
	if got, want := strings.Join(players, ","), "Alice,Bob"; got != want {
		t.Fatalf("getLichessTeamMembers() = %q, want %q", got, want)
	}
}

func TestGetLichessTeamMembersDoesNotSendTokenToPublicTeam(t *testing.T) {
	t.Setenv("LICHESS_TOKEN", "expired-token")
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

	players, err := getLichessTeamMembers(context.Background(), server.Client(), "example-club")
	if err != nil {
		t.Fatalf("getLichessTeamMembers() unexpected error: %v", err)
	}
	if got, want := strings.Join(players, ","), "Alice"; got != want {
		t.Fatalf("getLichessTeamMembers() = %q, want %q", got, want)
	}
}

func TestGetLichessTeamMembersUsesTokenForPrivateTeam(t *testing.T) {
	t.Setenv("LICHESS_TOKEN", "valid-token")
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

	players, err := getLichessTeamMembers(context.Background(), server.Client(), "private-club")
	if err != nil {
		t.Fatalf("getLichessTeamMembers() unexpected error: %v", err)
	}
	if requestCount != 2 {
		t.Fatalf("getLichessTeamMembers() made %d requests, want 2", requestCount)
	}
	if got, want := strings.Join(players, ","), "Alice"; got != want {
		t.Fatalf("getLichessTeamMembers() = %q, want %q", got, want)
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

	players, err := getLichessTeamMembers(context.Background(), server.Client(), "example-club")
	if err != nil {
		t.Fatalf("getLichessTeamMembers() unexpected error: %v", err)
	}
	if requestCount != 2 {
		t.Fatalf("getLichessTeamMembers() made %d requests, want 2", requestCount)
	}
	if got, want := strings.Join(players, ","), "Alice"; got != want {
		t.Fatalf("getLichessTeamMembers() = %q, want %q", got, want)
	}
}

func TestIntersectPlayers(t *testing.T) {
	players := intersectPlayers([]string{"mekadh", "Roland9"}, []string{"Mekadh", "Other"})
	if got, want := strings.Join(players, ","), "Mekadh"; got != want {
		t.Fatalf("intersectPlayers() = %q, want %q", got, want)
	}
}

func TestNormalizeChessComClubSlug(t *testing.T) {
	slug, err := normalizeChessComClub("example-club")
	if err != nil {
		t.Fatalf("normalizeChessComClub() unexpected error: %v", err)
	}
	if slug != "example-club" {
		t.Fatalf("normalizeChessComClub() = %q, want %q", slug, "example-club")
	}
}

func TestCtSplunk(t *testing.T) {
	if _, ok := os.LookupEnv("LICHESS_TOKEN"); !ok {
		t.Skip("skipping ctsplunk integration test: LICHESS_TOKEN is not set")
	}

	opts := SplunkOpts{
		site:         LichessSite,
		fenColorList: "r2b1rk1/1b1Q1pp1/p3p1np/n7/B3P3/5N2/PP3PPP/2R2RK1 w - - 1 17:white,rnbqkbnr/pppppppp/8/8/3P4/8/PPP1PPPP/RNBQKBNR b KQkq - 0 1:black,r2q1rk1/ppp3pp/2nbb1n1/3pppP1/5P2/1P2P2P/PBPPN1B1/RN1QK2R w KQ - 1 10:black",
	}

	playerList, err := mainWork(&opts)
	if err != nil {
		t.Fatalf("ctsplunk main test failed with err: %v", err)
	}
	if len(playerList) != 1 {
		t.Fatalf("ctsplunk main test failed; unexpected playerList len %v", len(playerList))
	}
	if playerList[0] != "MassterofMayhem" {
		t.Fatalf("ctsplunk main test failed; unexpected player %v", playerList[0])
	}
}
