package contributions

import (
	"fmt"
	"testing"

	"go.laravel.com/numeric"
)

func TestSplitKeepsEveryCent(t *testing.T) {
	for _, c := range []struct {
		total   string
		weights []int64
		want    string
	}{
		{"100", []int64{1, 1, 1}, "[33.34 33.33 33.33]"},
		{"0.05", []int64{1, 1, 1}, "[0.02 0.02 0.01]"},
		{"2400", []int64{50, 30, 20}, "[1200.00 720.00 480.00]"},
		{"10.01", []int64{1, 3}, "[2.50 7.51]"},
		{"999999999.99", []int64{1000, 1}, "[999000998.99 999001.00]"},
	} {
		got, err := split(numeric.MustParse(c.total), c.weights)
		if err != nil || fmt.Sprint(got) != c.want {
			t.Errorf("split(%s, %v) = %v, %v; want %s", c.total, c.weights, got, err, c.want)
		}
	}
}
