
package algebra

import (
	"errors"
	"fmt"
	"math/big"
)

var (
	ErrInvalidIdeal           = errors.New("invalid quaternion ideal")
	ErrIdealNotIntegral       = errors.New("ideal is not contained in its order")
	ErrIdealNotClosed         = errors.New("ideal is not closed under left order multiplication")
	ErrIncompatibleIdeals     = errors.New("incompatible quaternion ideals")
	ErrNonIntegralIdealNorm   = errors.New("ideal norm is not integral")
	ErrNonSquareIdealIndex    = errors.New("ideal index is not a perfect square")
	ErrRightOrderUnavailable  = errors.New("exact right-order computation requires congruence-lattice reduction")
	ErrIdealRankDeficient     = errors.New("ideal product or right-order constraint matrix is rank deficient")
)

// LeftIdeal represents a full-rank left ideal in a quaternion order.
//
// The ideal is represented as a rank-four Z-lattice in the same
// rational quaternion algebra as Order.
type LeftIdeal struct {
	Order   Order
	Lattice IntegralLattice
}

// NewLeftIdeal constructs and validates a left ideal.
//
// Validation requires:
//
//   - A valid full-rank lattice.
//   - The ideal lattice to be contained in the left order.
//   - Closure under multiplication on the left by every order basis
//     element.
//
// Bilinearity then establishes closure under the entire order.
func NewLeftIdeal(
	order Order,
	basis [4]GeneralQuaternion,
) (LeftIdeal, error) {
	var ideal LeftIdeal

	if order.Algebra.a.Sign() <= 0 ||
		order.Algebra.b.Sign() <= 0 {
		return ideal, ErrInvalidAlgebra
	}

	lattice, err := NewIntegralLattice(basis)
	if err != nil {
		return ideal, err
	}

	orderBasis := order.Lattice.Basis()
	idealBasis := lattice.Basis()

	// A left ideal must be contained in its left order.
	for i := 0; i < 4; i++ {
		if err := order.Lattice.Contains(idealBasis[i]); err != nil {
			return LeftIdeal{}, fmt.Errorf(
				"%w: ideal basis vector %d",
				ErrIdealNotIntegral,
				i,
			)
		}
	}

	// Verify left stability:
	//
	//     O * I ⊆ I
	//
	// It is sufficient to check all products of basis elements.
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			product := order.Algebra.Mul(
				orderBasis[i],
				idealBasis[j],
			)

			if err := lattice.Contains(product); err != nil {
				return LeftIdeal{}, fmt.Errorf(
					"%w: order basis element %d times ideal basis element %d",
					ErrIdealNotClosed,
					i,
					j,
				)
			}
		}
	}

	ideal = LeftIdeal{
		Order:   order,
		Lattice: lattice,
	}

	return ideal, nil
}

// Basis returns the four rational quaternion basis vectors.
func (i LeftIdeal) Basis() [4]GeneralQuaternion {
	return i.Lattice.Basis()
}

// Contains reports whether a quaternion belongs to the ideal.
func (i LeftIdeal) Contains(
	q GeneralQuaternion,
) error {
	return i.Lattice.Contains(q)
}

