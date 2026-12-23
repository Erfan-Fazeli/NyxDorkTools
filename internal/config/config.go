package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Config holds all runtime settings loaded from defaults and environment/.env.
type Config struct {
	// Serper.dev Credentials (Google)
	SerperAPIKey      string
	SerperEndpointURL string

	// Bright Data Credentials (Bing)
	BrightDataAPIKey      string
	BrightDataZone        string
	BrightDataEndpointURL string

	// Brave Search API Credentials
	BraveAPIKey      string
	BraveEndpointURL string

	// Linkup AI Search API Credentials
	LinkupAPIKey      string
	LinkupEndpointURL string

	// LangSearch AI Web Search API Credentials
	LangSearchAPIKey      string
	LangSearchEndpointURL string

	// File Paths
	URLsFile  string
	PathsFile string
	DorksFile string

	// Concurrency & Network Limits
	SerpWorkers             int
	GoogleWorkers           int
	LinkupWorkers           int
	BraveWorkers            int
	BingWorkers             int
	LangSearchWorkers       int
	GoogleMinIntervalMs     int
	BraveMinIntervalMs      int
	LinkupMinIntervalMs     int
	LangSearchMinIntervalMs int
	HTTPTimeoutSec          int
	MaxRetries              int
}

// Default returns a Config populated with built-in defaults.
func Default() *Config {
	return &Config{
		SerperEndpointURL:       "https://google.serper.dev/search",
		BrightDataZone:          "serp_api1",
		BrightDataEndpointURL:   "https://ub.api.brightdata.com/request",
		BraveEndpointURL:        "https://api.search.brave.com/res/v1/web/search",
		LinkupEndpointURL:       "https://api.linkup.so/v1/search",
		LangSearchEndpointURL:   "https://api.langsearch.com/v1/web-search",
		URLsFile:                "inputs/urls.txt",
		PathsFile:               "inputs/path.txt",
		DorksFile:               "dorks.txt",
		SerpWorkers:             6,
		GoogleWorkers:           10,
		LinkupWorkers:           12,
		BraveWorkers:            1,
		BingWorkers:             6,
		LangSearchWorkers:       6,
		GoogleMinIntervalMs:     250,
		BraveMinIntervalMs:      2200,
		LinkupMinIntervalMs:     350,
		LangSearchMinIntervalMs: 350,
		HTTPTimeoutSec:          60,
		MaxRetries:              5,
	}
}

// Load reads .env (if present) and applies environment variable overrides.
func Load() *Config {
	loadEnv(".env")
	cfg := Default()

	cfg.SerperAPIKey = getEnv("SERPER_API_KEY", cfg.SerperAPIKey)
	cfg.SerperEndpointURL = getEnv("SERPER_ENDPOINT", cfg.SerperEndpointURL)

	cfg.BrightDataAPIKey = getEnv("BRIGHTDATA_API_KEY", cfg.BrightDataAPIKey)
	cfg.BrightDataZone = getEnv("BRIGHTDATA_ZONE", cfg.BrightDataZone)
	cfg.BrightDataEndpointURL = getEnv("BRIGHTDATA_ENDPOINT", cfg.BrightDataEndpointURL)

	cfg.BraveAPIKey = getEnv("BRAVE_API_KEY", cfg.BraveAPIKey)
	cfg.BraveEndpointURL = getEnv("BRAVE_ENDPOINT", cfg.BraveEndpointURL)

	cfg.LinkupAPIKey = getEnv("LINKUP_API_KEY", cfg.LinkupAPIKey)
	cfg.LinkupEndpointURL = getEnv("LINKUP_ENDPOINT", cfg.LinkupEndpointURL)

	cfg.LangSearchAPIKey = getEnv("LANGSEARCH_API_KEY", cfg.LangSearchAPIKey)
	cfg.LangSearchEndpointURL = getEnv("LANGSEARCH_ENDPOINT", cfg.LangSearchEndpointURL)

	cfg.URLsFile = getEnv("URLS_FILE", cfg.URLsFile)
	cfg.PathsFile = getEnv("PATHS_FILE", cfg.PathsFile)
	cfg.DorksFile = getEnv("DORKS_FILE", cfg.DorksFile)

	cfg.SerpWorkers = getEnvInt("SERP_WORKERS", cfg.SerpWorkers)
	cfg.GoogleWorkers = getEnvInt("GOOGLE_WORKERS", cfg.SerpWorkers)
	cfg.LinkupWorkers = getEnvInt("LINKUP_WORKERS", cfg.SerpWorkers)
	cfg.BraveWorkers = getEnvInt("BRAVE_WORKERS", 1)
	cfg.BingWorkers = getEnvInt("BING_WORKERS", cfg.SerpWorkers)
	cfg.LangSearchWorkers = getEnvInt("LANGSEARCH_WORKERS", cfg.SerpWorkers)

	cfg.GoogleMinIntervalMs = getEnvNonNegativeInt("GOOGLE_MIN_INTERVAL_MS", cfg.GoogleMinIntervalMs)
	cfg.BraveMinIntervalMs = getEnvNonNegativeInt("BRAVE_MIN_INTERVAL_MS", cfg.BraveMinIntervalMs)
	cfg.LinkupMinIntervalMs = getEnvNonNegativeInt("LINKUP_MIN_INTERVAL_MS", cfg.LinkupMinIntervalMs)
	cfg.LangSearchMinIntervalMs = getEnvNonNegativeInt("LANGSEARCH_MIN_INTERVAL_MS", cfg.LangSearchMinIntervalMs)

	cfg.HTTPTimeoutSec = getEnvInt("HTTP_TIMEOUT_SEC", cfg.HTTPTimeoutSec)
	cfg.MaxRetries = getEnvInt("MAX_RETRIES", cfg.MaxRetries)

	return cfg
}

func loadEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		if k != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}

func getEnvNonNegativeInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return n
		}
	}
	return fallback
}
