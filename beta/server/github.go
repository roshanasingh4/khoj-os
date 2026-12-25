package main

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Auth gives the Authorization header for GitHub's API.
type Auth interface {
	Header(ctx context.Context, gh *GitHub) (string, error)
}

func newAuth(cfg Config) (Auth, error) {
	switch {
	case cfg.AppID != "" || cfg.AppKeyFile != "" || cfg.AppInstallation != "":
		if cfg.AppID == "" || cfg.AppKeyFile == "" || cfg.AppInstallation == "" {
			return nil, errors.New("a GitHub App needs -app-id, -app-installation-id and -app-key-file")
		}
		b, err := os.ReadFile(cfg.AppKeyFile)
		if err != nil {
			return nil, fmt.Errorf("app key: %w", err)
		}
		key, err := parseKey(b)
		if err != nil {
			return nil, fmt.Errorf("app key: %w", err)
		}
		return &appAuth{id: cfg.AppID, installation: cfg.AppInstallation, key: key}, nil
	case cfg.TokenFile != "":
		b, err := os.ReadFile(cfg.TokenFile)
		if err != nil {
			return nil, fmt.Errorf("token: %w", err)
		}
		tok := strings.TrimSpace(string(b))
		if tok == "" || strings.ContainsAny(tok, " \n\r\t") {
			return nil, errors.New("token file is empty or not one token")
		}
		return tokenAuth(tok), nil
	}
	return nil, errors.New("no GitHub access: set -token-file, or -app-id, -app-installation-id and -app-key-file")
}

type tokenAuth string

func (t tokenAuth) Header(context.Context, *GitHub) (string, error) {
	return "Bearer " + string(t), nil
}

// appAuth signs a short JWT with the app's key and swaps it for an installation token (valid for an hour).
type appAuth struct {
	id, installation string
	key              *rsa.PrivateKey
	mu               sync.Mutex
	token            string
	expires          time.Time
}

func parseKey(b []byte) (*rsa.PrivateKey, error) {
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, errors.New("not PEM")
	}
	if k, err := x509.ParsePKCS1PrivateKey(blk.Bytes); err == nil {
		return k, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not an RSA key")
	}
	return rk, nil
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// JWT returns the app's JSON Web Token (RS256), as GitHub's docs describe.
func (a *appAuth) JWT(now time.Time) (string, error) {
	head := b64([]byte(`{"alg":"RS256","typ":"JWT"}`))
	claims, _ := json.Marshal(map[string]any{"iat": now.Add(-60 * time.Second).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(), "iss": a.id})
	msg := head + "." + b64(claims)
	sum := sha256.Sum256([]byte(msg))
	sig, err := rsa.SignPKCS1v15(rand.Reader, a.key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return msg + "." + b64(sig), nil
}

func (a *appAuth) Header(ctx context.Context, gh *GitHub) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.token != "" && time.Until(a.expires) > 5*time.Minute {
		return "Bearer " + a.token, nil
	}
	jwt, err := a.JWT(time.Now())
	if err != nil {
		return "", err
	}
	var out struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := gh.call(ctx, "Bearer "+jwt, http.MethodPost, "/app/installations/"+url.PathEscape(a.installation)+"/access_tokens",
		nil, &out); err != nil {
		return "", fmt.Errorf("installation token: %w", err)
	}
	a.token, a.expires = out.Token, out.ExpiresAt
	return "Bearer " + a.token, nil
}

// GitHub is the little of GitHub's REST API the receiver needs.
type GitHub struct {
	API, Repo string
	Auth      Auth
	Client    *http.Client

	mu        sync.Mutex
	private   *bool
	checked   time.Time
	labels    map[string]bool
	branchOK  map[string]bool
	htmlURL   string
	defBranch string
}

// HTTPError is a non-2xx answer.
type HTTPError struct {
	Status int
	Body   string
}

func (e *HTTPError) Error() string { return fmt.Sprintf("github: %d %s", e.Status, e.Body) }

func (g *GitHub) call(ctx context.Context, auth, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, g.API+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "khoj-feedback-receiver")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	res, err := g.Client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode/100 != 2 {
		msg := string(b)
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return &HTTPError{Status: res.StatusCode, Body: msg}
	}
	if out != nil && len(b) > 0 {
		return json.Unmarshal(b, out)
	}
	return nil
}

func (g *GitHub) do(ctx context.Context, method, path string, in, out any) error {
	auth, err := g.Auth.Header(ctx, g)
	if err != nil {
		return err
	}
	return g.call(ctx, auth, method, path, in, out)
}