// Index returns the lattice index [O:I].
//
// The result is calculated from the exact rational covolumes:
//
//     [O:I] = det(I) / det(O)
//
// where each determinant includes its lattice denominator.
//
// The index must be a positive integer.
func (i LeftIdeal) Index() (*big.Int, error) {
	if !validIntegralLattice(i.Lattice) ||
		!validIntegralLattice(i.Order.Lattice) {
		return nil, ErrInvalidIdeal
	}

	idealDeterminant := latticeDeterminant(i.Lattice)
	orderDeterminant := latticeDeterminant(i.Order.Lattice)

	if idealDeterminant.Sign() == 0 ||
		orderDeterminant.Sign() == 0 {
		return nil, ErrInvalidIdeal
	}

	// The covolume of a rational basis H/d is:
	//
	//     |det(H)| / d^4
	//
	// Therefore:
	//
	//     [O:I] =
	//       |det(H_I)| * d_O^4
	//       --------------------
	//       |det(H_O)| * d_I^4

	numerator := new(big.Int).Mul(
		idealDeterminant,
		new(big.Int).Exp(
			i.Order.Lattice.denominator,
			big.NewInt(4),
			nil,
		),
	)

	denominator := new(big.Int).Mul(
		orderDeterminant,
		new(big.Int).Exp(
			i.Lattice.denominator,
			big.NewInt(4),
			nil,
		),
	)

	quotient := new(big.Int)
	remainder := new(big.Int)

	quotient.QuoRem(numerator, denominator, remainder)

	if remainder.Sign() != 0 ||
		quotient.Sign() <= 0 {
		return nil, ErrInvalidIdeal
	}

	return quotient, nil
}

// Norm returns the square root of the ideal index.
//
// This uses the convention:
//
//     N(I)^2 = [O:I]
//
// The index must be a perfect square.
func (i LeftIdeal) Norm() (*big.Int, error) {
	index, err := i.Index()
	if err != nil {
		return nil, err
	}

	norm := new(big.Int).Sqrt(index)

	square := new(big.Int).Mul(
		new(big.Int).Set(norm),
		norm,
	)

	if square.Cmp(index) != 0 {
		return nil, ErrNonSquareIdealIndex
	}

	return norm, nil
}

// IsPrincipalScalar reports whether the ideal equals n*O.
//
// The comparison is an exact equality of rational Z-lattices.
func (i LeftIdeal) IsPrincipalScalar(n *big.Int) bool {
	if n == nil || n.Sign() <= 0 {
		return false
	}

	orderBasis := i.Order.Lattice.Basis()

	var scaledBasis [4]GeneralQuaternion

	scale := new(big.Rat).SetInt(n)

	for j := 0; j < 4; j++ {
		scaledBasis[j] = i.Order.Algebra.Scale(
			orderBasis[j],
			scale,
		)
	}

	scaledLattice, err := NewIntegralLattice(scaledBasis)
	if err != nil {
		return false
	}

	return i.Lattice.Equal(scaledLattice)
}

// MultiplyLeftIdeals computes the product I*J.
//
// The product is defined when the right order of I equals the
// left order of J:
//
//     O_R(I) = O_L(J)
//
// Its underlying Z-lattice is generated by all sixteen products
// of basis elements:
//
//     I*J = sum_(r,s) Z * (alpha_r * beta_s)
//
// A rectangular row-HNF reduction preserves the complete lattice
// generated by those products.
func MultiplyLeftIdeals(
	i, j LeftIdeal,
) (LeftIdeal, error) {
	if !validIntegralLattice(i.Lattice) ||
		!validIntegralLattice(j.Lattice) {
		return LeftIdeal{}, ErrInvalidIdeal
	}

	if !sameAlgebra(i.Order.Algebra, j.Order.Algebra) {
		return LeftIdeal{}, ErrIncompatibleIdeals
	}

	rightOrder, err := i.RightOrder()
	if err != nil {
		return LeftIdeal{}, err
	}

	if !sameOrder(rightOrder, j.Order) {
		return LeftIdeal{}, ErrIncompatibleIdeals
	}

	leftBasis := i.Basis()
	rightBasis := j.Basis()

	var products [16]GeneralQuaternion

	position := 0

	for r := 0; r < 4; r++ {
		for s := 0; s < 4; s++ {
			products[position] = i.Order.Algebra.Mul(
				leftBasis[r],
				rightBasis[s],
			)

			position++
		}
	}

	productBasis, err := rectangularLatticeBasis(products)
	if err != nil {
		return LeftIdeal{}, err
	}

	// Validate the resulting product as a left ideal of O_L(I).
	return NewLeftIdeal(i.Order, productBasis)
}

