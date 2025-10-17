package vrcclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type HTTPError struct {
	Code int
	Body []byte
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("%d: %s", e.Code, e.Body)
}

type AuthData struct {
	AuthCookie  string `json:"auth_cookie" yaml:"auth_cookie"`
	TwoFACookie string `json:"two_fa_cookie" yaml:"two_fa_cookie"`
}

type Client struct {
	client    *http.Client
	userAgent string
	baseURL   string
}

func New(opts ...Option) *Client {
	c := &Client{
		client:    &http.Client{Timeout: 15 * time.Second},
		userAgent: "",
		baseURL:   "https://api.vrchat.cloud/api/1",
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

func (c *Client) AuthWith2Fa(ctx context.Context, auth UserPass, totpCode string) (*ClientAuth, error) {
	authCookie, err := c.auth(ctx, auth)
	if err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}

	twoFACookie, err := c.auth2fa(ctx, authCookie, totpCode)
	if err != nil {
		return nil, fmt.Errorf("auth2fa: %w", err)
	}

	return &ClientAuth{
		c:        c,
		authData: AuthData{AuthCookie: authCookie, TwoFACookie: twoFACookie},
	}, nil
}

func (c *Client) AuthWith2FaSecret(ctx context.Context, auth UserPass, totpSecret string) (*ClientAuth, error) {
	totpCode, err := generateTotp(totpSecret)
	if err != nil {
		return nil, fmt.Errorf("totp: %w", err)
	}

	return c.AuthWith2Fa(ctx, auth, totpCode)
}

func (c *Client) RestoreAuth(a AuthData) *ClientAuth {
	return &ClientAuth{c: c, authData: a}
}

func (c *Client) do(req *http.Request, checkStatus bool) (*http.Response, error) {
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do: %w", err)
	}

	if checkStatus && resp.StatusCode != http.StatusOK {
		var body []byte
		body, err = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("read body: %w", err)
		}

		return nil, &HTTPError{
			Code: resp.StatusCode,
			Body: body,
		}
	}

	return resp, nil
}

