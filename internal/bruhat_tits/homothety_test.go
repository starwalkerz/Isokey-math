
package bruhat_tits

import "math/big"

// CompareHomothety determines whether two finite-precision lattice
// representatives define the same Bruhat-Tits vertex.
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
// Scalar powers of p carried by Scale do not affect the
// homothety class and therefore need not be compared separately.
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
	precision := minUint64(l.Precision, other.Precision)

	modulus, err := pAdicModulus(prime, precision)
	if err != nil {
		return false, err
	}

	negMod := func(value uint64) uint64 {
		value %= modulus
		if value == 0 {
			return 0
		}
		return modulus - value
	}

	// adj(B2) = [ D -B ]
	//           [-C  A ]
	adjugate := [4]uint64{
		other.D % modulus,
		negMod(other.B),
		negMod(other.C),
		other.A % modulus,
	}

	basis := [4]uint64{
		l.A,
		l.B,
		l.C,
		l.D,
	}

	// C = adj(B2) * B1.
	c := multiplyMatricesMod(
		adjugate,
		basis,
		modulus,
	)

	// Determine the minimum certified entry valuation.
	minValuation := precision

	for _, entry := range c {
		v := valuation(entry, prime, precision)
		if v < minValuation {
			minValuation = v
		}
	}

	if minValuation == precision {
		return false, ErrInsufficientPrec
	}

	// Determine determinant valuations at each lattice's
	// own available precision.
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

	// det(C) = det(B2) * det(B1).
	determinantValuation := new(big.Int).Add(
		new(big.Int).SetUint64(v1),
		new(big.Int).SetUint64(v2),
	)

	// Homothety criterion:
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
