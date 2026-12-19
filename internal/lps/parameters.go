
package lps

import (
	"fmt"

	"isokey-math/internal/algebra"
)

type Parameters struct {
	TreePrime      uint64
	ReductionPrime uint64
	Legendre       int
}

func NewParameters(p, q uint64) (Parameters, error) {
	if p == q {
		return Parameters{}, fmt.Errorf(
			"tree prime and reduction prime must differ",
		)
	}

	if !algebra.IsPrime(p) || p%4 != 1 {
		return Parameters{}, fmt.Errorf(
			"tree prime must be prime and congruent to 1 modulo 4",
		)
	}

	if !algebra.IsPrime(q) || q%4 != 1 {
		return Parameters{}, fmt.Errorf(
			"reduction prime must be prime and congruent to 1 modulo 4",
		)
	}

	field, err := algebra.NewField(q)
	if err != nil {
		return Parameters{}, err
	}

	legendre, err := field.LegendreSymbol(p)
	if err != nil {
		return Parameters{}, err
	}

	return Parameters{
		TreePrime:      p,
		ReductionPrime: q,
		Legendre:       legendre,
	}, nil
}

// IsBipartiteCase reports whether (p/q) = -1.
func (p Parameters) IsBipartiteCase() bool {
	return p.Legendre == -1
}

// ProjectiveGroup returns the expected finite projective group
// associated with this LPS parameter pair.
//
// (p/q) = +1: PSL2(F_q)
// (p/q) = -1: PGL2(F_q)
//
// This classifies the expected group. It does not prove that
// the selected generators span the entire group.
func (p Parameters) ProjectiveGroup() string {
	if p.Legendre == 1 {
		return "PSL2"
	}
	return "PGL2"
}
