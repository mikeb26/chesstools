package lichess

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/corentings/chess/v2"
	"github.com/mikeb26/chesstools/internal/config"
)

const (
	ExplorerURL       = "https://explorer.lichess.ovh/lichess"
	PlayerExplorerURL = "https://explorer.lichess.ovh/player"
)

var lastFen atomic.Pointer[string]

// Explorer decodes replies into the opening model supplied by its caller.
type Explorer[Response any] struct {
	UserAgent       string
	Opponent        string
	FullRatingRange bool
	AllSpeeds       bool
}

func (e Explorer[Response]) Replies(pos *chess.Position) (*Response, error) {
	fen := pos.XFENString()
	if previous := lastFen.Swap(&fen); previous != nil && *previous == fen {
		log.Printf("**WARN** gettopreplies: lastFen==fen (%v)", fen)
	}
	position := url.QueryEscape(fen)
	var ratingBuckets string
	if e.FullRatingRange || e.Opponent != "" {
		ratingBuckets =
			url.QueryEscape("400,1000,1200,1400,1600,1800,2000,2200,2500")
	} else {
		ratingBuckets = url.QueryEscape("2200,2500")
	}
	var speeds string
	if e.AllSpeeds {
		speeds = url.QueryEscape("ultraBullet,bullet,blitz,rapid,classical,correspondence")
	} else {
		speeds = url.QueryEscape("blitz,rapid,classical")
	}

	var queryParams string
	var requestURL *url.URL
	var err error

	if e.Opponent == "" {
		queryParams =
			fmt.Sprintf("?fen=%v&ratings=%v&speeds=%v", position, ratingBuckets,
				speeds)
		requestURL, err = url.Parse(ExplorerURL + queryParams)
	} else {
		queryParams =
			fmt.Sprintf("?player=%v&fen=%v&ratings=%v&speeds=%v&color=%v", e.Opponent,
				position, ratingBuckets, speeds, strings.ToLower(pos.Turn().Name()))
		requestURL, err = url.Parse(PlayerExplorerURL + queryParams)
	}
	if err != nil {
		return nil, fmt.Errorf("opening: failed to parse url:%w", err)
	}
	token, err := config.LichessToken()
	if err != nil {
		return nil, fmt.Errorf("read Lichess API token: %w", err)
	}

	var openingResp Response
	var resp *http.Response
	retryCount := 0

	for {
		req, err := http.NewRequest("GET", requestURL.String(), nil)
		if err != nil {
			return nil, fmt.Errorf("opening: failed to create request:%w", err)
		}

		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", e.UserAgent)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		client := &http.Client{}
		resp, err = client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("opening: GET %v failed: %w",
				requestURL.String(), err)
		}
		if resp.StatusCode == 401 || resp.StatusCode == 403 {
			io.Copy(ioutil.Discard, resp.Body)
			resp.Body.Close()
			return nil, fmt.Errorf("opening: GET %v failed: %v (run 'ct config' to set a valid Lichess API token)",
				requestURL.String(), resp.Status)
		}
		if resp.StatusCode == 429 {
			// https://lichess.org/page/api-tips says wait a minute
			fmt.Fprintf(os.Stderr, "opening: 429 recv; sleeping 1min fen:%v retry:%v...\n",
				fen, retryCount)
			retryCount++

			io.Copy(ioutil.Discard, resp.Body)
			resp.Body.Close()
			client = nil
			resp = nil
			req = nil

			time.Sleep(1 * time.Minute)
			continue
		}

		defer resp.Body.Close()
		break
	}

	// can't use json.Unmarshal() because results may be newline delimited
	// JSON
	decoder := json.NewDecoder(resp.Body)
	decodedOne := false
	for decoder.More() { // just use the last result
		if decodedOne {
			fmt.Fprintf(os.Stderr, ".")
		}
		err := decoder.Decode(&openingResp)
		if err != nil {
			return nil, fmt.Errorf("opening: failed to unmarshal json response.\n\turl:%v\n\terr:%w\n\tcode:%v\n",
				requestURL.String(), err, resp.StatusCode)
		}
		decodedOne = true
	}

	return &openingResp, nil
}
