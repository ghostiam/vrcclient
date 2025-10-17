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

func New(opts ...Option) (*Client, error) {
	c := &Client{
		client:    &http.Client{Timeout: 15 * time.Second},
		userAgent: "",
		baseURL:   "https://api.vrchat.cloud/api/1",
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.userAgent == "" {
		return nil, errors.New("WithIdentify() option is required") //nolint:err113
	}

	return c, nil
}

func (c *Client) AuthWith2Fa(ctx context.Context, username, password, totpCode string) (*ClientAuth, error) {
	authCookie, err := c.auth(ctx, username, password)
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

func (c *Client) AuthWith2FaSecret(ctx context.Context, username, password, totpSecret string) (*ClientAuth, error) {
	totpCode, err := generateTotp(totpSecret)
	if err != nil {
		return nil, fmt.Errorf("totp: %w", err)
	}

	return c.AuthWith2Fa(ctx, username, password, totpCode)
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

func (c *Client) auth(ctx context.Context, username, password string) (string, error) {
	u, err := url.JoinPath(c.baseURL, "/auth/user")
	if err != nil {
		return "", fmt.Errorf("join path: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("request: %w", err)
	}

	req.SetBasicAuth(username, password)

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
	path := "/auth/user"

	var response User
	err := c.doRequest(ctx, http.MethodGet, path, nil, http.NoBody, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *ClientAuth) User(ctx context.Context, userID string) (*User, error) {
	path := "/users/" + userID

	var response User
	err := c.doRequest(ctx, http.MethodGet, path, nil, http.NoBody, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *ClientAuth) UserSearch(ctx context.Context, name string, count int) (UserSearchResponse, error) {
	path := "/users"

	query := make(url.Values)
	query.Set("search", name)
	query.Set("n", strconv.Itoa(count))

	var response UserSearchResponse
	err := c.doRequest(ctx, http.MethodGet, path, query, http.NoBody, &response)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (c *ClientAuth) Group(ctx context.Context, groupID string) (*Group, error) {
	path := "/groups/" + groupID

	var response Group
	err := c.doRequest(ctx, http.MethodGet, path, nil, http.NoBody, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *ClientAuth) GroupSearch(ctx context.Context, name string, count int) (GroupSearchResponse, error) {
	path := "/groups"

	query := make(url.Values)
	query.Set("query", name)
	query.Set("n", strconv.Itoa(count))

	var response GroupSearchResponse
	err := c.doRequest(ctx, http.MethodGet, path, query, http.NoBody, &response)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (c *ClientAuth) GroupCalendar(ctx context.Context, groupID string) (*GroupCalendarResponse, error) {
	path := "/calendar/" + groupID

	var response GroupCalendarResponse
	err := c.doRequest(ctx, http.MethodGet, path, nil, http.NoBody, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *ClientAuth) GroupPosts(ctx context.Context, groupID string, count, offset int) (*GroupPostsResponse, error) {
	path := "/groups/" + groupID + "/posts"

	query := make(url.Values)
	query.Set("n", strconv.Itoa(count))
	query.Set("offset", strconv.Itoa(offset))

	var response GroupPostsResponse
	err := c.doRequest(ctx, http.MethodGet, path, query, http.NoBody, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *ClientAuth) Notifications(ctx context.Context) (Notifications, error) {
	path := "/notifications"

	var response Notifications
	err := c.doRequest(ctx, http.MethodGet, path, nil, http.NoBody, &response)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func (c *ClientAuth) DeleteNotification(ctx context.Context, notificationID string) error {
	path := "/notifications/" + notificationID + "/respond"

	const data = `{"responseType":"delete","responseData":""}`
	return c.doRequest(ctx, http.MethodPost, path, nil, strings.NewReader(data), nil)
}

func (c *ClientAuth) ClearNotification(ctx context.Context) error {
	path := "/notifications"

	return c.doRequest(ctx, http.MethodDelete, path, nil, http.NoBody, nil)
}

func (c *ClientAuth) doRequest(
	ctx context.Context, method, path string, query url.Values, body io.Reader, response fixable,
) error {
	u, err := url.JoinPath(c.c.baseURL, path)
	if err != nil {
		return fmt.Errorf("join path: %w", err)
	}
	if query != nil {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", "auth="+c.authData.AuthCookie)
	req.Header.Add("Cookie", "twoFactorAuth="+c.authData.TwoFACookie)

	resp, err := c.c.do(req, true)
	if err != nil {
		return fmt.Errorf("do: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if response == nil {
		return nil
	}

	err = json.NewDecoder(resp.Body).Decode(response)
	if err != nil {
		return fmt.Errorf("decode: %w", err)
	}

	response.fix()

	return nil
}