// RightOrder computes:
//
//     O_R(I) = { x in B : I*x ⊆ I }
//
// Let alpha_1,...,alpha_4 be a Z-basis of I and
// e_1,...,e_4 the ambient quaternion basis.
//
// For every pair (r,s), express:
//
//     alpha_r * e_s = sum_t c_(r,t,s) * alpha_t
//
// An element x = sum_s x_s*e_s belongs to the right order
// precisely when every resulting ideal coordinate is integral:
//
//     sum_s c_(r,t,s) * x_s in Z
//
// for all r,t.
//
// These sixteen rational linear forms define a full-rank
// congruence lattice. The implementation solves that lattice
// exactly, then validates the resulting order.
func (i LeftIdeal) RightOrder() (Order, error) {
	if !validIntegralLattice(i.Lattice) ||
		i.Order.Algebra.a.Sign() <= 0 ||
		i.Order.Algebra.b.Sign() <= 0 {
		return Order{}, ErrInvalidIdeal
	}

	idealBasis := i.Basis()

	ambientBasis := [4]GeneralQuaternion{
		i.Order.Algebra.One(),
		i.Order.Algebra.I(),
		i.Order.Algebra.J(),
		i.Order.Algebra.K(),
	}

	// Each row represents one integrality constraint.
	//
	// There are four ideal basis elements and four ideal
	// coordinates, giving sixteen rational linear forms.
	constraintRows := make([][4]*big.Rat, 0, 16)

	for r := 0; r < 4; r++ {
		var coordinateRows [4][4]*big.Rat

		for s := 0; s < 4; s++ {
			product := i.Order.Algebra.Mul(
				idealBasis[r],
				ambientBasis[s],
			)

			coordinates, err := rationalLatticeCoordinates(
				i.Lattice,
				product,
			)
			if err != nil {
				return Order{}, fmt.Errorf(
					"%w: cannot express ideal product in ideal basis",
					ErrInvalidIdeal,
				)
			}

			for t := 0; t < 4; t++ {
				coordinateRows[t][s] = coordinates[t]
			}
		}

		for t := 0; t < 4; t++ {
			var row [4]*big.Rat

			for s := 0; s < 4; s++ {
				row[s] = new(big.Rat).Set(
					coordinateRows[t][s],
				)
			}

			constraintRows = append(constraintRows, row)
		}
	}

	// Select four linearly independent constraint rows.
	selected, remaining, err := independentConstraintRows(
		constraintRows,
	)
	if err != nil {
		return Order{}, err
	}

	// Let C0 be the invertible 4x4 matrix formed by the selected
	// constraints. Define:
	//
	//     z = C0*x
	//
	// The selected constraints are then equivalent to z in Z^4.
	// Every remaining constraint becomes:
	//
	//     row * C0^-1 * z in Z
	//
	// These are solved as exact integer congruences.
	inverse, err := invertRationalMatrix(selected)
	if err != nil {
		return Order{}, err
	}

	congruences := make([][4]*big.Rat, 0, len(remaining))

	for _, row := range remaining {
		var transformed [4]*big.Rat

		for col := 0; col < 4; col++ {
			value := new(big.Rat)

			for k := 0; k < 4; k++ {
				value.Add(
					value,
					new(big.Rat).Mul(
						row[k],
						inverse[k][col],
					),
				)
			}

			transformed[col] = value
		}

		congruences = append(congruences, transformed)
	}

	// The returned matrix contains a column basis for all z
	// satisfying every congruence.
	zBasis, err := solveRationalCongruences(congruences)
	if err != nil {
		return Order{}, err
	}

	// x = C0^-1 * z.
	//
	// Thus the columns of inverse*zBasis form a basis for the
	// right-order lattice in ambient quaternion coordinates.
	xBasis, err := multiplyRationalMatrices(inverse, zBasis)
	if err != nil {
		return Order{}, err
	}

	var basis [4]GeneralQuaternion

	// IntegralLattice stores basis vectors as rows.
	// xBasis stores basis vectors as columns.
	for col := 0; col < 4; col++ {
		coefficients := [4]*big.Rat{
			new(big.Rat).Set(xBasis[0][col]),
			new(big.Rat).Set(xBasis[1][col]),
			new(big.Rat).Set(xBasis[2][col]),
			new(big.Rat).Set(xBasis[3][col]),
		}

		basis[col] = NewGeneralQuaternion(
			coefficients[0],
			coefficients[1],
			coefficients[2],
			coefficients[3],
		)
	}

	// NewOrder independently verifies identity containment
	// and multiplicative closure of the computed lattice.
	rightOrder, err := NewOrder(i.Order.Algebra, basis)
	if err != nil {
		return Order{}, fmt.Errorf(
			"%w: computed right-order lattice failed order validation: %v",
			ErrInvalidIdeal,
			err,
		)
	}

	// Verify the defining right-order condition directly.
	rightBasis := rightOrder.Lattice.Basis()

	for r := 0; r < 4; r++ {
		for s := 0; s < 4; s++ {
			product := i.Order.Algebra.Mul(
				idealBasis[r],
				rightBasis[s],
			)

			if err := i.Lattice.Contains(product); err != nil {
				return Order{}, fmt.Errorf(
					"%w: computed right-order basis fails I*x subset I",
					ErrInvalidIdeal,
				)
			}
		}
	}

	return rightOrder, nil
}

