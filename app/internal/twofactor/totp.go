package twofactor

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"

	"rsc.io/qr"
)

const (
	period = 30
	issuer = "Fynance"
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// Code is the RFC 6238 code that authenticator apps show at that moment.
func Code(secret string, at time.Time) (string, error) {
	key, err := encoding.DecodeString(secret)
	if err != nil {
		return "", err
	}
	return codeAt(key, at.Unix()/period), nil
}

func codeAt(key []byte, step int64) string {
	mac := hmac.New(sha1.New, key)
	binary.Write(mac, binary.BigEndian, step)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	number := binary.BigEndian.Uint32(sum[offset:]) & 0x7fffffff
	return fmt.Sprintf("%06d", number%1_000_000)
}

// matchingStep accepts one step before and after, for phones whose clock is slightly off.
func matchingStep(secret, code string, at time.Time) (int64, bool) {
	key, err := encoding.DecodeString(secret)
	if err != nil {
		return 0, false
	}
	now := at.Unix() / period
	for step := now - 1; step <= now+1; step++ {
		if subtle.ConstantTimeCompare([]byte(codeAt(key, step)), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

// Link opens an authenticator app on the same phone, and is what the QR code holds.
func Link(email, secret string) string {
	return "otpauth://totp/" + url.PathEscape(issuer+":"+email) + "?secret=" + secret + "&issuer=" + issuer
}

type Image struct {
	Size int    `json:"size"`
	Path string `json:"path"`
}

// QR draws text as an SVG path with one unit per module.
func QR(text string) (Image, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return Image{}, err
	}
	var path strings.Builder
	for y := range code.Size {
		for x := range code.Size {
			if code.Black(x, y) {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x, y)
			}
		}
	}
	return Image{Size: code.Size, Path: path.String()}, nil
}
