
package lps

import (
	"fmt"

	"isokey-math/internal/algebra"
)

func integerSqrt(n uint64) uint64 {
	if n < 2 {
		return n
	}

	x := n/2 + 1
	y := (x + n/x) / 2

	for y < x {
		x = y
		y = (x + n/x) / 2
	}
	return x
}

func exactSquareRoot(n uint64) (uint64, bool) {
	if n == 0 {
		return 0, true
	}

	r := integerSqrt(n)
	return r, r == n/r && n%r == 0
}

func signedValues(v uint64) []int64 {
	if v == 0 {
		return []int64{0}
	}
	return []int64{int64(v), -int64(v)}
}

// LPSGenerators constructs the canonical p+1 Hamilton quaternion
// generators for a prime p congruent to 1 modulo 4.
//
// Each generator has:
//   - norm p
//   - positive odd scalar coordinate
//   - three even remaining coordinates
//
// The output is closed under quaternion conjugation.
func LPSGenerators(p uint64) ([]algebra.Quaternion, error) {
	if !algebra.IsPrime(p) || p%4 != 1 {
		return nil, fmt.Errorf(
			"p must be prime and congruent to 1 modulo 4",
		)
	}

	if p > uint64(1<<63-1) {
		return nil, fmt.Errorf(
			"p exceeds supported int64 quaternion range",
		)
	}

	var generators []algebra.Quaternion
	limit := integerSqrt(p)

	for x0 := uint64(1); x0 <= limit; x0 += 2 {
		remaining0 := p - x0*x0
		limit1 := integerSqrt(remaining0)

		for x1 := uint64(0); x1 <= limit1; x1 += 2 {
			remaining1 := remaining0 - x1*x1
			limit2 := integerSqrt(remaining1)

			for x2 := uint64(0); x2 <= limit2; x2 += 2 {
				remaining2 := remaining1 - x2*x2

				x3, ok := exactSquareRoot(remaining2)
				if !ok || x3%2 != 0 {
					continue
				}

				for _, b := range signedValues(x1) {
					for _, c := range signedValues(x2) {
						for _, d := range signedValues(x3) {
							generators = append(
								generators,
								algebra.Quaternion{
									A: int64(x0),
									B: b,
									C: c,
									D: d,
								},
							)
						}
					}
				}
			}
		}
	}

	if uint64(len(generators)) != p+1 {
		return nil, fmt.Errorf(
			"generator count mismatch: got %d, expected %d",
			len(generators),
			p+1,
		)
	}

	for _, g := range generators {
		if g.Norm().Uint64() != p {
			return nil, fmt.Errorf(
				"invalid generator norm: %+v",
				g,
			)
		}
	}

	return generators, nil
}