// rectangularLatticeBasis computes a basis for the Z-module
// generated by sixteen rational quaternion vectors.
//
// All rational coordinates are converted to a common-denominator
// integer matrix. A rank-four rectangular row-HNF reduction then
// produces a four-vector basis for exactly the same Z-module.
func rectangularLatticeBasis(
	generators [16]GeneralQuaternion,
) ([4]GeneralQuaternion, error) {
	var result [4]GeneralQuaternion

	denominator := big.NewInt(1)

	for i := 0; i < len(generators); i++ {
		for j := 0; j < 4; j++ {
			coefficient := ratOrZero(generators[i].C[j])

			denominator = lcmInt(
				denominator,
				coefficient.Denom(),
			)
		}
	}

	if denominator.Sign() <= 0 {
		return result, ErrInvalidIdeal
	}

	matrix := make([][]*big.Int, len(generators))

	for i := 0; i < len(generators); i++ {
		matrix[i] = make([]*big.Int, 4)

		for j := 0; j < 4; j++ {
			coefficient := ratOrZero(generators[i].C[j])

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

	// Normalize the common scale without changing the generated
	// rational lattice.
	gcd := new(big.Int).Set(denominator)

	for i := 0; i < len(matrix); i++ {
		for j := 0; j < 4; j++ {
			gcd.GCD(nil, nil, gcd, matrix[i][j])
		}
	}

	if gcd.Sign() > 0 && gcd.Cmp(big.NewInt(1)) > 0 {
		denominator.Quo(denominator, gcd)

		for i := 0; i < len(matrix); i++ {
			for j := 0; j < 4; j++ {
				matrix[i][j].Quo(matrix[i][j], gcd)
			}
		}
	}

	hnf, err := rectangularRowHermiteNormalForm(matrix)
	if err != nil {
		return result, err
	}

	// The rectangular HNF has exactly four nonzero rows.
	for i := 0; i < 4; i++ {
		coefficients := [4]*big.Rat{}

		for j := 0; j < 4; j++ {
			coefficients[j] = new(big.Rat).SetFrac(
				new(big.Int).Set(hnf[i][j]),
				new(big.Int).Set(denominator),
			)
		}

		result[i] = NewGeneralQuaternion(
			coefficients[0],
			coefficients[1],
			coefficients[2],
			coefficients[3],
		)
	}

	return result, nil
}

// rectangularRowHermiteNormalForm computes the row HNF of an m x 4
// integer matrix with full column rank.
//
// Only unimodular row operations are used. The result has four
// nonzero upper-triangular rows followed by zero rows.
//
// The row lattice generated by the input is preserved exactly.
func rectangularRowHermiteNormalForm(
	input [][]*big.Int,
) ([][]*big.Int, error) {
	if len(input) < 4 {
		return nil, ErrIdealRankDeficient
	}

	matrix := make([][]*big.Int, len(input))

	for i := range input {
		if len(input[i]) != 4 {
			return nil, ErrInvalidHNF
		}

		matrix[i] = make([]*big.Int, 4)

		for j := 0; j < 4; j++ {
			if input[i][j] == nil {
				return nil, ErrInvalidHNF
			}

			matrix[i][j] = new(big.Int).Set(input[i][j])
		}
	}

	// Construct four pivots using Euclidean row operations.
	for col := 0; col < 4; col++ {
		pivotRow := col

		for pivotRow < len(matrix) &&
			matrix[pivotRow][col].Sign() == 0 {
			pivotRow++
		}

		if pivotRow == len(matrix) {
			return nil, ErrIdealRankDeficient
		}

		swapRectangularRows(matrix, col, pivotRow)

		for row := col + 1; row < len(matrix); row++ {
			for matrix[row][col].Sign() != 0 {
				quotient := new(big.Int).Quo(
					matrix[row][col],
					matrix[col][col],
				)

				subtractRectangularRowMultiple(
					matrix,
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
					swapRectangularRows(matrix, row, col)
				}
			}
		}

		if matrix[col][col].Sign() < 0 {
			multiplyRectangularRow(
				matrix,
				col,
				big.NewInt(-1),
			)
		}
	}

	// Reduce entries above the pivots.
	for col := 3; col >= 0; col-- {
		pivot := matrix[col][col]

		if pivot.Sign() <= 0 {
			return nil, ErrInvalidHNF
		}

		for row := 0; row < col; row++ {
			quotient := floorDiv(
				matrix[row][col],
				pivot,
			)

			subtractRectangularRowMultiple(
				matrix,
				row,
				col,
				quotient,
			)
		}
	}

	// Verify the upper-triangular structure and the zero rows.
	for i := 0; i < 4; i++ {
		if matrix[i][i].Sign() <= 0 {
			return nil, ErrInvalidHNF
		}

		for j := 0; j < i; j++ {
			if matrix[i][j].Sign() != 0 {
				return nil, ErrInvalidHNF
			}
		}
	}

	for i := 4; i < len(matrix); i++ {
		for j := 0; j < 4; j++ {
			if matrix[i][j].Sign() != 0 {
				return nil, ErrInvalidHNF
			}
		}
	}

	return matrix, nil
}

func swapRectangularRows(
	matrix [][]*big.Int,
	i, j int,
) {
	if i == j {
		return
	}

	matrix[i], matrix[j] = matrix[j], matrix[i]
}

func subtractRectangularRowMultiple(
	matrix [][]*big.Int,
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

func multiplyRectangularRow(
	matrix [][]*big.Int,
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

// rationalLatticeCoordinates computes the unique rational coordinates
// of q relative to a full-rank IntegralLattice basis.
//
// Unlike IntegralLattice.Contains, it does not require the resulting
// coordinates to be integers.
func rationalLatticeCoordinates(
	lattice IntegralLattice,
	q GeneralQuaternion,
) ([4]*big.Rat, error) {
	var coordinates [4]*big.Rat

	if !validIntegralLattice(lattice) {
		return coordinates, ErrInvalidLattice
	}

	var target [4]*big.Rat

	for j := 0; j < 4; j++ {
		target[j] = new(big.Rat).Mul(
			ratOrZero(q.C[j]),
			new(big.Rat).SetInt(lattice.denominator),
		)
	}

	for i := 0; i < 4; i++ {
		pivot := lattice.basis[i][i]

		if pivot == nil || pivot.Sign() == 0 {
			return coordinates, ErrSingularLattice
		}

		value := new(big.Rat).Set(target[i])

		for j := 0; j < i; j++ {
			value.Sub(
				value,
				new(big.Rat).Mul(
					coordinates[j],
					new(big.Rat).SetInt(lattice.basis[j][i]),
				),
			)
		}

		coordinates[i] = new(big.Rat).Quo(
			value,
			new(big.Rat).SetInt(pivot),
		)
	}

	return coordinates, nil
}

// independentConstraintRows selects four independent rows from a
// collection of rational four-dimensional row vectors.
//
// It returns the selected 4x4 matrix and all remaining rows.
func independentConstraintRows(
	rows [][4]*big.Rat,
) ([4][4]*big.Rat, [][4]*big.Rat, error) {
	var selected [4][4]*big.Rat

	chosen := make([][4]*big.Rat, 0, 4)
	remaining := make([][4]*big.Rat, 0, len(rows))

	for _, row := range rows {
		candidate := append(
			append([][4]*big.Rat(nil), chosen...),
			row,
		)

		if len(candidate) <= 4 &&
			rationalRowRank(candidate) > len(chosen) {
			chosen = candidate
		} else {
			remaining = append(remaining, row)
		}

		if len(chosen) == 4 {
			// All later rows are remaining constraints.
			continue
		}
	}

	if len(chosen) != 4 {
		return selected, nil, ErrIdealRankDeficient
	}

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			selected[i][j] = new(big.Rat).Set(chosen[i][j])
		}
	}

	return selected, remaining, nil
}

// rationalRowRank computes the exact rank of a rational matrix
// having four columns.
func rationalRowRank(
	rows [][4]*big.Rat,
) int {
	if len(rows) == 0 {
		return 0
	}

	matrix := make([][]*big.Rat, len(rows))

	for i := range rows {
		matrix[i] = make([]*big.Rat, 4)

		for j := 0; j < 4; j++ {
			matrix[i][j] = new(big.Rat).Set(rows[i][j])
		}
	}

	rank := 0

	for col := 0; col < 4 && rank < len(matrix); col++ {
		pivot := rank

		for pivot < len(matrix) &&
			matrix[pivot][col].Sign() == 0 {
			pivot++
		}

		if pivot == len(matrix) {
			continue
		}

		matrix[rank], matrix[pivot] = matrix[pivot], matrix[rank]

		pivotValue := new(big.Rat).Set(matrix[rank][col])

		for j := col; j < 4; j++ {
			matrix[rank][j].Quo(
				matrix[rank][j],
				pivotValue,
			)
		}

		for row := 0; row < len(matrix); row++ {
			if row == rank ||
				matrix[row][col].Sign() == 0 {
				continue
			}

			factor := new(big.Rat).Set(matrix[row][col])

			for j := col; j < 4; j++ {
				matrix[row][j].Sub(
					matrix[row][j],
					new(big.Rat).Mul(
						factor,
						matrix[rank][j],
					),
				)
			}
		}

		rank++
	}

	return rank
}

// invertRationalMatrix computes the exact inverse of a 4x4
// rational matrix using Gauss-Jordan elimination.
func invertRationalMatrix(
	input [4][4]*big.Rat,
) ([4][4]*big.Rat, error) {
	var inverse [4][4]*big.Rat
	var augmented [4][8]*big.Rat

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if input[i][j] == nil {
				return inverse, ErrInvalidHNF
			}

			augmented[i][j] = new(big.Rat).Set(input[i][j])
			augmented[i][j+4] = new(big.Rat)

			if i == j {
				augmented[i][j+4].SetInt64(1)
			}
		}
	}

	for col := 0; col < 4; col++ {
		pivot := col

		for pivot < 4 &&
			augmented[pivot][col].Sign() == 0 {
			pivot++
		}

		if pivot == 4 {
			return inverse, ErrIdealRankDeficient
		}

		if pivot != col {
			augmented[pivot], augmented[col] =
				augmented[col], augmented[pivot]
		}

		pivotValue := new(big.Rat).Set(
			augmented[col][col],
		)

		for j := 0; j < 8; j++ {
			augmented[col][j].Quo(
				augmented[col][j],
				pivotValue,
			)
		}

		for row := 0; row < 4; row++ {
			if row == col ||
				augmented[row][col].Sign() == 0 {
				continue
			}

			factor := new(big.Rat).Set(
				augmented[row][col],
			)

			for j := 0; j < 8; j++ {
				augmented[row][j].Sub(
					augmented[row][j],
					new(big.Rat).Mul(
						factor,
						augmented[col][j],
					),
				)
			}
		}
	}

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			inverse[i][j] = new(big.Rat).Set(
				augmented[i][j+4],
			)
		}
	}

	return inverse, nil
}

