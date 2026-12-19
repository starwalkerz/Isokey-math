
package algebra

import (
	"errors"
	"fmt"
	"math/big"
)

var (
	ErrInvalidLattice    = errors.New("invalid rank-four lattice")
	ErrSingularLattice   = errors.New("lattice basis is not full rank")
	ErrNotAnOrder        = errors.New("lattice is not a quaternion order")
	ErrNotInLattice      = errors.New("element is not in the integral lattice")
	ErrInvalidOrderBasis = errors.New("invalid order basis")
	ErrInvalidAlgebra    = errors.New("invalid quaternion algebra")
	ErrInvalidHNF        = errors.New("failed to construct hermite normal form")
)

// IntegralLattice represents a rank-four Z-lattice in a rational
// quaternion algebra.
//
// Its basis vectors are stored as rows of an integer matrix:
//
//     M / Denominator
//
// This permits exact representation of fractional integral bases,
// including half-integral maximal-order bases.
//
// The matrix is maintained in canonical row Hermite normal form.
type IntegralLattice struct {
	denominator *big.Int
	basis       [4][4]*big.Int
}

// Order represents a quaternion order.
//
// An order is a full-rank integral lattice containing 1 and closed
// under quaternion multiplication.
//
// Algebra specifies the ambient quaternion algebra.
type Order struct {
	Algebra GeneralAlgebra
	Lattice IntegralLattice
}

// NewIntegralLattice constructs a rank-four integral lattice from
// four rational quaternion basis vectors.
//
// The resulting lattice is normalized using row Hermite normal form.
func NewIntegralLattice(
	basis [4]GeneralQuaternion,
) (IntegralLattice, error) {
	var lattice IntegralLattice

	denominator := big.NewInt(1)

	// Find the least common multiple of all coefficient denominators.
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			coefficient := ratOrZero(basis[i].C[j])
			d := coefficient.Denom()

			denominator = lcmInt(denominator, d)
		}
	}

	if denominator.Sign() <= 0 {
		return lattice, ErrInvalidLattice
	}

	var matrix [4][4]*big.Int

	// Convert the rational basis into an integer matrix.
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			coefficient := ratOrZero(basis[i].C[j])

			scale := new(big.Int).Quo(
				new(big.Int).Set(denominator),
				coefficient.Denom(),
			)

			matrix[i][j] = new(big.Int).Mul(
				coefficient.Num(),
				scale,
			)
		}
	}

	// Normalize the common integer scale without changing the lattice.
	gcd := new(big.Int).Set(denominator)

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			gcd.GCD(nil, nil, gcd, matrix[i][j])
		}
	}

	if gcd.Sign() > 0 && gcd.Cmp(big.NewInt(1)) > 0 {
		denominator.Quo(denominator, gcd)

		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				matrix[i][j].Quo(matrix[i][j], gcd)
			}
		}
	}

	hnf, err := rowHermiteNormalForm(matrix)
	if err != nil {
		return lattice, err
	}

	lattice.denominator = new(big.Int).Set(denominator)
	lattice.basis = hnf

	return lattice, nil
}

// NewOrder constructs and validates a quaternion order.
//
// Validation requires:
//
//   - A full-rank integral lattice.
//   - The multiplicative identity belongs to the lattice.
//   - Every product of basis elements belongs to the lattice.
//
// Since multiplication is bilinear, checking the basis products
// establishes closure for the entire Z-lattice.
func NewOrder(
	algebra GeneralAlgebra,
	basis [4]GeneralQuaternion,
) (Order, error) {
	var order Order

	// GeneralAlgebra stores its parameters as big.Int values,
	// not pointers. The zero-value algebra is rejected by these
	// positivity checks.
	if algebra.a.Sign() <= 0 ||
		algebra.b.Sign() <= 0 {
		return order, ErrInvalidAlgebra
	}

	lattice, err := NewIntegralLattice(basis)
	if err != nil {
		return order, err
	}

	order = Order{
		Algebra: algebra,
		Lattice: lattice,
	}

	// Every quaternion order contains the identity.
	if err := lattice.Contains(algebra.One()); err != nil {
		return Order{}, fmt.Errorf(
			"%w: identity is not contained",
			ErrNotAnOrder,
		)
	}

	elements := lattice.Basis()

	// Verify closure under multiplication.
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			product := algebra.Mul(elements[i], elements[j])

			if err := lattice.Contains(product); err != nil {
				return Order{}, fmt.Errorf(
					"%w: basis product (%d,%d)",
					ErrNotAnOrder,
					i,
					j,
				)
			}
		}
	}

	return order, nil
}

// Denominator returns a defensive copy of the lattice denominator.
func (l IntegralLattice) Denominator() *big.Int {
	if l.denominator == nil {
		return new(big.Int)
	}

	return new(big.Int).Set(l.denominator)
}

// IntegerBasis returns a defensive copy of the integer HNF matrix.
func (l IntegralLattice) IntegerBasis() [4][4]*big.Int {
	var result [4][4]*big.Int

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			result[i][j] = new(big.Int).Set(l.basis[i][j])
		}
	}

	return result
}

