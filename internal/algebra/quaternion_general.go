
package algebra

import (
	"errors"
	"math/big"
)

var (
	ErrInvalidQuaternionParameters = errors.New("quaternion parameters must be positive")
	ErrInvalidQuaternionElement    = errors.New("invalid quaternion element")
	ErrNilQuaternionParameter     = errors.New("nil quaternion parameter")
)

// GeneralAlgebra represents the rational quaternion algebra
//
//     B = (-A, -B)_Q
//
// with generators:
//
//     i² = -A
//     j² = -B
//     ij = -ji = k
//
// A and B are positive integers.
//
// The parameter pointers are private. Constructors and accessors clone
// their values to prevent accidental mutation of the algebra context.
type GeneralAlgebra struct {
	a big.Int
	b big.Int
}

// GeneralQuaternion represents an element of a GeneralAlgebra:
//
//     x = C[0] + C[1]i + C[2]j + C[3]k
//
// Coefficients are exact rational numbers.
//
// Coefficients are treated as immutable by convention. Constructors,
// arithmetic operations and accessors perform defensive copies.
type GeneralQuaternion struct {
	C [4]*big.Rat
}

// NewGeneralAlgebra constructs the quaternion algebra (-a, -b)_Q.
func NewGeneralAlgebra(a, b *big.Int) (GeneralAlgebra, error) {
	var algebra GeneralAlgebra

	if a == nil || b == nil {
		return algebra, ErrNilQuaternionParameter
	}

	if a.Sign() <= 0 || b.Sign() <= 0 {
		return algebra, ErrInvalidQuaternionParameters
	}

	algebra.a.Set(a)
	algebra.b.Set(b)

	return algebra, nil
}

// NewGeneralAlgebraInt constructs (-a, -b)_Q from int64 parameters.
func NewGeneralAlgebraInt(a, b int64) (GeneralAlgebra, error) {
	return NewGeneralAlgebra(big.NewInt(a), big.NewInt(b))
}

// Parameters returns defensive copies of the algebra parameters.
func (g GeneralAlgebra) Parameters() (*big.Int, *big.Int) {
	return new(big.Int).Set(&g.a), new(big.Int).Set(&g.b)
}

// NewGeneralQuaternion constructs a quaternion from four rational
// coefficients.
//
// Nil coefficients are interpreted as zero.
func NewGeneralQuaternion(
	c0, c1, c2, c3 *big.Rat,
) GeneralQuaternion {
	return GeneralQuaternion{
		C: [4]*big.Rat{
			cloneRat(c0),
			cloneRat(c1),
			cloneRat(c2),
			cloneRat(c3),
		},
	}
}

// GeneralQuaternionInt constructs a quaternion from four integers.
func GeneralQuaternionInt(
	c0, c1, c2, c3 int64,
) GeneralQuaternion {
	return GeneralQuaternion{
		C: [4]*big.Rat{
			new(big.Rat).SetInt64(c0),
			new(big.Rat).SetInt64(c1),
			new(big.Rat).SetInt64(c2),
			new(big.Rat).SetInt64(c3),
		},
	}
}

// Zero returns the zero quaternion.
func (g GeneralAlgebra) Zero() GeneralQuaternion {
	return GeneralQuaternionInt(0, 0, 0, 0)
}

// One returns the multiplicative identity.
func (g GeneralAlgebra) One() GeneralQuaternion {
	return GeneralQuaternionInt(1, 0, 0, 0)
}

// I returns the first quaternion generator.
func (g GeneralAlgebra) I() GeneralQuaternion {
	return GeneralQuaternionInt(0, 1, 0, 0)
}

// J returns the second quaternion generator.
func (g GeneralAlgebra) J() GeneralQuaternion {
	return GeneralQuaternionInt(0, 0, 1, 0)
}

// K returns the third quaternion generator.
func (g GeneralAlgebra) K() GeneralQuaternion {
	return GeneralQuaternionInt(0, 0, 0, 1)
}