// solveRationalCongruences computes a column basis for:
//
//     { z in Z^4 : row*z is integral for every row }
//
// Each rational row is converted into one integer congruence:
//
//     p*z = 0 mod d
//
// The congruences are imposed successively. Every update uses a
// unimodular transformation, so the resulting lattice is exact.
func solveRationalCongruences(
	rows [][4]*big.Rat,
) ([4][4]*big.Int, error) {
	var basis [4][4]*big.Int

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			basis[i][j] = new(big.Int)

			if i == j {
				basis[i][j].SetInt64(1)
			}
		}
	}

	for _, row := range rows {
		denominator := big.NewInt(1)

		for j := 0; j < 4; j++ {
			if row[j] == nil {
				return basis, ErrInvalidHNF
			}

			denominator = lcmInt(
				denominator,
				row[j].Denom(),
			)
		}

		var coefficients [4]*big.Int

		for j := 0; j < 4; j++ {
			scale := new(big.Int).Quo(
				new(big.Int).Set(denominator),
				row[j].Denom(),
			)

			coefficients[j] = new(big.Int).Mul(
				row[j].Num(),
				scale,
			)
		}

		// Substitute z = basis*t into the congruence.
		//
		// This produces c*t = 0 mod denominator.
		var c [4]*big.Int

		for col := 0; col < 4; col++ {
			c[col] = new(big.Int)

			for k := 0; k < 4; k++ {
				c[col].Add(
					c[col],
					new(big.Int).Mul(
						coefficients[k],
						basis[k][col],
					),
				)
			}
		}

		transform, gcd := unimodularRowTransform(c)

		if gcd.Sign() == 0 {
			// The congruence is identically zero.
			continue
		}

		// If c*U = (g,0,0,0), the congruence becomes:
		//
		//     g*y0 = 0 mod denominator
		//
		// Hence y0 must be divisible by:
		//
		//     denominator / gcd(denominator,g)
		multiple := new(big.Int).GCD(
			nil,
			nil,
			denominator,
			gcd,
		)

		factor := new(big.Int).Quo(
			new(big.Int).Set(denominator),
			multiple,
		)

		// Update the basis:
		//
		//     basis <- basis * U * diag(factor,1,1,1)
		var next [4][4]*big.Int

		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				value := new(big.Int)

				for k := 0; k < 4; k++ {
					value.Add(
						value,
						new(big.Int).Mul(
							basis[i][k],
							transform[k][j],
						),
					)
				}

				if j == 0 {
					value.Mul(value, factor)
				}

				next[i][j] = value
			}
		}

		basis = next
	}

	return basis, nil
}

