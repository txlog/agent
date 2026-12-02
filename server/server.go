// Package server is the client of the txlog server API.
package server

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Masterminds/semver/v3"
	"github.com/go-resty/resty/v2"
	"github.com/txlog/agent/dnf"
	"github.com/txlog/agent/host"
)

// The first server versions to support each feature the agent uses.
const (
	MinVersionNeedsRestarting = "1.8.0"
	MinVersionAPIKey          = "1.14.0"
	MinVersionReplace         = "1.38.0"
)

// Auth holds the credentials sent with every request. An API key, when set,
// is used instead of the username and password.
type Auth struct {
	APIKey   string
	Username string
	Password string
}

type Client struct {
	http    *resty.Client
	version func() (string, error)
}

func New(url string, auth Auth) *Client {
	client := resty.New().
		SetTimeout(30*time.Second).
		SetBaseURL(url).
		SetHeader("Content-Type", "application/json")
	if auth.APIKey != "" {
		client.SetHeader("X-API-Key", auth.APIKey)
	} else if auth.Username != "" {
		client.SetBasicAuth(auth.Username, auth.Password)
	}

	c := &Client{http: client}
	c.version = sync.OnceValues(c.fetchVersion)
	return c
}

func check(response *resty.Response, err error) error {
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}
	switch response.StatusCode() {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized:
		return errors.New("authentication failed: invalid credentials (API key or username/password)")
	}
	return fmt.Errorf("server returned status code %d: %s", response.StatusCode(), response.String())
}

// Version returns the server version. The server is asked once per client.
func (c *Client) Version() (string, error) {
	return c.version()
}

func (c *Client) fetchVersion() (string, error) {
	var body struct {
		Version string `json:"version"`
	}
	if err := check(c.http.R().SetResult(&body).Get("/v1/version")); err != nil {
		return "", err
	}
	return body.Version, nil
}

// RequireVersion returns an error unless the server is at least version min.
func (c *Client) RequireVersion(min string) error {
	version, err := c.Version()
	if err != nil {
		return err
	}
	current, err := semver.NewVersion(version)
	if err != nil {
		return fmt.Errorf("invalid server version %q, %s or later is required", version, min)
	}
	if current.LessThan(semver.MustParse(min)) {
		return fmt.Errorf("server version %s is older than %s", version, min)
	}
	return nil
}

// SavedTransactions returns the IDs of the transactions the server stores for
// the host.
func (c *Client) SavedTransactions(h host.Identity) (map[int]bool, error) {
	var ids []int
	err := check(c.http.R().
		SetQueryParams(map[string]string{"machine_id": h.MachineID, "hostname": h.Hostname}).
		SetResult(&ids).
		Get("/v1/transactions/ids"))
	saved := make(map[int]bool, len(ids))
	for _, id := range ids {
		saved[id] = true
	}
	return saved, err
}

// SendTransaction stores a transaction, replacing any copy the server has.
// Servers older than MinVersionReplace keep their copy.
func (c *Client) SendTransaction(h host.Identity, t dnf.Transaction) error {
	return check(c.http.R().
		SetQueryParam("replace", "true").
		SetBody(map[string]any{
			"transaction_id":   strconv.Itoa(t.ID),
			"machine_id":       h.MachineID,
			"hostname":         h.Hostname,
			"begin_time":       t.BeginTime,
			"end_time":         t.EndTime,
			"actions":          t.Actions,
			"altered":          t.Altered,
			"user":             t.User,
			"return_code":      t.ReturnCode,
			"release_version":  t.Releasever,
			"command_line":     t.CommandLine,
			"comment":          t.Comment,
			"scriptlet_output": strings.Join(t.ScriptletOutput, "\n"),
			"items":            t.Packages,
		}).
		Post("/v1/transactions"))
}

// TransactionItems returns the packages the server stores for a transaction.
func (c *Client) TransactionItems(h host.Identity, id int) ([]dnf.Package, error) {
	var body struct {
		Items []dnf.Package `json:"items"`
	}
	err := check(c.http.R().
		SetQueryParams(map[string]string{"machine_id": h.MachineID, "transaction_id": strconv.Itoa(id)}).
		SetResult(&body).
		Get("/v1/items"))
	return body.Items, err
}

// Execution is the outcome of one 'txlog build'. NeedsRestarting is only
// sent when set, as servers older than MinVersionNeedsRestarting lack it.
type Execution struct {
	Success          bool
	Details          string
	Processed        int
	Sent             int
	AgentVersion     string
	OS               string
	NeedsRestarting  *bool
	RestartingReason string
}

func (c *Client) SaveExecution(h host.Identity, e Execution) error {
	body := map[string]any{
		"machine_id":             h.MachineID,
		"hostname":               h.Hostname,
		"executed_at":            time.Now().Format(time.RFC3339),
		"details":                e.Details,
		"success":                e.Success,
		"transactions_processed": e.Processed,
		"transactions_sent":      e.Sent,
		"agent_version":          e.AgentVersion,
		"os":                     e.OS,
	}
	if e.NeedsRestarting != nil {
		body["needs_restarting"] = *e.NeedsRestarting
		body["restarting_reason"] = e.RestartingReason
	}
	return check(c.http.R().SetBody(body).Post("/v1/executions"))
}
