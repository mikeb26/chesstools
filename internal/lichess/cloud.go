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
	"time"

	"github.com/corentings/chess/v2"
)

type CloudPV struct {
	CP    int    `json:"cp"`
	Mate  int    `json:"mate"`
	Moves string `json:"moves"`
}

type CloudEvalResp struct {
	Error  string    `json:"error"`
	Fen    string    `json:"fen"`
	KNodes int       `json:"knodes"`
	Depth  int       `json:"depth"`
	PVs    []CloudPV `json:"pvs"`
}

// CloudEval returns a nil result when Lichess has no cached evaluation.
func CloudEval(fen, userAgent string) (*CloudEvalResp, error) {
	const BaseUrl = BaseURL + "/api/cloud-eval"
	position := url.QueryEscape(fen)
	queryParams := fmt.Sprintf("?fen=%v&multiPv=1&variant=standard", position)
	requestURL, err := url.Parse(BaseUrl + queryParams)
	if err != nil {
		return nil, fmt.Errorf("eval: failed to parse url:%w", err)
	}

	var resp *http.Response
	retryCount := 0

	for {
		req, err := http.NewRequest("GET", requestURL.String(), nil)
		if err != nil {
			return nil, fmt.Errorf("eval: failed to create request:%w", err)
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", userAgent)

		client := &http.Client{}
		resp, err = client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("eval: GET %v failed: %w",
				requestURL.String(), err)
		}
		if resp.StatusCode == 429 {
			// https://lichess.org/page/api-tips says wait a minute
			fmt.Fprintf(os.Stderr, "eval: 429 recv; sleeping 1min retry:%v...",
				retryCount)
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

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("eval: failed to read http response: %w", err)
	}

	var cloudResp CloudEvalResp
	err = json.Unmarshal(body, &cloudResp)
	if err != nil {
		return nil, fmt.Errorf("eval: failed to unmarshel json response.\n\terr:%w\n\tcode:%v\n\tbody:%v", err, resp.StatusCode, string(body))
	}

	if cloudResp.Error != "" {
		if cloudResp.Error == "Not found" {
			return nil, nil
		} // else
		return nil, fmt.Errorf("eval: cloud fetch error: %v", cloudResp.Error)
	}

	return &cloudResp, nil
}

// MainLine reads the score and SAN best move from the first cloud variation.
func MainLine(cloud *CloudEvalResp, position *chess.Position) (cp, mate int, san string) {
	pv := cloud.PVs[0]
	moveList := strings.Split(pv.Moves, " ")
	uciNotation := chess.UCINotation{}
	bestMove, err := uciNotation.Decode(position, moveList[0])
	if err != nil {
		log.Fatalf("BUG: could not decode uci str %v: %v",
			moveList[0], err)
	}

	algNotation := chess.AlgebraicNotation{}
	return pv.CP, pv.Mate, algNotation.Encode(position, bestMove)
}
