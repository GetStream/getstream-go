package getstream

import (
	"bytes"
	"crypto"
	"crypto/hmac"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// DefaultBaseURL is the default base URL for the stream chat api.
	// It works like CDN style and connects you to the closest production server.
	// By default, there is no real reason to change it. Use it only if you know what you are doing.
	DefaultBaseURL = "https://chat.stream-io-api.com"

	// defaultRequestTimeout is the default per-request timeout (was 6s prior to v4.2.0).
	defaultRequestTimeout = 30 * time.Second
	// defaultMaxConnsPerHost caps concurrent TCP connections per host and sizes the idle pool; extra requests wait for a free connection.
	defaultMaxConnsPerHost = 100
	// defaultIdleTimeout sits below the typical 60s LB idle timeout with a 5s safety margin.
	defaultIdleTimeout = 55 * time.Second
	// defaultConnectTimeout caps TCP + TLS handshake duration.
	defaultConnectTimeout = 10 * time.Second

	// DefaultMaxResponseBodyBytes is the default cap on an API response body
	// (64 MiB, after transparent gzip decompression). It is far above any
	// legitimate API response and only exists so a misbehaving or malicious
	// endpoint can't make the client buffer an unbounded body in memory.
	// Override with WithMaxResponseBodyBytes.
	DefaultMaxResponseBodyBytes int64 = 64 << 20
)

func PtrTo[T any](v T) *T {
	return &v
}

type HttpClient interface {
	Do(r *http.Request) (*http.Response, error)
}

type Client struct {
	apiKey             string
	apiSecret          []byte
	authToken          string
	baseUrl            string
	defaultTimeout     time.Duration
	maxConnsPerHost    int
	idleTimeout        time.Duration
	connectTimeout     time.Duration
	httpClient         HttpClient
	httpClientFromUser bool // true iff WithHTTPClient was used; gates transport build
	logger             Logger
	logBodies          bool // true iff WithLogBodies(true) was used; gates body fields on DEBUG events
	retry              RetryConfig
	// maxResponseBodyBytes caps how much of a response body is read; <= 0
	// means DefaultMaxResponseBodyBytes.
	maxResponseBodyBytes int64
}

func (c *Client) HttpClient() HttpClient {
	return c.httpClient
}

func (c *Client) Logger() Logger {
	return c.logger
}

func (c *Client) ApiKey() string {
	return c.apiKey
}

func (c *Client) BaseUrl() string {
	return c.baseUrl
}

func (c *Client) DefaultTimeout() time.Duration {
	return c.defaultTimeout
}

func (c *Client) MaxConnsPerHost() int {
	return c.maxConnsPerHost
}

func (c *Client) IdleTimeout() time.Duration {
	return c.idleTimeout
}

func (c *Client) ConnectTimeout() time.Duration {
	return c.connectTimeout
}

// MaxResponseBodyBytes returns the cap on an API response body, see
// WithMaxResponseBodyBytes.
func (c *Client) MaxResponseBodyBytes() int64 {
	if c.maxResponseBodyBytes <= 0 {
		return DefaultMaxResponseBodyBytes
	}
	return c.maxResponseBodyBytes
}

type ClientOption func(c *Client)

func WithHTTPClient(httpClient HttpClient) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
		c.httpClientFromUser = true
	}
}

// WithTimeout sets a custom timeout for all API requests
func WithTimeout(t time.Duration) ClientOption {
	return func(c *Client) {
		c.defaultTimeout = t
	}
}

// WithMaxConnsPerHost caps concurrent TCP connections per host, which is also the number of idle connections kept for reuse. Default: 100.
// Ignored when WithHTTPClient is set.
func WithMaxConnsPerHost(n int) ClientOption {
	return func(c *Client) {
		c.maxConnsPerHost = n
	}
}

// WithIdleTimeout sets how long an idle connection lingers before being closed.
// Default: 55s (sits 5s below the typical 60s LB idle timeout). Ignored when WithHTTPClient is set.
func WithIdleTimeout(d time.Duration) ClientOption {
	return func(c *Client) {
		c.idleTimeout = d
	}
}

// WithConnectTimeout caps TCP+TLS handshake duration. Default: 10s. Ignored when WithHTTPClient is set.
func WithConnectTimeout(d time.Duration) ClientOption {
	return func(c *Client) {
		c.connectTimeout = d
	}
}

// WithRequestTimeout sets the default per-request timeout. Default: 30s.
// Callers can still override per-call via context.WithTimeout. Ignored when WithHTTPClient is set.
func WithRequestTimeout(d time.Duration) ClientOption {
	return func(c *Client) {
		c.defaultTimeout = d
	}
}

// WithBaseUrl sets the base URL for the client.
func WithBaseUrl(baseURL string) ClientOption {
	return func(c *Client) {
		c.baseUrl = baseURL
	}
}

// WithLogger sets a custom logger for the client.
func WithLogger(logger Logger) ClientOption {
	return func(c *Client) {
		c.logger = logger
	}
}

