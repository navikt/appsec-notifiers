package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/navikt/appsec-notifiers/internal/httputils"
	"github.com/sirupsen/logrus"
)

type GithubClient struct {
	client *http.Client
	log    logrus.FieldLogger
}

func NewClient(base http.RoundTripper, appID, installationID int64, privateKey []byte, log logrus.FieldLogger) (*GithubClient, error) {
	transport, err := ghinstallation.New(base, appID, installationID, privateKey)
	if err != nil {
		return nil, fmt.Errorf("create GitHub App transport: %w", err)
	}
	return &GithubClient{
		client: &http.Client{Transport: transport},
		log:    log,
	}, nil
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

func (r RepoWithSecret) Name() string {
	parts := strings.SplitN(r.FullName, "/", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return r.FullName
}

func (c *GithubClient) ReposWithSecretAlerts(ctx context.Context) ([]RepoWithSecret, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"https://api.github.com/orgs/navikt/secret-scanning/alerts?state=open&per_page=100&hide_secret=true",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", httputils.UserAgent)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch secret scanning alerts: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.log.WithError(err).Errorf("failed to close response body")
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code from GitHub secret scanning API: %d", resp.StatusCode)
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
