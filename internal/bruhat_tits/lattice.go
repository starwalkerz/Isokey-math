
package bruhat_tits

import (
	"errors"
	"fmt"
	"math/big"

	"isokey-math/internal/algebra"
)

var (
	ErrInvalidPrime     = errors.New("p-adic prime must be prime")
	ErrInvalidPrecision = errors.New("p-adic precision must be positive")
	ErrInvalidResidue   = errors.New("invalid p-adic residue")
	ErrInvalidLattice   = errors.New("invalid lattice basis")
	ErrInsufficientPrec = errors.New("insufficient p-adic precision")
	ErrLatticeOverflow  = errors.New("lattice scale overflow")
)

// PAdic represents an element of Z/p^N Z.
//
// Value is the canonical residue in [0, p^N).
// This is finite-precision arithmetic, not an exact Q_p element.
type PAdic struct {
	Prime     uint64
	Precision uint64
	Value     uint64
}

// Lattice represents a rank-two Z_p lattice in Q_p^2.
//
// Basis:
//
//     [ A B ]
//     [ C D ]
//
// The represented lattice is:
//
//     p^Scale * Basis * Z_p^2
//
// Basis entries are represented modulo p^Precision.
// Common powers of p are transferred into Scale.
type Lattice struct {
	Prime     uint64
	Precision uint64

	A uint64
	B uint64
	C uint64
	D uint64

	Scale int64
}

// NewPAdic constructs a canonical finite-precision p-adic residue.
func NewPAdic(prime, precision, value uint64) (PAdic, error) {
	modulus, err := pAdicModulus(prime, precision)
	if err != nil {
		return PAdic{}, err
	}

	return PAdic{
		Prime:     prime,
		Precision: precision,
		Value:     value % modulus,
	}, nil
}

// Modulus returns p^Precision.
func (x PAdic) Modulus() (uint64, error) {
	return pAdicModulus(x.Prime, x.Precision)
}

// Add performs addition at the common precision.
func (x PAdic) Add(y PAdic) (PAdic, error) {
	if x.Prime != y.Prime {
		return PAdic{}, ErrInvalidPrime
	}

	precision := minUint64(x.Precision, y.Precision)

	modulus, err := pAdicModulus(x.Prime, precision)
	if err != nil {
		return PAdic{}, err
	}

	value := new(big.Int).Add(
		new(big.Int).SetUint64(x.Value),
		new(big.Int).SetUint64(y.Value),
	)

	value.Mod(value, new(big.Int).SetUint64(modulus))

	return PAdic{
		Prime:     x.Prime,
		Precision: precision,
		Value:     value.Uint64(),
	}, nil
}

// Sub performs subtraction at the common precision.
func (x PAdic) Sub(y PAdic) (PAdic, error) {
	if x.Prime != y.Prime {
		return PAdic{}, ErrInvalidPrime
	}

	precision := minUint64(x.Precision, y.Precision)

	modulus, err := pAdicModulus(x.Prime, precision)
	if err != nil {
		return PAdic{}, err
	}

	value := new(big.Int).Sub(
		new(big.Int).SetUint64(x.Value),
		new(big.Int).SetUint64(y.Value),
	)

	value.Mod(value, new(big.Int).SetUint64(modulus))

	return PAdic{
		Prime:     x.Prime,
		Precision: precision,
		Value:     value.Uint64(),
	}, nil
}

// Mul performs multiplication at the common precision.
func (x PAdic) Mul(y PAdic) (PAdic, error) {
	if x.Prime != y.Prime {
		return PAdic{}, ErrInvalidPrime
	}

	precision := minUint64(x.Precision, y.Precision)

	modulus, err := pAdicModulus(x.Prime, precision)
	if err != nil {
		return PAdic{}, err
	}

	value := new(big.Int).Mul(
		new(big.Int).SetUint64(x.Value),
		new(big.Int).SetUint64(y.Value),
	)

	value.Mod(value, new(big.Int).SetUint64(modulus))

	return PAdic{
		Prime:     x.Prime,
		Precision: precision,
		Value:     value.Uint64(),
	}, nil
}

// Valuation returns the p-adic valuation of the represented residue.
//
// Zero is assigned valuation Precision because its exact valuation
// cannot be determined at the available precision.
func (x PAdic) Valuation() (uint64, error) {
	modulus, err := pAdicModulus(x.Prime, x.Precision)
	if err != nil {
		return 0, err
	}

	if x.Value >= modulus {
		return 0, ErrInvalidResidue
	}

	if x.Value == 0 {
		return x.Precision, nil
	}

	return valuation(x.Value, x.Prime, x.Precision), nil
}