func (c *Client) auth(ctx context.Context, auth UserPass) (string, error) {
	u, err := url.JoinPath(c.baseURL, "/auth/user")
	if err != nil {
		return "", fmt.Errorf("join path: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("request: %w", err)
	}

	req.SetBasicAuth(auth.Username, auth.Password)

	resp, err := c.do(req, true)
	if err != nil {
		return "", fmt.Errorf("do: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	var authCookie string
	for _, cookie := range resp.Cookies() {
		if cookie.Name != "auth" {
			continue
		}

		authCookie = cookie.Value
		break
	}

	if authCookie == "" {
		return "", errors.New("no auth cookie") //nolint:err113
	}

	return authCookie, nil
}

func (c *Client) auth2fa(ctx context.Context, authCookie, totpCode string) (string, error) {
	u, err := url.JoinPath(c.baseURL, "/auth/twofactorauth/totp/verify")
	if err != nil {
		return "", fmt.Errorf("join path: %w", err)
	}

	reqBody := `{"code":"` + totpCode + `"}`
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(reqBody))
	if err != nil {
		return "", fmt.Errorf("request: %w", err)
	}
	req.Header.Set("Cookie", "auth="+authCookie)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.do(req, true)
	if err != nil {
		return "", fmt.Errorf("do: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	var twoFACookie string
	for _, cookie := range resp.Cookies() {
		if cookie.Name != "twoFactorAuth" {
			continue
		}

		twoFACookie = cookie.Value
		break
	}

	if twoFACookie == "" {
		return "", errors.New("no twoFactorAuth cookie") //nolint:err113
	}

	return twoFACookie, nil
}

type ClientAuth struct {
	c        *Client
	authData AuthData
}

func (c *ClientAuth) GetAuthData() AuthData {
	return c.authData
}

func (c *ClientAuth) CheckAuth(ctx context.Context) (bool, error) {
	u, err := url.JoinPath(c.c.baseURL, "/auth")
	if err != nil {
		return false, fmt.Errorf("join path: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return false, fmt.Errorf("request: %w", err)
	}
	req.Header.Add("Cookie", "auth="+c.authData.AuthCookie)

	resp, err := c.c.do(req, false)
	if err != nil {
		return false, fmt.Errorf("do: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	return resp.StatusCode == http.StatusOK, nil
}

func (c *ClientAuth) CurrentUser(ctx context.Context) (*User, error) {
	u, err := url.JoinPath(c.c.baseURL, "/auth/user")
	if err != nil {
		return nil, fmt.Errorf("join path: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	var response User
	err = c.doAndDecode(req, &response)
	if err != nil {
		return nil, fmt.Errorf("do: %w", err)
	}

	response.fix()

	return &response, nil
}

func (c *ClientAuth) Group(ctx context.Context, groupID string) (*GroupResponse, error) {
	u, err := url.JoinPath(c.c.baseURL, "/groups/"+groupID)
	if err != nil {
		return nil, fmt.Errorf("join path: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	var response GroupResponse
	err = c.doAndDecode(req, &response)
	if err != nil {
		return nil, fmt.Errorf("do: %w", err)
	}

	response.fix()

	return &response, nil
}

func (c *ClientAuth) GroupSearch(ctx context.Context, name string, count int) ([]*GroupSearchResponse, error) {
	u, err := url.JoinPath(c.c.baseURL, "/groups")
	if err != nil {
		return nil, fmt.Errorf("join path: %w", err)
	}

	values := make(url.Values)
	values.Set("query", name)
	values.Set("n", strconv.Itoa(count))
	u += "?" + values.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	// Group search does not work with custom UserAgent.
	req.Header.Set("User-Agent", c.c.userAgent)

	var response []*GroupSearchResponse
	err = c.doAndDecode(req, &response)
	if err != nil {
		return nil, fmt.Errorf("do: %w", err)
	}

	for i := range response {
		response[i].fix()
	}

	return response, nil
}

func (c *ClientAuth) GroupCalendar(ctx context.Context, groupID string) (*GroupCalendarResponse, error) {
	u, err := url.JoinPath(c.c.baseURL, "/calendar/"+groupID)
	if err != nil {
		return nil, fmt.Errorf("join path: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	var response GroupCalendarResponse
	err = c.doAndDecode(req, &response)
	if err != nil {
		return nil, fmt.Errorf("do: %w", err)
	}

	response.fix()

	return &response, nil
}

func (c *ClientAuth) GroupPosts(ctx context.Context, groupID string, count, offset int) (*GroupPostsResponse, error) {
	u, err := url.JoinPath(c.c.baseURL, "/groups/"+groupID+"/posts")
	if err != nil {
		return nil, fmt.Errorf("join path: %w", err)
	}

	values := make(url.Values)
	values.Set("n", strconv.Itoa(count))
	values.Set("offset", strconv.Itoa(offset))
	u += "?" + values.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	var response GroupPostsResponse
	err = c.doAndDecode(req, &response)
	if err != nil {
		return nil, fmt.Errorf("do: %w", err)
	}

	response.fix()

	return &response, nil
}

func (c *ClientAuth) Notifications(ctx context.Context) ([]*Notification, error) {
	u, err := url.JoinPath(c.c.baseURL, "/notifications")
	if err != nil {
		return nil, fmt.Errorf("join path: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	var response []*Notification
	err = c.doAndDecode(req, &response)
	if err != nil {
		return nil, fmt.Errorf("do: %w", err)
	}

	for i := range response {
		response[i].fix()
	}

	return response, nil
}

func (c *ClientAuth) DeleteNotification(ctx context.Context, notificationID string) error {
	u, err := url.JoinPath(c.c.baseURL, "/notifications/"+notificationID+"/respond")
	if err != nil {
		return fmt.Errorf("join path: %w", err)
	}

	const data = `{"responseType":"delete","responseData":""}`
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(data))
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("do: %w", err)
	}
	_ = resp.Body.Close()

	return nil
}

func (c *ClientAuth) ClearNotification(ctx context.Context) error {
	u, err := url.JoinPath(c.c.baseURL, "/notifications")
	if err != nil {
		return fmt.Errorf("join path: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, u, http.NoBody)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("do: %w", err)
	}
	_ = resp.Body.Close()

	return nil
}

func (c *ClientAuth) doAndDecode(req *http.Request, v any) error {
	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("do: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	return json.NewDecoder(resp.Body).Decode(v) //nolint:wrapcheck
}

func (c *ClientAuth) do(req *http.Request) (*http.Response, error) {
	req.Header.Set("Cookie", "auth="+c.authData.AuthCookie)
	req.Header.Add("Cookie", "twoFactorAuth="+c.authData.TwoFACookie)

	return c.c.do(req, true)
}