// Basis returns the four rational quaternion basis vectors.
func (l IntegralLattice) Basis() [4]GeneralQuaternion {
	var result [4]GeneralQuaternion

	if l.denominator == nil || l.denominator.Sign() == 0 {
		return result
	}

	for i := 0; i < 4; i++ {
		var coefficients [4]*big.Rat

		for j := 0; j < 4; j++ {
			coefficients[j] = new(big.Rat).SetFrac(
				new(big.Int).Set(l.basis[i][j]),
				new(big.Int).Set(l.denominator),
			)
		}

		result[i] = NewGeneralQuaternion(
			coefficients[0],
			coefficients[1],
			coefficients[2],
			coefficients[3],
		)
	}

	return result
}

// Contains reports whether a quaternion belongs to the lattice.
//
// Membership is determined by solving for its coordinates in the
// canonical upper-triangular row HNF basis.
func (l IntegralLattice) Contains(
	q GeneralQuaternion,
) error {
	if l.denominator == nil || l.denominator.Sign() <= 0 {
		return ErrInvalidLattice
	}

	// Scale the target by the common denominator.
	var target [4]*big.Rat

	for j := 0; j < 4; j++ {
		target[j] = new(big.Rat).Mul(
			ratOrZero(q.C[j]),
			new(big.Rat).SetInt(l.denominator),
		)
	}

	// Solve c * H = target.
	//
	// Since H is upper triangular, solve coordinates from left
	// to right.
	var coordinates [4]*big.Rat

	for i := 0; i < 4; i++ {
		pivot := l.basis[i][i]

		if pivot == nil || pivot.Sign() == 0 {
			return ErrSingularLattice
		}

		value := new(big.Rat).Set(target[i])

		for j := 0; j < i; j++ {
			value.Sub(
				value,
				new(big.Rat).Mul(
					coordinates[j],
					new(big.Rat).SetInt(l.basis[j][i]),
				),
			)
		}

		coordinates[i] = new(big.Rat).Quo(
			value,
			new(big.Rat).SetInt(pivot),
		)

		if !coordinates[i].IsInt() {
			return ErrNotInLattice
		}
	}

	return nil
}

// Equal reports whether two lattices represent exactly the same
// rational Z-module.
func (l IntegralLattice) Equal(
	other IntegralLattice,
) bool {
	if l.denominator == nil || other.denominator == nil {
		return false
	}

	// Compare canonical integer matrices after cross multiplication.
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			left := new(big.Int).Mul(
				l.basis[i][j],
				other.denominator,
			)

			right := new(big.Int).Mul(
				other.basis[i][j],
				l.denominator,
			)

			if left.Cmp(right) != 0 {
				return false
			}
		}
	}

	return true
}

// Discriminant returns the reduced-trace discriminant:
//
//     disc(O) = det(Tr(w_i * w_j))
//
// The result is a signed integer.
func (o Order) Discriminant() (*big.Int, error) {
	basis := o.Lattice.Basis()

	var gram [4][4]*big.Int

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			product := o.Algebra.Mul(
				basis[i],
				basis[j],
			)

			trace := o.Algebra.Trace(product)

			if !trace.IsInt() {
				return nil, fmt.Errorf(
					"non-integral trace pairing at (%d,%d)",
					i,
					j,
				)
			}

			gram[i][j] = new(big.Int).Set(trace.Num())
		}
	}

	return determinant4(gram), nil
}

// AbsoluteDiscriminant returns the absolute value of the
// reduced-trace discriminant.
func (o Order) AbsoluteDiscriminant() (*big.Int, error) {
	discriminant, err := o.Discriminant()
	if err != nil {
		return nil, err
	}

	return new(big.Int).Abs(discriminant), nil
}

// IsMaximalDiscriminant checks the necessary discriminant condition
// for maximality in a quaternion algebra with the supplied
// algebra discriminant.
//
// For quaternion algebra discriminant D:
//
//     disc(O) = D²
//
// This is a necessary discriminant test, not a standalone proof
// that the ambient algebra has the asserted ramification.
func (o Order) IsMaximalDiscriminant(
	algebraDiscriminant *big.Int,
) (bool, error) {
	if algebraDiscriminant == nil ||
		algebraDiscriminant.Sign() <= 0 {
		return false, ErrInvalidAlgebra
	}

	actual, err := o.AbsoluteDiscriminant()
	if err != nil {
		return false, err
	}

	expected := new(big.Int).Mul(
		algebraDiscriminant,
		algebraDiscriminant,
	)

	return actual.Cmp(expected) == 0, nil
}

// lcmInt computes the positive least common multiple of two integers.
func lcmInt(a, b *big.Int) *big.Int {
	if a.Sign() == 0 || b.Sign() == 0 {
		return new(big.Int)
	}

	gcd := new(big.Int).GCD(nil, nil, a, b)

	result := new(big.Int).Quo(
		new(big.Int).Set(a),
		gcd,
	)

	result.Mul(result, b)

	return new(big.Int).Abs(result)
}

