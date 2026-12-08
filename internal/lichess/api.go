package lichess

import (
	"os"
	"strings"
)

const Site = "lichess.org"
const BaseURL = "https://" + Site

const TokenEnv = "LICHESS_TOKEN"

func bearerToken() string {
	return strings.TrimSpace(os.Getenv(TokenEnv))
}