// unimodularRowTransform computes a unimodular matrix U and
// nonnegative gcd such that:
//
//     row * U = (gcd,0,0,0)
//
// The transformation uses exact extended-gcd column operations.
func unimodularRowTransform(
	row [4]*big.Int,
) ([4][4]*big.Int, *big.Int) {
	var transform [4][4]*big.Int
	var values [4]*big.Int

	for i := 0; i < 4; i++ {
		values[i] = new(big.Int).Set(row[i])

		for j := 0; j < 4; j++ {
			transform[i][j] = new(big.Int)

			if i == j {
				transform[i][j].SetInt64(1)
			}
		}
	}

	for col := 1; col < 4; col++ {
		a := new(big.Int).Set(values[0])
		b := new(big.Int).Set(values[col])

		if b.Sign() == 0 {
			continue
		}

		gcd := new(big.Int)
		s := new(big.Int)
		t := new(big.Int)

		gcd.GCD(s, t, a, b)

		if gcd.Sign() < 0 {
			gcd.Neg(gcd)
			s.Neg(s)
			t.Neg(t)
		}

		// The two-column transformation is:
		//
		//     [ s      -b/g ]
		//     [ t       a/g ]
		//
		// Its determinant is one, and it maps (a,b) to (g,0).
		bg := new(big.Int).Quo(
			new(big.Int).Neg(b),
			gcd,
		)

		ag := new(big.Int).Quo(
			new(big.Int).Set(a),
			gcd,
		)

		for r := 0; r < 4; r++ {
			old0 := new(big.Int).Set(transform[r][0])
			oldCol := new(big.Int).Set(transform[r][col])

			transform[r][0] = new(big.Int).Add(
				new(big.Int).Mul(old0, s),
				new(big.Int).Mul(oldCol, t),
			)

			transform[r][col] = new(big.Int).Add(
				new(big.Int).Mul(old0, bg),
				new(big.Int).Mul(oldCol, ag),
			)
		}

		values[0] = gcd
		values[col] = new(big.Int)
	}

	if values[0].Sign() < 0 {
		values[0].Neg(values[0])

		for r := 0; r < 4; r++ {
			transform[r][0].Neg(transform[r][0])
		}
	}

	return transform, new(big.Int).Set(values[0])
}

