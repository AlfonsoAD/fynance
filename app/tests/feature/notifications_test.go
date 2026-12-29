package feature_test

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/date"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/internal/calendar"
	"app/internal/push"
	"app/models"
	"app/services"
)

// browser is the receiving side: only its private key can read a notification.
type browser struct {
	t       *testing.T
	address string
	key     *ecdh.PrivateKey
	secret  []byte
}

func newBrowser(t *testing.T, name string) browser {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret := make([]byte, 16)
	rand.Read(secret)
	return browser{t: t, address: "https://fcm.googleapis.com/fcm/send/" + name, key: key, secret: secret}
}

func (b browser) form() url.Values {
	return url.Values{"endpoint": {b.address}, "p256dh": {base64.RawURLEncoding.EncodeToString(b.key.PublicKey().Bytes())},
		"auth": {base64.RawURLEncoding.EncodeToString(b.secret)}}
}

// read decrypts the RFC 8291 body: salt, record size, sender key, and one padded record.
func (b browser) read(body []byte) push.Message {
	b.t.Helper()
	check := func(err error) {
		b.t.Helper()
		if err != nil {
			b.t.Fatal(err)
		}
	}
	salt, sender, record := body[:16], body[21:86], body[86:]
	public, err := ecdh.P256().NewPublicKey(sender)
	check(err)
	shared, err := b.key.ECDH(public)
	check(err)
	ikm, err := hkdf.Key(sha256.New, shared, b.secret, "WebPush: info\x00"+string(b.key.PublicKey().Bytes())+string(sender), 32)
	check(err)
	key, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	check(err)
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	check(err)
	block, err := aes.NewCipher(key)
	check(err)
	gcm, err := cipher.NewGCM(block)
	check(err)
	plain, err := gcm.Open(nil, nonce, record, nil)
	check(err)
	var m push.Message
	check(json.Unmarshal([]byte(strings.TrimRight(string(plain), "\x00")[:strings.LastIndexByte(string(plain), 2)]), &m))
	return m
}

func withPush(t *testing.T, client *laraveltest.Client) *httpclienttest.Fake {
	t.Helper()
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).Push = push.NewSender(public, private, "https://fynance.example.test")
	return httpclienttest.New(client)
}

// at moves the clock to that local hour, some days from today.
func at(client *laraveltest.Client, days, hour int) {
	now := date.Now(client.Context())
	client.TravelTo(now.Add(time.Duration(days*24+hour-calendar.Hour(client.Context())) * time.Hour))
}

func tick(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if err := client.Tick("daily-reminders"); err != nil {
		t.Fatal(err)
	}
}

func turnOn(client *laraveltest.Client, user models.User, b browser) {
	client.ActingAs(&user).Post("/profile/devices", b.form()).AssertValid()
}

func TestDailySummary(t *testing.T) {
	h := newHousehold(t)
	sent := withPush(t, h.client)
	at(h.client, 1, 12)
	today := h.home.today()
	bob, alice := newBrowser(t, "bob"), newBrowser(t, "alice")
	turnOn(h.client, h.bob, bob)
	turnOn(h.client, h.alice, alice)
	h.home.as().Post(h.home.path+"/bills", h.home.bill("Luz", "731.25", "MXN", "once", today.AddDays(2))).AssertValid()
	h.purse.as().Post(h.purse.path+"/bills", h.purse.bill("Internet", "480", "MXN", "once", today.AddDays(1))).AssertValid()
	h.purse.as().Post(h.purse.path+"/bills", h.purse.bill("Seguro", "900", "MXN", "once", today.AddDays(4))).AssertValid()
	h.addChore(h.chore("Trastes", "fixed", h.bobID))

	tick(t, h.client)
	at(h.client, 1, 7)
	tick(t, h.client)
	sent.AssertNothingSent()

	at(h.client, 0, 8)
	tick(t, h.client)
	tick(t, h.client)
	sent.AssertSentCount(2)
	for _, req := range sent.Sent() {
		if !strings.HasPrefix(req.Header.Get("Authorization"), "vapid t=") {
			t.Error("the message is not signed")
		}
		if req.URL == alice.address {
			if m := alice.read(req.Body); m.Title != "Mañana vence: Luz" || m.Body != "" || m.URL != h.home.path+"/bills" {
				t.Errorf("Alice got %+v", m)
			}
			continue
		}
		if m := bob.read(req.Body); m.Title != "Hoy vence: Internet" || m.Body != "Mañana vence: Luz\nHoy te toca: Trastes" || m.URL != "/" {
			t.Errorf("Bob got %+v", m)
		}
	}
}