// WithMaxResponseBodyBytes caps how many bytes of an API response body the
// client reads (DefaultMaxResponseBodyBytes, 64 MiB, by default). A response
// over the cap fails with an error matching ErrResponseTooLarge instead of
// being buffered or silently truncated. n <= 0 keeps the default.
func WithMaxResponseBodyBytes(n int64) ClientOption {
	return func(c *Client) {
		c.maxResponseBodyBytes = n
	}
}

// WithLogBodies opts in to logging request/response bodies on the DEBUG
// events. Known-secret body keys are still redacted. Off by default.
func WithLogBodies(enabled bool) ClientOption {
	return func(c *Client) {
		c.logBodies = enabled
	}
}

// WithAuthToken sets the auth token for the client.
func WithAuthToken(authToken string) ClientOption {
	return func(c *Client) {
		c.authToken = authToken
	}
}

type tokenOptions struct {
	claims     *Claims
	expiration *time.Duration
}

type TokenOption func(*tokenOptions)

// WithExpiration sets the token lifetime: the token gets an "exp" claim of
// "iat" plus d, in whole seconds. Without WithExpiration the token has no
// "exp" claim and does not expire.
//
// d must be positive. CreateToken returns an error for zero or a negative
// duration (for example time.Until of a deadline that has passed) instead of
// minting a token that never expires. A lifetime under one second rounds up
// to one second, the smallest lifetime "exp" can express; longer lifetimes
// are truncated to whole seconds.
func WithExpiration(d time.Duration) TokenOption {
	return func(t *tokenOptions) {
		t.expiration = &d
	}
}

// normalizeExpiration validates an explicitly requested token lifetime so it
// always yields an "exp" claim: it rejects zero and negative durations and
// rounds a sub-second lifetime up to one second. A nil expiration stays nil
// (no "exp" claim).
func normalizeExpiration(expiration *time.Duration) (*time.Duration, error) {
	if expiration == nil {
		return nil, nil
	}
	if *expiration <= 0 {
		return nil, fmt.Errorf("token expiration must be positive, got %s; omit WithExpiration for a token without exp", *expiration)
	}
	if *expiration < time.Second {
		oneSecond := time.Second
		return &oneSecond, nil
	}
	return expiration, nil
}

func WithClaims(claims Claims) TokenOption {
	return func(t *tokenOptions) {
		t.claims = &claims
	}
}

const (
	EnvStreamApiKey      = "STREAM_API_KEY"
	EnvStreamApiSecret   = "STREAM_API_SECRET"
	EnvStreamBaseUrl     = "STREAM_BASE_URL"
	EnvStreamHttpTimeout = "STREAM_HTTP_TIMEOUT"
)

func newClientFromEnvVars(options ...ClientOption) (*Client, error) {
	apiKey := os.Getenv(EnvStreamApiKey)
	if apiKey == "" {
		return nil, errors.New(EnvStreamApiKey + " is empty")
	}
	apiSecret := os.Getenv(EnvStreamApiSecret)
	if apiSecret == "" {
		return nil, errors.New(EnvStreamApiSecret + " is empty")
	}
	return newClient(apiKey, apiSecret, options...)
}

// buildDefaultHTTPClient constructs the SDK's default *http.Client with the spec-mandated transport tuning.
// It clones http.DefaultTransport so any runtime-provided ProxyFromEnvironment, ALPN, etc. defaults are preserved.
func buildDefaultHTTPClient(requestTimeout time.Duration, maxConnsPerHost int, idleTimeout, connectTimeout time.Duration) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxConnsPerHost = maxConnsPerHost
	transport.MaxIdleConnsPerHost = maxConnsPerHost
	transport.MaxIdleConns = 0 // DefaultTransport's global 100 would otherwise cap the per-host idle pool
	transport.IdleConnTimeout = idleTimeout
	transport.DialContext = (&net.Dialer{
		Timeout:   connectTimeout,
		KeepAlive: 30 * time.Second, // OS-level TCP keep-alive; unrelated to HTTP keep-alive
	}).DialContext
	transport.DisableKeepAlives = false // keep-alive stays on; never emit Connection: close

	return &http.Client{
		Timeout:   requestTimeout,
		Transport: transport,
	}
}