// rowHermiteNormalForm computes the canonical row HNF of a
// full-rank 4x4 integer matrix.
//
// The result is upper triangular, has positive diagonal entries,
// and entries above each pivot are reduced modulo that pivot.
//
// Only unimodular row operations are used.
func rowHermiteNormalForm(
	input [4][4]*big.Int,
) ([4][4]*big.Int, error) {
	var matrix [4][4]*big.Int

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if input[i][j] == nil {
				return matrix, ErrInvalidHNF
			}

			matrix[i][j] = new(big.Int).Set(input[i][j])
		}
	}

	// Process one pivot column at a time.
	for col := 0; col < 4; col++ {
		pivotRow := col

		for pivotRow < 4 &&
			matrix[pivotRow][col].Sign() == 0 {
			pivotRow++
		}

		if pivotRow == 4 {
			return matrix, ErrSingularLattice
		}

		swapRows(&matrix, col, pivotRow)

		// Apply Euclidean row reduction until every entry below
		// the pivot is zero.
		for row := col + 1; row < 4; row++ {
			for matrix[row][col].Sign() != 0 {
				quotient := new(big.Int).Quo(
					matrix[row][col],
					matrix[col][col],
				)

				subtractRowMultiple(
					&matrix,
					row,
					col,
					quotient,
				)

				if matrix[row][col].Sign() != 0 &&
					new(big.Int).Abs(
						matrix[row][col],
					).Cmp(
						new(big.Int).Abs(
							matrix[col][col],
						),
					) < 0 {
					swapRows(&matrix, row, col)
				}
			}
		}

		// Normalize pivot sign.
		if matrix[col][col].Sign() < 0 {
			multiplyRow(
				&matrix,
				col,
				big.NewInt(-1),
			)
		}
	}

	// Reduce entries above each pivot.
	for col := 3; col >= 0; col-- {
		pivot := matrix[col][col]

		if pivot.Sign() <= 0 {
			return matrix, ErrInvalidHNF
		}

		for row := 0; row < col; row++ {
			quotient := floorDiv(
				matrix[row][col],
				pivot,
			)

			subtractRowMultiple(
				&matrix,
				row,
				col,
				quotient,
			)
		}
	}

	// Verify upper triangular structure.
	for i := 0; i < 4; i++ {
		if matrix[i][i].Sign() <= 0 {
			return matrix, ErrInvalidHNF
		}

		for j := 0; j < i; j++ {
			if matrix[i][j].Sign() != 0 {
				return matrix, ErrInvalidHNF
			}
		}
	}

	return matrix, nil
}

// swapRows exchanges two matrix rows.
func swapRows(
	matrix *[4][4]*big.Int,
	i, j int,
) {
	if i == j {
		return
	}

	for col := 0; col < 4; col++ {
		matrix[i][col], matrix[j][col] =
			matrix[j][col], matrix[i][col]
	}
}

// subtractRowMultiple performs:
//
//     row_i = row_i - factor * row_j
func subtractRowMultiple(
	matrix *[4][4]*big.Int,
	i, j int,
	factor *big.Int,
) {
	for col := 0; col < 4; col++ {
		product := new(big.Int).Mul(
			factor,
			matrix[j][col],
		)

		matrix[i][col].Sub(
			matrix[i][col],
			product,
		)
	}
}

// multiplyRow multiplies a matrix row by an integer.
func multiplyRow(
	matrix *[4][4]*big.Int,
	row int,
	factor *big.Int,
) {
	for col := 0; col < 4; col++ {
		matrix[row][col].Mul(
			matrix[row][col],
			factor,
		)
	}
}

// floorDiv computes mathematical floor(a / b).
func floorDiv(a, b *big.Int) *big.Int {
	q := new(big.Int)
	r := new(big.Int)

	q.QuoRem(a, b, r)

	if r.Sign() != 0 &&
		(a.Sign() < 0) != (b.Sign() < 0) {
		q.Sub(q, big.NewInt(1))
	}

	return q
}

// determinant4 computes the exact determinant of a 4x4 integer matrix.
func determinant4(
	matrix [4][4]*big.Int,
) *big.Int {
	var a [4][4]*big.Rat

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			a[i][j] = new(big.Rat).SetInt(matrix[i][j])
		}
	}

	determinant := big.NewRat(1, 1)

	for col := 0; col < 4; col++ {
		pivot := col

		for pivot < 4 && a[pivot][col].Sign() == 0 {
			pivot++
		}

		if pivot == 4 {
			return new(big.Int)
		}

		if pivot != col {
			for j := 0; j < 4; j++ {
				a[col][j], a[pivot][j] =
					a[pivot][j], a[col][j]
			}

			determinant.Neg(determinant)
		}

		pivotValue := new(big.Rat).Set(a[col][col])

		determinant.Mul(determinant, pivotValue)

		for row := col + 1; row < 4; row++ {
			factor := new(big.Rat).Quo(
				a[row][col],
				pivotValue,
			)

			for j := col + 1; j < 4; j++ {
				a[row][j].Sub(
					a[row][j],
					new(big.Rat).Mul(
						factor,
						a[col][j],
					),
				)
			}

			a[row][col].SetInt64(0)
		}
	}

	if !determinant.IsInt() {
		return new(big.Int)
	}

	return new(big.Int).Set(determinant.Num())
}