// multiplyRationalMatrices computes the exact product of two
// 4x4 rational matrices.
func multiplyRationalMatrices(
	a, b [4][4]*big.Rat,
) ([4][4]*big.Rat, error) {
	var result [4][4]*big.Rat

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			result[i][j] = new(big.Rat)

			for k := 0; k < 4; k++ {
				if a[i][k] == nil || b[k][j] == nil {
					return result, ErrInvalidHNF
				}

				result[i][j].Add(
					result[i][j],
					new(big.Rat).Mul(
						a[i][k],
						b[k][j],
					),
				)
			}
		}
	}

	return result, nil
}

// sameAlgebra reports whether two GeneralAlgebra values define
// the same rational quaternion algebra presentation.
func sameAlgebra(
	a, b GeneralAlgebra,
) bool {
	return a.a.Cmp(&b.a) == 0 &&
		a.b.Cmp(&b.b) == 0
}

// sameOrder reports exact equality of the ambient algebra
// presentation and rational order lattice.
func sameOrder(
	a, b Order,
) bool {
	return sameAlgebra(a.Algebra, b.Algebra) &&
		a.Lattice.Equal(b.Lattice)
}

// validIntegralLattice reports whether a lattice has a positive
// denominator, non-nil entries, and a nonsingular basis.
func validIntegralLattice(
	lattice IntegralLattice,
) bool {
	if lattice.denominator == nil ||
		lattice.denominator.Sign() <= 0 {
		return false
	}

	var matrix [4][4]*big.Int

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			if lattice.basis[i][j] == nil {
				return false
			}

			matrix[i][j] = lattice.basis[i][j]
		}
	}

	return determinant4(matrix).Sign() != 0
}

// latticeDeterminant returns the absolute determinant of the
// integer matrix underlying an IntegralLattice.
func latticeDeterminant(
	lattice IntegralLattice,
) *big.Int {
	var matrix [4][4]*big.Int

	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			matrix[i][j] = new(big.Int).Set(
				lattice.basis[i][j],
			)
		}
	}

	return new(big.Int).Abs(determinant4(matrix))
}
