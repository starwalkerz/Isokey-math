package lps

import (
	"fmt"

	"isokey-math/internal/algebra"
)

// IsPSL determines whether a projective matrix belongs to
// PSL(2, F_q).
//
// For odd q, a PGL(2, F_q) class belongs to PSL(2, F_q)
// precisely when its determinant is a nonzero quadratic
// residue. This property is invariant under projective
// scalar multiplication.
func (m ProjectiveMatrix) IsPSL(
	f algebra.Field,
) (bool, error) {
	if f.Modulus() <= 2 {
		return false, fmt.Errorf(
			"PSL membership requires an odd prime field",
		)
	}

	determinant := Matrix2{
		A: m.A,
		B: m.B,
		C: m.C,
		D: m.D,
	}.Det(f)

	if determinant == 0 {
		return false, fmt.Errorf(
			"projective matrix must be invertible",
		)
	}

	symbol, err := f.LegendreSymbol(determinant)
	if err != nil {
		return false, err
	}

	return symbol == 1, nil
}