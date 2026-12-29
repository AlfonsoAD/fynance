// Package push sends notifications to the browsers and phones where a person turned them on.
package push

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
)

const maxDevices = 10

var ErrDevice = errors.New("push: this browser's address or keys are not valid")

// Services that browsers use. The address comes from the browser, so anything else could aim the server at a private host.
var services = []string{"fcm.googleapis.com", "push.services.mozilla.com", "push.apple.com", "notify.windows.com"}

type Device struct {
	Endpoint string
	P256dh   string
	Auth     string
}

func (d Device) valid() bool {
	u, err := url.Parse(d.Endpoint)
	if err != nil || u.Scheme != "https" || u.Port() != "" || u.User != nil || len(d.Endpoint) > 2000 {
		return false
	}
	known := slices.ContainsFunc(services, func(s string) bool { return u.Host == s || strings.HasSuffix(u.Host, "."+s) })
	key, err := base64.RawURLEncoding.DecodeString(d.P256dh)
	if err != nil || !known {
		return false
	}
	_, err = ecdh.P256().NewPublicKey(key)
	auth, authErr := base64.RawURLEncoding.DecodeString(d.Auth)
	return err == nil && authErr == nil && len(auth) == 16
}

// Save links the browser to whoever is signed in there now, even if it belonged to someone else before.
func Save(ctx context.Context, user int64, d Device) error {
	if !d.valid() {
		return ErrDevice
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `insert into push_devices (user_id, endpoint, p256dh, auth) values (?, ?, ?, ?)
			on conflict (endpoint) do update set user_id = excluded.user_id, p256dh = excluded.p256dh, auth = excluded.auth, created_at = now()`,
			user, d.Endpoint, d.P256dh, d.Auth); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `delete from push_devices where id in
			(select id from push_devices where user_id = ? order by created_at desc, id desc offset ?)`, user, maxDevices)
		return err
	})
}

func Forget(ctx context.Context, user int64, endpoint string) error {
	_, err := db.Exec(ctx, `delete from push_devices where user_id = ? and endpoint = ?`, user, endpoint)
	return err
}

// ForgetAll goes with every change that signs out the person's other devices.
func ForgetAll(ctx context.Context, user int64) error {
	_, err := db.Exec(ctx, `delete from push_devices where user_id = ?`, user)
	return err
}

// Message shows on locked screens, so it never carries amounts.
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}

type Sender struct {
	public, private, subject string
	client                   *httpclient.Client
}

func NewSender(public, private, subject string) *Sender {
	return &Sender{public: public, private: private, subject: subject,
		client: httpclient.Timeout(10 * time.Second).RedactURL().
			CheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse })}
}

func (s *Sender) Enabled() bool     { return s.public != "" && s.private != "" }
func (s *Sender) PublicKey() string { return s.public }

// Send reports whether at least one device took the message, and forgets the browsers that no longer exist.
func (s *Sender) Send(ctx context.Context, user int64, m Message) (bool, error) {
	if !s.Enabled() {
		return false, nil
	}
	payload, err := json.Marshal(m)
	if err != nil {
		return false, err
	}
	devices, err := db.Select[Device](ctx, `select endpoint, p256dh, auth from push_devices where user_id = ?`, user)
	if err != nil {
		return false, err
	}
	delivered := false
	for _, d := range devices {
		status, err := s.deliver(ctx, payload, d)
		switch {
		case err != nil:
			slog.WarnContext(ctx, "push service unreachable", "error", err)
		case status == http.StatusNotFound || status == http.StatusGone:
			if err := Forget(ctx, user, d.Endpoint); err != nil {
				return delivered, err
			}
		case status >= 300:
			slog.WarnContext(ctx, "push service refused a message", "status", status)
		default:
			delivered = true
		}
	}
	return delivered, nil
}

func (s *Sender) deliver(ctx context.Context, payload []byte, d Device) (int, error) {
	res, err := webpush.SendNotificationWithContext(ctx, payload,
		&webpush.Subscription{Endpoint: d.Endpoint, Keys: webpush.Keys{Auth: d.Auth, P256dh: d.P256dh}},
		&webpush.Options{HTTPClient: transport{s.client}, Subscriber: s.subject, VAPIDPublicKey: s.public, VAPIDPrivateKey: s.private,
			TTL: int((12 * time.Hour).Seconds())})
	if err != nil {
		return 0, err
	}
	return res.StatusCode, nil
}

// transport sends through the app's HTTP client, which tests can fake.
type transport struct{ client *httpclient.Client }

func (t transport) Do(req *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{}
	for name := range req.Header {
		headers[name] = req.Header.Get(name)
	}
	res, err := t.client.Headers(headers).Body(body, req.Header.Get("Content-Type")).Post(req.Context(), req.URL.String())
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: res.Status, Body: http.NoBody}, nil
}
