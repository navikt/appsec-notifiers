package config

import (
	"context"
	"fmt"
	"os"

	"github.com/sethvargo/go-envconfig"
)

type Config struct {
	NaisApiToken        string
	NaisApiEndpoint     string `env:"NAIS_API_ENDPOINT,default=https://console.nav.cloud.nais.io/graphql"`
	TeamCatalogEndpoint string `env:"TEAM_CATALOG_ENDPOINT,default="`
	SlackApiToken       string `env:"SLACK_TOKEN,required"`
	BypassTeams         string `env:"BYPASS_TEAMS,default="`
	LogFormat           string `env:"LOG_FORMAT,default=json"`
	LogLevel            string `env:"LOG_LEVEL,default=info"`
	AppsecTeamChannel   string `env:"APPSEC_INTERN_CHANNEL,default="`
}

type GitHubAppConfig struct {
	AppID          int64  `env:"GITHUB_APP_ID,required"`
	InstallationID int64  `env:"GITHUB_APP_INSTALLATION_ID,required"`
	PrivateKey     string `env:"GITHUB_APP_PRIVATE_KEY,required"`
}

func LoadGitHubAppConfig(ctx context.Context) (GitHubAppConfig, error) {
	var cfg GitHubAppConfig
	if err := envconfig.Process(ctx, &cfg); err != nil {
		return GitHubAppConfig{}, err
	}
	if cfg.AppID <= 0 || cfg.InstallationID <= 0 {
		return GitHubAppConfig{}, fmt.Errorf("GITHUB_APP_ID and GITHUB_APP_INSTALLATION_ID must be positive")
	}
	if cfg.PrivateKey == "" {
		return GitHubAppConfig{}, fmt.Errorf("GITHUB_APP_PRIVATE_KEY must not be empty")
	}
	return cfg, nil
}

func NewConfig(ctx context.Context) (*Config, error) {
	cfg := &Config{}
	if err := envconfig.Process(ctx, cfg); err != nil {
		return nil, err
	}

	naisApiTokenFromDisk, err := loadNaisApiToken()
	if err != nil {
		return nil, err
	}
	cfg.NaisApiToken = naisApiTokenFromDisk

	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func validateConfig(cfg *Config) error {
	if cfg.NaisApiToken == "" {
		return fmt.Errorf("missing NAIS API token")
	}

	if cfg.SlackApiToken == "" {
		return fmt.Errorf("missing Slack API token")
	}

	return nil
}

func loadNaisApiToken() (string, error) {
	envName := "NAIS_SERVICE_ACCOUNT_TOKEN_PATH"
	tokenLocation := os.Getenv(envName)
	if tokenLocation == "" {
		return "", fmt.Errorf("missing env var %s", envName)
	}
	fileContents, err := os.ReadFile(tokenLocation)
	if err != nil {
		return "", err
	}
	return string(fileContents), nil
}
