package contributions

import (
	"cmp"
	"slices"
	"strconv"

	"go.laravel.com/numeric"
)

// split divides total by weight to the cent. Leftover cents go to the largest remainders, then to the first members.
func split(total numeric.Decimal, weights []int64) ([]numeric.Decimal, error) {
	cents, err := strconv.ParseInt(total.Mul(numeric.FromInt(100)).Round(0).String(), 10, 64)
	if err != nil {
		return nil, err
	}
	var sum int64
	for _, w := range weights {
		sum += w
	}
	shares, order := make([]int64, len(weights)), make([]int, len(weights))
	left := cents
	for i, w := range weights {
		shares[i], order[i] = cents*w/sum, i
		left -= shares[i]
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(cents*weights[b]%sum, cents*weights[a]%sum) })
	for _, i := range order[:left] {
		shares[i]++
	}
	out := make([]numeric.Decimal, len(shares))
	for i, c := range shares {
		out[i] = numeric.New(c, 2)
	}
	return out, nil
}
