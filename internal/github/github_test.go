package github

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestReposWithSecretAlertsUsesInstallationToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	privateKey := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})
	var tokenRequested bool
	transport := testTransport(func(req *http.Request) (*http.Response, error) {
		resp := &http.Response{Header: make(http.Header)}
		switch req.URL.Path {
		case "/app/installations/456/access_tokens":
			if auth := req.Header.Get("Authorization"); req.Method != http.MethodPost ||
				!strings.HasPrefix(auth, "Bearer ") || strings.Count(auth, ".") != 2 {
				t.Fatal("expected a signed App JWT on the installation token request")
			}
			tokenRequested = true
			resp.StatusCode = http.StatusCreated
			resp.Body = io.NopCloser(strings.NewReader(fmt.Sprintf(`{"token":"test-installation-token","expires_at":%q}`, time.Now().Add(time.Hour).UTC().Format(time.RFC3339))))
		case "/orgs/navikt/secret-scanning/alerts":
			if !tokenRequested || req.Method != http.MethodGet ||
				req.Header.Get("Authorization") != "token test-installation-token" {
				t.Fatal("expected the minted installation token on the secret scanning request")
			}
			if query := req.URL.Query(); query.Get("state") != "open" || query.Get("hide_secret") != "true" {
				t.Errorf("expected open alerts without literal secrets, got query %v", query)
			}
			resp.StatusCode = http.StatusOK
			resp.Body = io.NopCloser(strings.NewReader(`[{"repository":{"full_name":"navikt/example"},"secret_type_display_name":"Example token"}]`))
		default:
			return nil, fmt.Errorf("unexpected GitHub API path: %s", req.URL.Path)
		}
		return resp, nil
	})
	client, err := NewClient(transport, 123, 456, privateKey, logrus.New())
	if err != nil {
		t.Fatal(err)
	}
	alerts, err := client.ReposWithSecretAlerts(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := RepoWithSecret{FullName: "navikt/example", SecretType: "Example token"}
	if len(alerts) != 1 || alerts[0] != want {
		t.Fatalf("got alerts %+v, want [%+v]", alerts, want)
	}
}

func TestRepoWithSecret_Name(t *testing.T) {
	tests := []struct {
		name     string
		fullName string
		expected string
	}{
		{
			name:     "standard org/repo format",
			fullName: "navikt/my-app",
			expected: "my-app",
		},
		{
			name:     "repo name with hyphens",
			fullName: "navikt/my-complex-repo-name",
			expected: "my-complex-repo-name",
		},
		{
			name:     "repo name with slashes in name is handled safely",
			fullName: "navikt/repo/extra",
			expected: "repo/extra",
		},
		{
			name:     "no slash returns full name",
			fullName: "justarepo",
			expected: "justarepo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := RepoWithSecret{FullName: tt.fullName}
			if got := r.Name(); got != tt.expected {
				t.Errorf("Name() = %q, want %q", got, tt.expected)
			}
		})
	}
}