// Clone returns a defensive copy of a quaternion.
func (q GeneralQuaternion) Clone() GeneralQuaternion {
	return NewGeneralQuaternion(
		q.C[0],
		q.C[1],
		q.C[2],
		q.C[3],
	)
}

// Mul multiplies two quaternion elements.
//
// The multiplication rules are:
//
//     i² = -A
//     j² = -B
//     ij = k
//     ji = -k
//
//     jk = B*i
//     kj = -B*i
//     ki = A*j
//     ik = -A*j
func (g GeneralAlgebra) Mul(
	x, y GeneralQuaternion,
) GeneralQuaternion {
	a := make([]*big.Rat, 4)
	b := make([]*big.Rat, 4)

	for n := 0; n < 4; n++ {
		a[n] = ratOrZero(x.C[n])
		b[n] = ratOrZero(y.C[n])
	}

	A := new(big.Rat).SetInt(&g.a)
	B := new(big.Rat).SetInt(&g.b)

	AB := new(big.Rat).Mul(A, B)

	// Scalar component.
	c0 := new(big.Rat).Mul(a[0], b[0])
	c0.Sub(c0, new(big.Rat).Mul(
		A,
		new(big.Rat).Mul(a[1], b[1]),
	))
	c0.Sub(c0, new(big.Rat).Mul(
		B,
		new(big.Rat).Mul(a[2], b[2]),
	))
	c0.Sub(c0, new(big.Rat).Mul(
		AB,
		new(big.Rat).Mul(a[3], b[3]),
	))

	// i component.
	c1 := new(big.Rat).Mul(a[0], b[1])
	c1.Add(c1, new(big.Rat).Mul(a[1], b[0]))
	c1.Add(c1, new(big.Rat).Mul(
		B,
		new(big.Rat).Sub(
			new(big.Rat).Mul(a[2], b[3]),
			new(big.Rat).Mul(a[3], b[2]),
		),
	))

	// j component.
	c2 := new(big.Rat).Mul(a[0], b[2])
	c2.Add(c2, new(big.Rat).Mul(a[2], b[0]))
	c2.Add(c2, new(big.Rat).Mul(
		A,
		new(big.Rat).Sub(
			new(big.Rat).Mul(a[3], b[1]),
			new(big.Rat).Mul(a[1], b[3]),
		),
	))

	// k component.
	c3 := new(big.Rat).Mul(a[0], b[3])
	c3.Add(c3, new(big.Rat).Mul(a[3], b[0]))
	c3.Add(c3, new(big.Rat).Mul(a[1], b[2]))
	c3.Sub(c3, new(big.Rat).Mul(a[2], b[1]))

	return GeneralQuaternion{
		C: [4]*big.Rat{c0, c1, c2, c3},
	}
}

// Conj returns the quaternion conjugate:
//
//     conjugate(x0 + x1*i + x2*j + x3*k)
//       = x0 - x1*i - x2*j - x3*k
func (g GeneralAlgebra) Conj(
	q GeneralQuaternion,
) GeneralQuaternion {
	return GeneralQuaternion{
		C: [4]*big.Rat{
			ratOrZero(q.C[0]),
			new(big.Rat).Neg(ratOrZero(q.C[1])),
			new(big.Rat).Neg(ratOrZero(q.C[2])),
			new(big.Rat).Neg(ratOrZero(q.C[3])),
		},
	}
}

// Norm returns the reduced norm:
//
//     N(x) = x * conjugate(x)
//
//            = x0² + A*x1² + B*x2² + A*B*x3²
func (g GeneralAlgebra) Norm(
	q GeneralQuaternion,
) *big.Rat {
	c0 := ratOrZero(q.C[0])
	c1 := ratOrZero(q.C[1])
	c2 := ratOrZero(q.C[2])
	c3 := ratOrZero(q.C[3])

	A := new(big.Rat).SetInt(&g.a)
	B := new(big.Rat).SetInt(&g.b)
	AB := new(big.Rat).Mul(A, B)

	norm := new(big.Rat).Mul(c0, c0)

	norm.Add(norm, new(big.Rat).Mul(
		A,
		new(big.Rat).Mul(c1, c1),
	))

	norm.Add(norm, new(big.Rat).Mul(
		B,
		new(big.Rat).Mul(c2, c2),
	))

	norm.Add(norm, new(big.Rat).Mul(
		AB,
		new(big.Rat).Mul(c3, c3),
	))

	return norm
}