// NewLattice constructs a rank-two lattice from a basis matrix.
//
// The basis must have nonzero determinant at the supplied
// p-adic precision.
//
// Common powers of p are removed from the basis and transferred
// into Scale.
func NewLattice(
	prime uint64,
	precision uint64,
	a, b, c, d uint64,
) (Lattice, error) {
	modulus, err := pAdicModulus(prime, precision)
	if err != nil {
		return Lattice{}, err
	}

	entries := [4]uint64{
		a % modulus,
		b % modulus,
		c % modulus,
		d % modulus,
	}

	minValuation := precision

	for _, entry := range entries {
		v := valuation(entry, prime, precision)
		if v < minValuation {
			minValuation = v
		}
	}

	if minValuation == precision {
		return Lattice{}, ErrInvalidLattice
	}

	factor := powUint64(prime, minValuation)

	for i := range entries {
		entries[i] /= factor
	}

	normalizedPrecision := precision - minValuation

	normalizedModulus, err := pAdicModulus(
		prime,
		normalizedPrecision,
	)
	if err != nil {
		return Lattice{}, err
	}

	determinant := determinantMod(
		entries[0],
		entries[1],
		entries[2],
		entries[3],
		normalizedModulus,
	)

	if determinant == 0 {
		return Lattice{}, ErrInsufficientPrec
	}

	return Lattice{
		Prime:     prime,
		Precision: normalizedPrecision,

		A: entries[0],
		B: entries[1],
		C: entries[2],
		D: entries[3],

		Scale: int64(minValuation),
	}, nil
}

// IdentityLattice constructs the standard root lattice Z_p^2.
func IdentityLattice(prime, precision uint64) (Lattice, error) {
	return NewLattice(
		prime,
		precision,
		1, 0,
		0, 1,
	)
}

// Verify checks whether the lattice has a valid finite-precision
// basis and a nonzero determinant at its available precision.
func (l Lattice) Verify() bool {
	modulus, err := pAdicModulus(l.Prime, l.Precision)
	if err != nil {
		return false
	}

	if l.A >= modulus ||
		l.B >= modulus ||
		l.C >= modulus ||
		l.D >= modulus {
		return false
	}

	return determinantMod(
		l.A,
		l.B,
		l.C,
		l.D,
		modulus,
	) != 0
}

// Determinant returns the determinant modulo p^Precision.
func (l Lattice) Determinant() (uint64, error) {
	if !l.Verify() {
		return 0, ErrInvalidLattice
	}

	modulus, err := pAdicModulus(l.Prime, l.Precision)
	if err != nil {
		return 0, err
	}

	return determinantMod(
		l.A,
		l.B,
		l.C,
		l.D,
		modulus,
	), nil
}

// IndexValuation returns the valuation of the lattice determinant.
//
// The result accounts for the common scale:
//
//     2*Scale + v_p(det(Basis))
//
// The calculation uses big.Int to avoid intermediate int64 overflow.
func (l Lattice) IndexValuation() (int64, error) {
	det, err := l.Determinant()
	if err != nil {
		return 0, err
	}

	v := valuation(det, l.Prime, l.Precision)

	result := new(big.Int).Mul(
		big.NewInt(l.Scale),
		big.NewInt(2),
	)

	result.Add(
		result,
		new(big.Int).SetUint64(v),
	)

	if !result.IsInt64() {
		return 0, ErrLatticeOverflow
	}

	return result.Int64(), nil
}

// Basis returns the basis matrix entries.
func (l Lattice) Basis() [4]uint64 {
	return [4]uint64{
		l.A,
		l.B,
		l.C,
		l.D,
	}
}