func TestSummaryRespectsChoices(t *testing.T) {
	h := newHousehold(t)
	sent := withPush(t, h.client)
	at(h.client, 1, 6)
	turnOn(h.client, h.bob, newBrowser(t, "bob"))
	h.addChore(h.chore("Trastes", "fixed", h.bobID))
	as := h.client.ActingAs(&h.bob)
	as.Put("/profile/notifications", url.Values{"payments": {"true"}, "chores": {"false"}, "swaps": {"false"}}).AssertValid()
	as.Get("/profile/notifications").AssertOK().AssertProp("settings.chores", false).AssertProp("settings.payments", true)
	at(h.client, 0, 9)
	tick(t, h.client)
	h.addChore(h.chore("Basura", "fixed", h.aliceID))
	for _, turn := range h.pending() {
		if turn.Name == "Basura" {
			h.client.ActingAs(&h.alice).Post(h.turn(turn)+"/assignment", url.Values{"member": {h.bobID.String()}}).AssertValid()
		}
	}
	sent.AssertNothingSent()
}

func TestSummaryTriesAgainAfterAFailure(t *testing.T) {
	h := newHousehold(t)
	down := true
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	services.From(h.client.Context()).Push = push.NewSender(public, private, "https://fynance.example.test")
	sent := httpclienttest.New(h.client).Respond("*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
		if down {
			return httpclienttest.Status(503)
		}
		return httpclienttest.Status(201)
	}))
	at(h.client, 1, 6)
	turnOn(h.client, h.bob, newBrowser(t, "bob"))
	h.addChore(h.chore("Trastes", "fixed", h.bobID))
	at(h.client, 0, 8)
	tick(t, h.client)
	down = false
	tick(t, h.client)
	tick(t, h.client)
	sent.AssertSentCount(2)
}

func TestAskingForASwapNotifiesOnlyThatPerson(t *testing.T) {
	h := newHousehold(t)
	sent := withPush(t, h.client)
	alice, bob := newBrowser(t, "alice"), newBrowser(t, "bob")
	turnOn(h.client, h.alice, alice)
	turnOn(h.client, h.bob, bob)
	h.addChore(h.chore("Trastes", "fixed", h.bobID))
	turn := h.pending()[0]
	ask := func() {
		h.client.ActingAs(&h.bob).Post(h.turn(turn)+"/assignment", url.Values{"member": {h.aliceID.String()}}).AssertValid()
	}
	ask()
	ask()
	sent.AssertSentCount(1)
	if m := alice.read(sent.Sent()[0].Body); m.Title != "Bob te pide tomar su turno" || m.Body != "Trastes" || m.URL != h.turn(turn) {
		t.Errorf("got %+v", m)
	}
}

func TestDevicesBelongToWhoeverIsSignedIn(t *testing.T) {
	h := newHousehold(t)
	shared := newBrowser(t, "shared")
	for _, address := range []string{"https://postgres.railway.internal/x", "https://fcm.googleapis.com.example.test/x",
		"https://evilfcm.googleapis.com/x", "http://fcm.googleapis.com/x", "https://fcm.googleapis.com:5432/x"} {
		form := shared.form()
		form.Set("endpoint", address)
		h.client.ActingAs(&h.bob).Post("/profile/devices", form).AssertInvalid("endpoint")
		h.client.AssertDatabaseCount("push_devices", 0)
	}
	turnOn(h.client, h.bob, shared)
	turnOn(h.client, h.alice, shared)
	h.client.AssertDatabaseCount("push_devices", 1)
	h.client.ActingAs(&h.bob).DeleteJSON("/profile/devices", map[string]string{"endpoint": shared.address})
	h.client.AssertDatabaseCount("push_devices", 1)

	client := h.client.NewBrowser()
	client.Post("/login", login(h.alice)).AssertRedirect("/")
	client.Post("/logout", url.Values{"endpoint": {shared.address}}).AssertRedirect("/login")
	h.client.AssertDatabaseCount("push_devices", 0)

	turnOn(h.client, h.alice, shared)
	h.client.ActingAs(&h.alice).Put("/profile/password", url.Values{"current": {password}, "password": {"another-synthetic-1"}}).AssertValid()
	h.client.AssertDatabaseCount("push_devices", 0)
}

func TestGoneDevicesAreForgotten(t *testing.T) {
	h := newHousehold(t)
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	services.From(h.client.Context()).Push = push.NewSender(public, private, "https://fynance.example.test")
	httpclienttest.New(h.client).Respond("*", httpclienttest.Status(410))
	turnOn(h.client, h.bob, newBrowser(t, "bob"))
	h.client.ActingAs(&h.bob).Post("/profile/notifications/test", nil).AssertInvalid("test")
	h.client.AssertDatabaseCount("push_devices", 0)
}
