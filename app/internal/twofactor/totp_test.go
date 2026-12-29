package twofactor

import (
	"testing"
	"time"
)

// The published RFC 6238 examples, cut to the six digits that phones show.
func TestCodesMatchTheStandard(t *testing.T) {
	secret := encoding.EncodeToString([]byte("12345678901234567890"))
	for at, want := range map[int64]string{
		59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037", 20000000000: "353130",
	} {
		if got, err := Code(secret, time.Unix(at, 0)); err != nil || got != want {
			t.Errorf("at %d: got %s (%v), want %s", at, got, err, want)
		}
	}
}

func TestCodesTolerateOneStep(t *testing.T) {
	secret := encoding.EncodeToString([]byte("12345678901234567890"))
	at := time.Unix(1234567890, 0)
	for shift, want := range map[time.Duration]bool{-60: false, -30: true, 0: true, 30: true, 60: false} {
		code, err := Code(secret, at.Add(shift*time.Second))
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := matchingStep(secret, code, at); ok != want {
			t.Errorf("%d seconds away: accepted %v, want %v", shift, ok, want)
		}
	}
}
