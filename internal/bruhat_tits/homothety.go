
package bruhat_tits

import "math/big"

// CompareHomothety compares two finite-precision lattice
// representatives for homothety.
//
// true, nil:
//   Homothety is established by the represented valuation data.
//   The criterion is stable for all p-adic lifts compatible
//   with the supplied residues.
//
// false, nil:
//   Non-homothety is established by the represented valuation data.
//
// false, ErrInsufficientPrec:
//   The available precision cannot decide the comparison.
//
// The scalar powers stored in Scale are intentionally excluded.
// Multiplication by any nonzero power of p preserves a
// homothety class.
func (l Lattice) CompareHomothety(
	other Lattice,
) (bool, error) {
	if !l.Verify() || !other.Verify() {
		return false, ErrInvalidLattice
	}

	if l.Prime != other.Prime {
		return false, ErrInvalidPrime
	}

	prime := l.Prime

	// Only information available in both representatives
	// may be used for the relative basis calculation.
	precision := minUint64(
		l.Precision,
		other.Precision,
	)

	modulus, err := pAdicModulus(prime, precision)
	if err != nil {
		return false, err
	}

	// Calculate adj(B2):
	//
	//     [ D  -B ]
	//     [ -C  A ]
	//
	// All entries are reduced modulo the common modulus.
	negMod := func(value uint64) uint64 {
		value %= modulus

		if value == 0 {
			return 0
		}

		return modulus - value
	}

	adjugate := [4]uint64{
		other.D % modulus,
		negMod(other.B),
		negMod(other.C),
		other.A % modulus,
	}

	basis := [4]uint64{
		l.A % modulus,
		l.B % modulus,
		l.C % modulus,
		l.D % modulus,
	}

	// C = adj(B2) * B1.
	//
	// This avoids division by det(B2), which may not be
	// a p-adic unit.
	c := multiplyMatricesMod(
		adjugate,
		basis,
		modulus,
	)

	// Find the minimum certified valuation among C's entries.
	minValuation := precision

	for _, entry := range c {
		v := valuation(entry, prime, precision)

		if v < minValuation {
			minValuation = v
		}
	}

	// Every entry is zero modulo the common precision.
	// The minimum actual valuation is therefore unknown.
	if minValuation >= precision {
		return false, ErrInsufficientPrec
	}

	// Determine the determinant valuations using each
	// representative's own precision.
	det1, err := l.Determinant()
	if err != nil {
		return false, err
	}

	det2, err := other.Determinant()
	if err != nil {
		return false, err
	}

	v1 := valuation(det1, prime, l.Precision)
	v2 := valuation(det2, prime, other.Precision)

	// A determinant valuation reaching its precision limit
	// would be only a lower bound, not an exact valuation.
	if v1 >= l.Precision || v2 >= other.Precision {
		return false, ErrInsufficientPrec
	}

	// det(adj(B2) * B1) = det(B2) * det(B1).
	//
	// Use big.Int to avoid overflow in the valuation sum.
	determinantValuation := new(big.Int).Add(
		new(big.Int).SetUint64(v1),
		new(big.Int).SetUint64(v2),
	)

	// The relative transformation is a scalar times
	// an integral unimodular matrix precisely when:
	//
	// v_p(det(C)) = 2 * min_ij(v_p(C_ij)).
	expectedValuation := new(big.Int).Mul(
		new(big.Int).SetUint64(minValuation),
		big.NewInt(2),
	)

	if determinantValuation.Cmp(expectedValuation) != 0 {
		return false, nil
	}

	return true, nil
}