func (g *GitHub) repoPath() string { return "/repos/" + g.Repo }

// Private reports whether the repository is private (checked once an hour).
func (g *GitHub) Private(ctx context.Context) (bool, error) {
	g.mu.Lock()
	if g.private != nil && time.Since(g.checked) < time.Hour {
		p := *g.private
		g.mu.Unlock()
		return p, nil
	}
	g.mu.Unlock()
	var repo struct {
		Private       bool   `json:"private"`
		HTMLURL       string `json:"html_url"`
		DefaultBranch string `json:"default_branch"`
	}
	if err := g.do(ctx, http.MethodGet, g.repoPath(), nil, &repo); err != nil {
		return false, err
	}
	g.mu.Lock()
	g.private, g.checked, g.htmlURL, g.defBranch = &repo.Private, time.Now(), repo.HTMLURL, repo.DefaultBranch
	g.mu.Unlock()
	return repo.Private, nil
}

// ensureLabel makes a label once (GitHub silently drops labels that do not exist for some tokens).
func (g *GitHub) ensureLabel(ctx context.Context, name string) {
	g.mu.Lock()
	if g.labels == nil {
		g.labels = map[string]bool{}
	}
	done := g.labels[name]
	g.mu.Unlock()
	if done {
		return
	}
	color := "c5def5"
	switch {
	case name == "feedback":
		color = "1446a0"
	case strings.HasPrefix(name, "channel:"):
		color = "0d9488"
	case strings.HasPrefix(name, "area:"):
		color = "e9a21f"
	}
	err := g.do(ctx, http.MethodPost, g.repoPath()+"/labels", map[string]string{"name": name, "color": color}, nil)
	var he *HTTPError
	if err == nil || errors.As(err, &he) && he.Status == 422 { // 422: it exists
		g.mu.Lock()
		g.labels[name] = true
		g.mu.Unlock()
	}
}

// CreateIssue files an issue and returns its number.
func (g *GitHub) CreateIssue(ctx context.Context, title, body string, labels []string) (int, error) {
	for _, l := range labels {
		g.ensureLabel(ctx, l)
	}
	var out struct {
		Number int `json:"number"`
	}
	err := g.do(ctx, http.MethodPost, g.repoPath()+"/issues", map[string]any{"title": title, "body": body,
		"labels": labels}, &out)
	if err != nil {
		return 0, err
	}
	if out.Number == 0 {
		return 0, errors.New("github: no issue number")
	}
	return out.Number, nil
}

// ensureBranch makes the screenshots branch from the default branch the first time.
func (g *GitHub) ensureBranch(ctx context.Context, branch string) error {
	g.mu.Lock()
	if g.branchOK[branch] {
		g.mu.Unlock()
		return nil
	}
	def := g.defBranch
	g.mu.Unlock()
	err := g.do(ctx, http.MethodGet, g.repoPath()+"/git/ref/heads/"+url.PathEscape(branch), nil, nil)
	var he *HTTPError
	if err != nil && errors.As(err, &he) && he.Status == 404 {
		if def == "" {
			def = "main"
		}
		var ref struct {
			Object struct {
				SHA string `json:"sha"`
			} `json:"object"`
		}
		if err := g.do(ctx, http.MethodGet, g.repoPath()+"/git/ref/heads/"+url.PathEscape(def), nil, &ref); err != nil {
			return err
		}
		err = g.do(ctx, http.MethodPost, g.repoPath()+"/git/refs", map[string]string{"ref": "refs/heads/" + branch,
			"sha": ref.Object.SHA}, nil)
	}
	if err != nil {
		return err
	}
	g.mu.Lock()
	if g.branchOK == nil {
		g.branchOK = map[string]bool{}
	}
	g.branchOK[branch] = true
	g.mu.Unlock()
	return nil
}

// PutFile commits a file to a branch and returns a link to it that works for people with access to the repo.
func (g *GitHub) PutFile(ctx context.Context, branch, path string, content []byte, message string) (string, error) {
	if err := g.ensureBranch(ctx, branch); err != nil {
		return "", err
	}
	err := g.do(ctx, http.MethodPut, g.repoPath()+"/contents/"+path, map[string]string{"message": message,
		"content": base64.StdEncoding.EncodeToString(content), "branch": branch}, nil)
	if err != nil {
		return "", err
	}
	g.mu.Lock()
	base := g.htmlURL
	g.mu.Unlock()
	if base == "" {
		base = "https://github.com/" + g.Repo
	}
	return base + "/blob/" + url.PathEscape(branch) + "/" + path, nil
}
