package classeviva

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	apiBaseURL   = "https://web.spaggiari.eu/rest/v1"
	apiDeviceKey = "Tg1NWEwNGIgIC0K"
	userAgent    = "CVVS/std/4.1.7 Android/10"
	maxBodyBytes = 16 << 20
)

// Client is a small, read-only ClasseViva API client. Credentials are loaded
// from the user's private config directory and never logged or returned.
type Client struct {
	uid      string
	password string
	student  string
	http     *http.Client

	tokenMu sync.Mutex
	token   string
}

// CredentialsPath returns the per-user credentials path. The environment
// override is useful for people who already keep their file elsewhere.
func CredentialsPath() (string, error) {
	if p := strings.TrimSpace(os.Getenv("CLASSEVIVA_CREDENTIALS_FILE")); p != "" {
		return filepath.Clean(p), nil
	}
	root, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("cannot locate the user configuration directory: %w", err)
	}
	return filepath.Join(root, "classeviva", "credentials.txt"), nil
}

// NewFromUserConfig loads the credentials for the current OS account.
func NewFromUserConfig() (*Client, error) {
	path, err := CredentialsPath()
	if err != nil {
		return nil, err
	}
	return NewFromFile(path)
}

// NewFromFile expects the ClasseViva UID on line one and password on line two.
func NewFromFile(path string) (*Client, error) {
	// Error messages returned from this package reach the MCP agent, so
	// they must never embed the credentials path (it contains the OS
	// username) or wrap OS errors that do. The path stays available to
	// the human operator through the local --credentials-path CLI flag.
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("credentials file not found; create it with the ClasseViva UID on line 1 and password on line 2")
		}
		return nil, errors.New("cannot read credentials file metadata")
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("credentials file is not a regular file")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("credentials file permissions are too broad; run chmod 600 on the credentials file")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("cannot read credentials file")
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) < 2 {
		return nil, errors.New("credentials file must contain the ClasseViva UID on line 1 and password on line 2")
	}
	uid := strings.TrimSpace(lines[0])
	password := strings.TrimSuffix(lines[1], "\r")
	if uid == "" || strings.TrimSpace(password) == "" {
		return nil, errors.New("credentials file must contain a non-empty UID and password")
	}
	if len(uid) < 2 {
		return nil, errors.New("the ClasseViva UID is too short to identify a student")
	}

	return &Client{
		uid:      uid,
		password: password,
		student:  studentIDFromUID(uid),
		http:     &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// studentIDFromUID converts the login UID to the numeric student ID expected
// by student endpoints. Some ClasseViva UIDs use S + eight digits + a final
// letter; that final letter is part of the login UID, not the student ID.
func studentIDFromUID(uid string) string {
	if len(uid) == 10 && strings.EqualFold(uid[:1], "S") && isASCIIDigits(uid[1:9]) && isASCIILetter(uid[9]) {
		return uid[1:9]
	}
	if len(uid) > 1 {
		return uid[1:]
	}
	return ""
}

func isASCIIDigits(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func isASCIILetter(value byte) bool {
	return value >= 'A' && value <= 'Z' || value >= 'a' && value <= 'z'
}

// There is deliberately no GetProfile method: the /card endpoint returns
// the student's name, birth date, fiscal code and school/class codes, and
// no agent task needs them. Not fetching the card at all is stronger than
// filtering it after the fact.

// ListHomeworks returns the separate homework index without changing completion state.
func (c *Client) ListHomeworks(ctx context.Context) (any, error) {
	return c.getJSON(ctx, "/students/"+url.PathEscape(c.student)+"/homeworks/index", homeworkFields)
}

// GetAgenda returns agenda entries for an inclusive date range.
func (c *Client) GetAgenda(ctx context.Context, from, to time.Time) (any, error) {
	if from.After(to) {
		return nil, errors.New("from must be on or before to")
	}
	if to.Sub(from) > 366*24*time.Hour {
		return nil, errors.New("date range cannot exceed 366 days")
	}
	path := "/students/" + url.PathEscape(c.student) + "/agenda/all/" + from.Format("20060102") + "/" + to.Format("20060102")
	return c.getJSON(ctx, path, agendaFields)
}

// GetLessons returns today's lessons, lessons for one date, or lessons in an
// inclusive date range. If no dates are supplied, it uses ClasseViva's today
// endpoint.
func (c *Client) GetLessons(ctx context.Context, date, from, to *time.Time) (any, error) {
	if date != nil {
		if from != nil || to != nil {
			return nil, errors.New("date cannot be combined with from and to")
		}
		path := "/students/" + url.PathEscape(c.student) + "/lessons/" + date.Format("20060102")
		return c.getJSON(ctx, path, lessonsFields)
	}

	if from == nil && to == nil {
		return c.getJSON(ctx, "/students/"+url.PathEscape(c.student)+"/lessons/today", lessonsFields)
	}
	if from == nil || to == nil {
		return nil, errors.New("from and to must be provided together")
	}
	if from.After(*to) {
		return nil, errors.New("from must be on or before to")
	}
	if to.Sub(*from) > 366*24*time.Hour {
		return nil, errors.New("date range cannot exceed 366 days")
	}

	path := "/students/" + url.PathEscape(c.student) + "/lessons/" + from.Format("20060102") + "/" + to.Format("20060102")
	return c.getJSON(ctx, path, lessonsFields)
}

// GetAbsences returns all absence records, records from a start date, or
// records in an inclusive date range.
func (c *Client) GetAbsences(ctx context.Context, from, to *time.Time) (any, error) {
	if from == nil {
		if to != nil {
			return nil, errors.New("from is required when to is provided")
		}
		return c.getJSON(ctx, "/students/"+url.PathEscape(c.student)+"/absences/details", absenceFields)
	}
	if to == nil {
		return c.getJSON(ctx, "/students/"+url.PathEscape(c.student)+"/absences/details/"+from.Format("20060102"), absenceFields)
	}
	if from.After(*to) {
		return nil, errors.New("from must be on or before to")
	}
	if to.Sub(*from) > 366*24*time.Hour {
		return nil, errors.New("date range cannot exceed 366 days")
	}

	path := "/students/" + url.PathEscape(c.student) + "/absences/details/" + from.Format("20060102") + "/" + to.Format("20060102")
	return c.getJSON(ctx, path, absenceFields)
}

// GetNoticeboard returns current notice-board items without marking them read.
func (c *Client) GetNoticeboard(ctx context.Context) (any, error) {
	return c.getJSON(ctx, "/students/"+url.PathEscape(c.student)+"/noticeboard", noticeFields)
}

// MarkNoticeRead changes the remote reading status of one notice.
func (c *Client) MarkNoticeRead(ctx context.Context, eventCode, publicationID string) error {
	if err := validatePathPart("event code", eventCode); err != nil {
		return err
	}
	if err := validatePathPart("publication id", publicationID); err != nil {
		return err
	}
	path := "/students/" + url.PathEscape(c.student) + "/noticeboard/read/" + url.PathEscape(eventCode) + "/" + url.PathEscape(publicationID) + "/101"
	body, _, err := c.authenticatedRequest(ctx, http.MethodPost, apiBaseURL+path, nil)
	if err != nil {
		return err
	}
	var result map[string]any
	if json.Unmarshal(body, &result) == nil {
		if _, failed := result["error"]; failed {
			return errors.New("ClasseViva returned an API error")
		}
	}
	return nil
}

// GetDidactics returns the list of didactic materials.
func (c *Client) GetDidactics(ctx context.Context) (any, error) {
	return c.getJSON(ctx, "/students/"+url.PathEscape(c.student)+"/didactics", didacticsFields)
}

// GetDidacticsItem returns one didactic item's original MIME type and bytes.
func (c *Client) GetDidacticsItem(ctx context.Context, contentID string) (string, []byte, error) {
	if err := validatePathPart("content id", contentID); err != nil {
		return "", nil, err
	}
	path := "/students/" + url.PathEscape(c.student) + "/didactics/item/" + url.PathEscape(contentID)
	body, mimeType, err := c.authenticatedRequest(ctx, http.MethodGet, apiBaseURL+path, nil)
	if err != nil {
		return "", nil, err
	}
	if json.Valid(body) {
		var response map[string]any
		if err := json.Unmarshal(body, &response); err == nil {
			if _, isAPIError := response["error"]; isAPIError {
				return "", nil, errors.New("ClasseViva returned an API error")
			}
		}
	}
	return mimeType, body, nil
}

// GetNoticeAttachment returns the raw bytes for an attachment, preserving file
// payloads even when their MIME type is textual or application/json.
func (c *Client) GetNoticeAttachment(ctx context.Context, eventCode, publicationID string, attachmentNumber int) (string, []byte, error) {
	if err := validatePathPart("event code", eventCode); err != nil {
		return "", nil, err
	}
	if err := validatePathPart("publication id", publicationID); err != nil {
		return "", nil, err
	}
	if attachmentNumber < 1 {
		return "", nil, fmt.Errorf("attachment number must be at least 1")
	}
	path := "/students/" + url.PathEscape(c.student) + "/noticeboard/attach/" + url.PathEscape(eventCode) + "/" + url.PathEscape(publicationID) + fmt.Sprintf("/%d", attachmentNumber)
	body, mimeType, err := c.authenticatedRequest(ctx, http.MethodGet, apiBaseURL+path, nil)
	if err != nil {
		return "", nil, err
	}
	if json.Valid(body) {
		var response map[string]any
		if err := json.Unmarshal(body, &response); err == nil {
			if _, isAPIError := response["error"]; isAPIError {
				return "", nil, errors.New("ClasseViva returned an API error")
			}
		}
	}
	return mimeType, body, nil
}

func validatePathPart(label, value string) error {
	if strings.TrimSpace(value) == "" || len(value) > 160 {
		return fmt.Errorf("%s is required and must be at most 160 characters", label)
	}
	return nil
}

// getJSON fetches a payload and projects it onto the endpoint allowlist
// before returning it. Raw API JSON must never reach the MCP layer (and
// hence the agent) unfiltered; see privacy.go.
func (c *Client) getJSON(ctx context.Context, path string, allowed map[string]bool) (any, error) {
	data, mimeType, body, err := c.getJSONOrFile(ctx, path)
	if err != nil {
		return nil, err
	}
	if data != nil {
		return c.projectForAgent(data, allowed), nil
	}
	return nil, fmt.Errorf("ClasseViva returned %s data where JSON was expected (%d bytes)", mimeType, len(body))
}

func (c *Client) getJSONOrFile(ctx context.Context, path string) (any, string, []byte, error) {
	body, mimeType, err := c.authenticatedRequest(ctx, http.MethodGet, apiBaseURL+path, nil)
	if err != nil {
		return nil, "", nil, err
	}
	if json.Valid(body) {
		var value any
		if err := json.Unmarshal(body, &value); err != nil {
			return nil, "", nil, errors.New("cannot decode ClasseViva JSON")
		}
		if obj, ok := value.(map[string]any); ok {
			if _, failed := obj["error"]; failed {
				return nil, "", nil, errors.New("ClasseViva returned an API error")
			}
		}
		return value, mimeType, nil, nil
	}
	return nil, mimeType, body, nil
}

func (c *Client) authenticatedRequest(ctx context.Context, method, endpoint string, payload any) ([]byte, string, error) {
	token, err := c.getToken(ctx)
	if err != nil {
		return nil, "", err
	}
	for attempt := 0; attempt < 2; attempt++ {
		body, mimeType, status, err := c.request(ctx, method, endpoint, payload, token)
		if err != nil {
			return nil, "", err
		}
		if status == http.StatusUnauthorized || status == http.StatusForbidden {
			if attempt == 0 {
				c.clearToken(token)
				token, err = c.getToken(ctx)
				if err != nil {
					return nil, "", err
				}
				continue
			}
		}
		if status < 200 || status >= 300 {
			return nil, "", fmt.Errorf("ClasseViva request failed with HTTP %d", status)
		}
		return body, mimeType, nil
	}
	return nil, "", errors.New("ClasseViva authentication failed after retry")
}

func (c *Client) getToken(ctx context.Context) (string, error) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	if c.token != "" {
		return c.token, nil
	}
	loginBody, err := json.Marshal(map[string]string{
		"ident": "",
		"pass":  c.password,
		"uid":   c.uid,
	})
	if err != nil {
		return "", errors.New("cannot prepare ClasseViva login")
	}
	body, _, status, err := c.request(ctx, http.MethodPost, apiBaseURL+"/auth/login", json.RawMessage(loginBody), "")
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("ClasseViva login failed with HTTP %d; verify the local credentials file", status)
	}
	var result struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &result); err != nil || result.Token == "" {
		return "", errors.New("ClasseViva login response did not contain a session token")
	}
	c.token = result.Token
	return c.token, nil
}

func (c *Client) clearToken(expected string) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	if c.token == expected {
		c.token = ""
	}
}

func (c *Client) request(ctx context.Context, method, endpoint string, payload any, token string) ([]byte, string, int, error) {
	var requestBody io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, "", 0, errors.New("cannot encode ClasseViva request")
		}
		requestBody = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, requestBody)
	if err != nil {
		return nil, "", 0, errors.New("cannot prepare ClasseViva request")
	}
	req.Header.Set("Z-DEV-ApiKey", apiDeviceKey)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json, application/octet-stream, */*")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Z-Auth-Token", token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// Deliberately not wrapped: transport errors embed the request
		// URL, which contains the numeric student ID.
		return nil, "", 0, errors.New("ClasseViva request failed")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		return nil, "", 0, errors.New("cannot read ClasseViva response")
	}
	if len(body) > maxBodyBytes {
		return nil, "", 0, errors.New("ClasseViva response exceeds the 16 MiB safety limit")
	}
	mimeType := resp.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = http.DetectContentType(body)
	}
	if parsed, _, err := mime.ParseMediaType(mimeType); err == nil {
		mimeType = parsed
	}
	return body, mimeType, resp.StatusCode, nil
}
