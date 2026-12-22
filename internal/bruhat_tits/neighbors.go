
package bruhat_tits

import (
	"math/big"
)

// LatticeNeighbor represents an index-p sublattice of a parent lattice.
//
// Direction is a canonical projective-line label:
//   - 0 through p-1 represent finite points [1:t].
//   - p represents the point at infinity [0:1].
//
// The child lattice is an explicit finite-precision representative.
// Its precision may be lower than the parent's if normalization
// removes common powers of p.
type LatticeNeighbor struct {
	Direction uint64
	Lattice   Lattice
}

// IndexPSubLattice constructs the index-p sublattice associated
// with one point of P^1(F_p).
//
// For a finite direction t, the basis transformation is:
//
//     [ 1  0 ]
//     [ t  p ]
//
// For the point at infinity, it is:
//
//     [ p  0 ]
//     [ 0  1 ]
//
// The resulting basis is B*T, where B is the parent basis.
//
// Both transformations have determinant p. Consequently, when
// the determinant valuation is certifiable at the available
// precision, the resulting sublattice has index p.
//
// direction must be in [0, p].
func (l Lattice) IndexPSubLattice(
	direction uint64,
) (Lattice, error) {
	if !l.Verify() {
		return Lattice{}, ErrInvalidLattice
	}

	if direction > l.Prime {
		return Lattice{}, ErrInvalidEdgeLabel
	}

	modulus, err := pAdicModulus(l.Prime, l.Precision)
	if err != nil {
		return Lattice{}, err
	}

	var a, b, c, d uint64

	if direction == l.Prime {
		// Point at infinity:
		//
		// B * [ p  0 ]
		//     [ 0  1 ]
		a = mulModUint64(l.A, l.Prime, modulus)
		b = l.B
		c = mulModUint64(l.C, l.Prime, modulus)
		d = l.D
	} else {
		// Finite point [1:direction]:
		//
		// B * [ 1  0     ]
		//     [ t  p     ]
		a = addModUint64(
			l.A,
			mulModUint64(l.B, direction, modulus),
			modulus,
		)

		b = mulModUint64(l.B, l.Prime, modulus)

		c = addModUint64(
			l.C,
			mulModUint64(l.D, direction, modulus),
			modulus,
		)

		d = mulModUint64(l.D, l.Prime, modulus)
	}

	child, err := NewLattice(
		l.Prime,
		l.Precision,
		a,
		b,
		c,
		d,
	)
	if err != nil {
		return Lattice{}, err
	}

	// NewLattice transfers common powers of p into its Scale.
	// Preserve the scale already carried by the parent.
	scale := new(big.Int).Add(
		big.NewInt(l.Scale),
		big.NewInt(child.Scale),
	)

	if !scale.IsInt64() {
		return Lattice{}, ErrLatticeOverflow
	}

	child.Scale = scale.Int64()

	return child, nil
}

// IndexPNeighbors constructs all p+1 index-p sublattices.
//
// This method is convenient for small primes and tests.
// For large primes, use IndexPSubLattice to construct directions
// individually without allocating a p+1 element slice.
//
// A direction can fail with ErrInsufficientPrec if the supplied
// precision cannot certify that the transformed basis has
// nonzero determinant.
func (l Lattice) IndexPNeighbors() ([]LatticeNeighbor, error) {
	if !l.Verify() {
		return nil, ErrInvalidLattice
	}

	// Ensure p+1 can be represented as an int before allocation.
	maxInt := uint64(^uint(0) >> 1)

	if l.Prime >= maxInt {
		return nil, ErrInvalidChildCount
	}

	neighbors := make(
		[]LatticeNeighbor,
		0,
		int(l.Prime+1),
	)

	for direction := uint64(0); direction <= l.Prime; direction++ {
		child, err := l.IndexPSubLattice(direction)
		if err != nil {
			return nil, err
		}

		neighbors = append(neighbors, LatticeNeighbor{
			Direction: direction,
			Lattice:   child,
		})
	}

	return neighbors, nil
}

func mulModUint64(a, b, modulus uint64) uint64 {
	if modulus == 0 {
		return 0
	}

	result := new(big.Int).Mul(
		new(big.Int).SetUint64(a),
		new(big.Int).SetUint64(b),
	)

	result.Mod(result, new(big.Int).SetUint64(modulus))

	return result.Uint64()
}

func addModUint64(a, b, modulus uint64) uint64 {
	if modulus == 0 {
		return 0
	}

	result := new(big.Int).Add(
		new(big.Int).SetUint64(a),
		new(big.Int).SetUint64(b),
	)

	result.Mod(result, new(big.Int).SetUint64(modulus))

	return result.Uint64()
}