func newClient(apiKey, apiSecret string, options ...ClientOption) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("API key is empty")
	}

	if apiSecret == "" {
		return nil, errors.New("API secret is empty")
	}

	baseURL := DefaultBaseURL
	if baseURLEnv := os.Getenv(EnvStreamBaseUrl); strings.HasPrefix(baseURLEnv, "http") {
		baseURL = baseURLEnv
	}

	client := &Client{
		apiKey:          apiKey,
		apiSecret:       []byte(apiSecret),
		baseUrl:         baseURL,
		defaultTimeout:  defaultRequestTimeout,
		maxConnsPerHost: defaultMaxConnsPerHost,
		idleTimeout:     defaultIdleTimeout,
		connectTimeout:  defaultConnectTimeout,
	}

	if timeoutEnv := os.Getenv(EnvStreamHttpTimeout); timeoutEnv != "" {
		i, err := strconv.Atoi(timeoutEnv)
		if err != nil {
			return nil, fmt.Errorf("cannot convert "+EnvStreamHttpTimeout+" into a valid timeout %w", err)
		}
		client.defaultTimeout = time.Duration(i) * time.Second
	}

	for _, fn := range options {
		fn(client)
	}

	// Set default logger if not provided
	if client.logger == nil {
		client.logger = DefaultLoggerInstance
	}

	if client.httpClient == nil {
		client.httpClient = buildDefaultHTTPClient(
			client.defaultTimeout,
			client.maxConnsPerHost,
			client.idleTimeout,
			client.connectTimeout,
		)
	}

	if client.authToken == "" {
		token, err := client.createTokenWithClaims(jwt.MapClaims{"server": true})
		if err != nil {
			return nil, err
		}
		client.authToken = token
	}

	client.logger.Info(
		"client.initialized stream.sdk.name=getstream-go stream.sdk.version=%s stream.client.max_conns_per_host=%d stream.client.idle_timeout_seconds=%d stream.client.connect_timeout_seconds=%d stream.client.request_timeout_seconds=%d stream.client.gzip_enabled=%t stream.client.user_http_client=%t stream.client.log_bodies=%t",
		versionName, client.maxConnsPerHost, int(client.idleTimeout.Seconds()), int(client.connectTimeout.Seconds()), int(client.defaultTimeout.Seconds()), true, client.httpClientFromUser, client.logBodies,
	)
	if client.logBodies {
		client.logger.Warn("HTTP request/response bodies will be logged. Auth headers and known-secret fields are still redacted, but other sensitive data (messages, PII) may appear in logs. Disable for production.")
	}

	return client, nil
}

// Claims contains optional parameters for token creation.
type Claims struct {
	Role        string   // Role assigned to the user
	ChannelCIDs []string // Channel IDs the user has access to
	CallCIDs    []string // Call IDs the user has access to
	// CustomClaims are additional claims added to the token. They cannot
	// override the user ID. Role, ChannelCIDs, CallCIDs and WithExpiration take
	// precedence over custom claims of the same name.
	CustomClaims map[string]interface{}
}

// userTokenClaims are the claims of a user token. They marshal with the custom
// claims first, then iat and exp, and user_id last.
type userTokenClaims struct {
	jwt.MapClaims
}

func (c userTokenClaims) MarshalJSON() ([]byte, error) {
	keys := make([]string, 0, len(c.MapClaims))
	for key := range c.MapClaims {
		if key != "iat" && key != "exp" && key != "user_id" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range []string{"iat", "exp", "user_id"} {
		if _, ok := c.MapClaims[key]; ok {
			keys = append(keys, key)
		}
	}

	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, key := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		name, err := json.Marshal(key)
		if err != nil {
			return nil, err
		}
		value, err := json.Marshal(c.MapClaims[key])
		if err != nil {
			return nil, err
		}
		buf.Write(name)
		buf.WriteByte(':')
		buf.Write(value)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

func (c *Client) createToken(userID string, claims *Claims, expiration *time.Duration) (string, error) {
	if userID == "" {
		return "", errors.New("user ID is required")
	}
	expiration, err := normalizeExpiration(expiration)
	if err != nil {
		return "", err
	}

	now := time.Now().Unix()
	jwtClaims := jwt.MapClaims{}

	if claims != nil {
		for key, value := range claims.CustomClaims {
			jwtClaims[key] = value
		}

		if claims.Role != "" {
			jwtClaims["role"] = claims.Role
		}

		if len(claims.ChannelCIDs) > 0 {
			jwtClaims["channel_cids"] = claims.ChannelCIDs
		}

		if len(claims.CallCIDs) > 0 {
			jwtClaims["call_cids"] = claims.CallCIDs
		}
	}

	if _, ok := jwtClaims["iat"]; !ok {
		jwtClaims["iat"] = now
	}
	if expiration != nil && *expiration > 0 {
		jwtClaims["exp"] = now + int64(expiration.Seconds())
	}
	jwtClaims["user_id"] = userID

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, userTokenClaims{jwtClaims})
	return token.SignedString(c.apiSecret)
}

func (c *Client) createCallToken(userID string, claims *Claims, expiration *time.Duration) (string, error) {
	if userID == "" {
		return "", errors.New("user ID is required")
	}

	// Ensure that CallCIDs are included for call tokens
	if claims == nil {
		claims = &Claims{}
	}
	if len(claims.CallCIDs) == 0 {
		return "", errors.New("call_cids are required for call tokens")
	}

	return c.createToken(userID, claims, expiration)
}

// createToken signs the JWT with the provided claims.
//
// Parameters:
// - claims (jwt.MapClaims): The claims to include in the token.
//
// Returns:
// - (string): The signed JWT token.
// - (error): An error object if signing fails.
func (c *Client) createTokenWithClaims(claims jwt.MapClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(c.apiSecret)
}

// VerifyWebhook validates if hmac signature is correct for message body.
func (c *Client) VerifyWebhook(body, signature []byte) (valid bool) {
	mac := hmac.New(crypto.SHA256.New, c.apiSecret)
	_, _ = mac.Write(body)

	expectedMAC := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal(signature, []byte(expectedMAC))
}