// ApplyQuaternion applies a quaternion through the established
// local 2x2 embedding.
//
// The embedding must use the same prime and at least the lattice's
// available precision.
//
// The resulting basis is normalized, and its removed common
// p-adic valuation is added to the existing lattice Scale.
func (l Lattice) ApplyQuaternion(
	q algebra.Quaternion,
	embedding Embedding,
) (Lattice, error) {
	if !l.Verify() {
		return Lattice{}, ErrInvalidLattice
	}

	if !embedding.Verify() {
		return Lattice{}, ErrInvalidEmbedding
	}

	if embedding.Prime != l.Prime {
		return Lattice{}, ErrInvalidPrime
	}

	if embedding.Precision < l.Precision {
		return Lattice{}, ErrInsufficientPrec
	}

	modulus, err := pAdicModulus(
		l.Prime,
		l.Precision,
	)
	if err != nil {
		return Lattice{}, err
	}

	// Obtain the matrix from the canonical local embedding.
	localMatrix, err := embedding.Embed(q)
	if err != nil {
		return Lattice{}, err
	}

	// Reduce the embedded matrix to the lattice's precision.
	localMatrix.A %= modulus
	localMatrix.B %= modulus
	localMatrix.C %= modulus
	localMatrix.D %= modulus

	basis := LocalMatrix2{
		A: l.A,
		B: l.B,
		C: l.C,
		D: l.D,
	}

	// Apply the local matrix to the existing lattice basis.
	result := localMatrix.Mul(basis, modulus)

	// Normalize the resulting basis.
	normalized, err := NewLattice(
		l.Prime,
		l.Precision,
		result.A,
		result.B,
		result.C,
		result.D,
	)
	if err != nil {
		return Lattice{}, err
	}

	// Preserve the original lattice scale.
	scale := new(big.Int).Add(
		big.NewInt(l.Scale),
		big.NewInt(normalized.Scale),
	)

	if !scale.IsInt64() {
		return Lattice{}, ErrLatticeOverflow
	}

	normalized.Scale = scale.Int64()

	return normalized, nil
}

// pAdicModulus calculates p^precision.
//
// The modulus must fit in uint64.
func pAdicModulus(prime, precision uint64) (uint64, error) {
	if !algebra.IsPrime(prime) {
		return 0, ErrInvalidPrime
	}

	if precision == 0 {
		return 0, ErrInvalidPrecision
	}

	modulus := big.NewInt(1)
	p := new(big.Int).SetUint64(prime)

	modulus.Exp(
		p,
		new(big.Int).SetUint64(precision),
		nil,
	)

	if !modulus.IsUint64() {
		return 0, fmt.Errorf("p^precision exceeds uint64 range")
	}

	return modulus.Uint64(), nil
}

func valuation(value, prime, precision uint64) uint64 {
	if value == 0 {
		return precision
	}

	var v uint64

	for value%prime == 0 && v < precision {
		value /= prime
		v++
	}

	return v
}

func powUint64(base, exponent uint64) uint64 {
	result := uint64(1)

	for exponent > 0 {
		if exponent&1 == 1 {
			result *= base
		}

		exponent >>= 1

		if exponent > 0 {
			base *= base
		}
	}

	return result
}

func determinantMod(
	a, b, c, d uint64,
	modulus uint64,
) uint64 {
	ad := new(big.Int).Mul(
		new(big.Int).SetUint64(a),
		new(big.Int).SetUint64(d),
	)

	bc := new(big.Int).Mul(
		new(big.Int).SetUint64(b),
		new(big.Int).SetUint64(c),
	)

	det := new(big.Int).Sub(ad, bc)
	det.Mod(det, new(big.Int).SetUint64(modulus))

	return det.Uint64()
}

func signedMod(value int64, modulus uint64) uint64 {
	if value >= 0 {
		return uint64(value) % modulus
	}

	magnitude := uint64(-(value + 1)) + 1
	remainder := magnitude % modulus

	if remainder == 0 {
		return 0
	}

	return modulus - remainder
}

// multiplyMatricesMod multiplies two row-major 2x2 matrices
// modulo the supplied modulus.
func multiplyMatricesMod(
	a, b [4]uint64,
	modulus uint64,
) [4]uint64 {
	mul := func(x, y uint64) uint64 {
		result := new(big.Int).Mul(
			new(big.Int).SetUint64(x),
			new(big.Int).SetUint64(y),
		)

		result.Mod(
			result,
			new(big.Int).SetUint64(modulus),
		)

		return result.Uint64()
	}

	add := func(x, y uint64) uint64 {
		result := new(big.Int).Add(
			new(big.Int).SetUint64(x),
			new(big.Int).SetUint64(y),
		)

		result.Mod(
			result,
			new(big.Int).SetUint64(modulus),
		)

		return result.Uint64()
	}

	return [4]uint64{
		add(mul(a[0], b[0]), mul(a[1], b[2])),
		add(mul(a[0], b[1]), mul(a[1], b[3])),
		add(mul(a[2], b[0]), mul(a[3], b[2])),
		add(mul(a[2], b[1]), mul(a[3], b[3])),
	}
}

func minUint64(a, b uint64) uint64 {
	if a < b {
		return a
	}

	return b
}