// Trace returns the reduced trace:
//
//     Tr(x) = x + conjugate(x) = 2*x0
func (g GeneralAlgebra) Trace(
	q GeneralQuaternion,
) *big.Rat {
	return new(big.Rat).Mul(
		big.NewRat(2, 1),
		ratOrZero(q.C[0]),
	)
}

// Add returns the sum of two quaternion elements.
func (g GeneralAlgebra) Add(
	x, y GeneralQuaternion,
) GeneralQuaternion {
	var result GeneralQuaternion

	for n := 0; n < 4; n++ {
		result.C[n] = new(big.Rat).Add(
			ratOrZero(x.C[n]),
			ratOrZero(y.C[n]),
		)
	}

	return result
}

// Sub returns the difference of two quaternion elements.
func (g GeneralAlgebra) Sub(
	x, y GeneralQuaternion,
) GeneralQuaternion {
	var result GeneralQuaternion

	for n := 0; n < 4; n++ {
		result.C[n] = new(big.Rat).Sub(
			ratOrZero(x.C[n]),
			ratOrZero(y.C[n]),
		)
	}

	return result
}

// Scale multiplies a quaternion by a rational scalar.
func (g GeneralAlgebra) Scale(
	q GeneralQuaternion,
	s *big.Rat,
) GeneralQuaternion {
	var result GeneralQuaternion

	if s == nil {
		s = new(big.Rat)
	}

	for n := 0; n < 4; n++ {
		result.C[n] = new(big.Rat).Mul(
			ratOrZero(q.C[n]),
			s,
		)
	}

	return result
}

// IsZero reports whether every quaternion coefficient is zero.
func (q GeneralQuaternion) IsZero() bool {
	for _, c := range q.C {
		if c != nil && c.Sign() != 0 {
			return false
		}
	}

	return true
}

// Equal reports exact coefficient-wise equality.
func (q GeneralQuaternion) Equal(
	other GeneralQuaternion,
) bool {
	for n := 0; n < 4; n++ {
		if ratOrZero(q.C[n]).Cmp(
			ratOrZero(other.C[n]),
		) != 0 {
			return false
		}
	}

	return true
}

// IsInvertible reports whether the quaternion has nonzero reduced norm.
func (g GeneralAlgebra) IsInvertible(
	q GeneralQuaternion,
) bool {
	return g.Norm(q).Sign() != 0
}

// Inverse returns the multiplicative inverse:
//
//     x⁻¹ = conjugate(x) / N(x)
//
// A zero-norm element has no inverse.
func (g GeneralAlgebra) Inverse(
	q GeneralQuaternion,
) (GeneralQuaternion, error) {
	norm := g.Norm(q)

	if norm.Sign() == 0 {
		return GeneralQuaternion{}, ErrDivisionByZero
	}

	return g.Scale(g.Conj(q), new(big.Rat).Inv(norm)), nil
}

// Divide returns x * inverse(y).
func (g GeneralAlgebra) Divide(
	x, y GeneralQuaternion,
) (GeneralQuaternion, error) {
	inv, err := g.Inverse(y)
	if err != nil {
		return GeneralQuaternion{}, err
	}

	return g.Mul(x, inv), nil
}

// ratOrZero returns a defensive rational value.
// Nil coefficients are interpreted as zero.
func ratOrZero(r *big.Rat) *big.Rat {
	if r == nil {
		return new(big.Rat)
	}

	return new(big.Rat).Set(r)
}

// cloneRat returns a defensive copy of a rational value.
func cloneRat(r *big.Rat) *big.Rat {
	return ratOrZero(r)
}
