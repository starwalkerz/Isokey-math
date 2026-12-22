
package bruhat_tits

import (
	"errors"
	"math/big"
)

// CompareHomothety determines whether two finite-precision lattice
// representatives define the same Bruhat-Tits vertex.
//
// The comparison accounts for the fact that multiplying either
// lattice by a power of p does not change its homothety class.
//
// true, nil:
//   Homothety is established for every p-adic lift compatible
//   with the represented finite-precision data.
//
// false, nil:
//   Non-homothety is established at the available precision.
//
// false, ErrInsufficientPrec:
//   The available precision cannot decide the comparison.
//
// This method does not claim exact equality of unknown Q_p lifts.
// It establishes homothety only under the documented
// finite-precision representation model.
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

	// Use only the precision shared by both representatives.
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
	// All entries are reduced modulo p^precision.
	negMod := func(value uint64) uint64 {
		if value == 0 {
			return 0
		}
		return modulus - value
	}

	adjugate := [4]uint64{
		other.D,
		negMod(other.B),
		negMod(other.C),
		other.A,
	}

	// C = adj(B2) * B1.
	//
	// This avoids division by det(B2), which may not be a
	// p-adic unit.
	basis := [4]uint64{
		l.A,
		l.B,
		l.C,
		l.D,
	}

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

	// Every entry is zero modulo the shared precision.
	// Their actual valuations cannot be determined.
	if minValuation == precision {
		return false, ErrInsufficientPrec
	}

	// Determine the exact certified valuations of the two
	// determinants using each lattice's own precision.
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

	// det(adj(B2) * B1) = det(B2) * det(B1).
	//
	// Therefore:
	//
	// v_p(det(C)) = v1 + v2.
	//
	// Use big.Int to avoid overflow.
	determinantValuation := new(big.Int).Add(
		new(big.Int).SetUint64(v1),
		new(big.Int).SetUint64(v2),
	)

	// Homothety requires:
	//
	// v_p(det(C)) = 2 * min_ij(v_p(C_ij)).
	//
	// If this fails, the relative basis transformation
	// cannot be a scalar times an integral unimodular matrix.
	expectedValuation := new(big.Int).Mul(
		new(big.Int).SetUint64(minValuation),
		big.NewInt(2),
	)

	if determinantValuation.Cmp(expectedValuation) != 0 {
		return false, nil
	}

	return true, nil
}

// Ensure the public precision error remains compatible with
// errors.Is checks throughout the package.
var _ = errors.Is
