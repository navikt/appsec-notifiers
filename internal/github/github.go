package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/navikt/appsec-notifiers/internal/httputils"
	"github.com/sirupsen/logrus"
)

const ghApiBaseUrl = "https://api.github.com"

type GithubClient struct {
	apiToken string
	log      logrus.FieldLogger
}

func NewClient(apiToken string, log logrus.FieldLogger) *GithubClient {
	return &GithubClient{
		apiToken: apiToken,
		log:      log,
	}
}

type secretAlertResponse struct {
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
	SecretTypeDisplayName string `json:"secret_type_display_name"`
}

type RepoWithSecret struct {
	FullName   string
	SecretType string
}

type SecAdvResponse struct {
	Author      Author    `json:"author"`
	CreatedAt   time.Time `json:"created_at"`
	WithdrawnAt string    `json:"withdrawn_at"`
	Severity    string    `json:"severity"`
	Summary     string    `json:"summary"`
	HtmlUrl     URL       `json:"html_url"`
}

type Author struct {
	Login string `json:"login"`
}

type URL struct{ url.URL }

func (u URL) UnmarshalText(b []byte) error {
	p, err := url.Parse(string(b))
	if err != nil {
		return err
	}
	u.URL = *p
	return nil
}

func (u URL) MarshalText() ([]byte, error) {
	return []byte(u.String()), nil
}

func (r RepoWithSecret) Name() string {
	parts := strings.SplitN(r.FullName, "/", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return r.FullName
}

func (c *GithubClient) ReposWithSecretAlerts(ctx context.Context) ([]RepoWithSecret, error) {
	resp, err := c.getRequest("orgs/navikt/secret-scanning/alerts?state=open&per_page=100", ctx)
	if err != nil {
		return nil, fmt.Errorf("make request: %w", err)
	}

	var alerts []secretAlertResponse
	if err := json.NewDecoder(resp.Body).Decode(&alerts); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	ret := make([]RepoWithSecret, 0, len(alerts))
	for _, a := range alerts {
		ret = append(ret, RepoWithSecret{
			FullName:   a.Repository.FullName,
			SecretType: a.SecretTypeDisplayName,
		})
	}

	c.log.WithField("num_alerts", len(ret)).Debugf("fetched secret scanning alerts from GitHub")
	return ret, nil
}

func (c *GithubClient) SecurityAdvisories(ctx context.Context) ([]SecAdvResponse, error) {
	resp, err := c.getRequest("orgs/navikt/security-advisories?state=draft&per_page=100", ctx)
	if err != nil {
		return nil, fmt.Errorf("make request: %w", err)
	}
	var advisories []SecAdvResponse
	if err := json.NewDecoder(resp.Body).Decode(&advisories); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return advisories, nil
}

func (c *GithubClient) getRequest(path string, ctx context.Context) (*http.Response, error) {
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, fmt.Sprintf("%s%s", ghApiBaseUrl, path), nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiToken)
	req.Header.Set("User-Agent", httputils.UserAgent)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch secret scanning alerts: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.log.WithError(err).Errorf("failed to close response body")
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code from GitHub API: %d", resp.StatusCode)
	}
	return resp, nil
}
