
package bruhat_tits

import (
	"errors"
	"fmt"
	"math/big"

	"isokey-math/internal/algebra"
)

var (
	ErrInvalidEmbedding = errors.New("invalid local quaternion embedding")
	ErrHenselLift       = errors.New("p-adic Hensel lift failed")
	ErrEmbeddingNorm    = errors.New("embedding determinant does not equal quaternion norm")
	ErrEmbeddingPrime   = errors.New("embedding prime must be 1 modulo 4")
)

// LocalMatrix2 represents a 2x2 matrix over Z/p^N Z.
//
// Entries are canonical residues modulo p^N.
type LocalMatrix2 struct {
	A uint64
	B uint64
	C uint64
	D uint64
}

// Embedding represents the local splitting:
//
//     (-1,-1)_Q tensor Q_p ~= M_2(Q_p)
//
// using a finite-precision square root of -1.
//
// Epsilon satisfies:
//
//     Epsilon^2 = -1 mod p^Precision
type Embedding struct {
	Prime     uint64
	Precision uint64
	Epsilon   uint64
	Modulus   uint64
}

// NewEmbedding constructs the local quaternion embedding.
//
// The prime must satisfy:
//
//     p = 1 mod 4
//
// The square root of -1 is lifted from F_p to Z/p^N Z
// using Hensel's lemma.
func NewEmbedding(prime, precision uint64) (Embedding, error) {
	if !algebra.IsPrime(prime) {
		return Embedding{}, ErrInvalidPrime
	}

	if prime%4 != 1 {
		return Embedding{}, ErrEmbeddingPrime
	}

	if precision == 0 {
		return Embedding{}, ErrInvalidPrecision
	}

	modulus, err := pAdicModulus(prime, precision)
	if err != nil {
		return Embedding{}, err
	}

	epsilon, ok, err := algebra.SqrtModPrime(
		prime-1,
		prime,
	)
	if err != nil {
		return Embedding{}, err
	}

	if !ok {
		return Embedding{}, ErrInvalidEmbedding
	}

	epsilon, err = henselLiftSqrtMinusOne(
		prime,
		precision,
		epsilon,
	)
	if err != nil {
		return Embedding{}, err
	}

	result := Embedding{
		Prime:     prime,
		Precision: precision,
		Epsilon:   epsilon,
		Modulus:   modulus,
	}

	if !result.Verify() {
		return Embedding{}, ErrInvalidEmbedding
	}

	return result, nil
}

// Embed maps a Hamilton quaternion into a local 2x2 matrix.
//
// The representation is:
//
//     a+bi+cj+dk ->
//
//     [ a+bε   c+dε ]
//     [ -c+dε  a-bε ]
//
// where ε² = -1 modulo p^N.
func (e Embedding) Embed(
	q algebra.Quaternion,
) (LocalMatrix2, error) {
	if !e.Verify() {
		return LocalMatrix2{}, ErrInvalidEmbedding
	}

	a := embeddingSignedMod(q.A, e.Modulus)
	b := embeddingSignedMod(q.B, e.Modulus)
	c := embeddingSignedMod(q.C, e.Modulus)
	d := embeddingSignedMod(q.D, e.Modulus)

	eb := mulMod(aValue(e.Epsilon), b, e.Modulus)
	ed := mulMod(e.Epsilon, d, e.Modulus)

	return LocalMatrix2{
		A: addMod(a, eb, e.Modulus),
		B: addMod(c, ed, e.Modulus),
		C: addMod(
			negMod(c, e.Modulus),
			ed,
			e.Modulus,
		),
		D: subMod(a, eb, e.Modulus),
	}, nil
}

// Determinant returns the determinant modulo p^N.
func (m LocalMatrix2) Determinant(
	modulus uint64,
) uint64 {
	return determinantMod(
		m.A,
		m.B,
		m.C,
		m.D,
		modulus,
	)
}

// Mul multiplies two local matrices modulo p^N.
func (m LocalMatrix2) Mul(
	n LocalMatrix2,
	modulus uint64,
) LocalMatrix2 {
	return LocalMatrix2{
		A: addMod(
			mulMod(m.A, n.A, modulus),
			mulMod(m.B, n.C, modulus),
			modulus,
		),
		B: addMod(
			mulMod(m.A, n.B, modulus),
			mulMod(m.B, n.D, modulus),
			modulus,
		),
		C: addMod(
			mulMod(m.C, n.A, modulus),
			mulMod(m.D, n.C, modulus),
			modulus,
		),
		D: addMod(
			mulMod(m.C, n.B, modulus),
			mulMod(m.D, n.D, modulus),
			modulus,
		),
	}
}

// Verify checks the defining local splitting relation:
//
//     Epsilon^2 + 1 = 0 mod p^N
func (e Embedding) Verify() bool {
	if e.Prime < 2 || e.Precision == 0 {
		return false
	}

	if !algebra.IsPrime(e.Prime) || e.Prime%4 != 1 {
		return false
	}

	modulus, err := pAdicModulus(
		e.Prime,
		e.Precision,
	)
	if err != nil || modulus != e.Modulus {
		return false
	}

	if e.Epsilon >= modulus {
		return false
	}

	square := mulMod(
		e.Epsilon,
		e.Epsilon,
		modulus,
	)

	return addMod(square, 1, modulus) == 0
}

// VerifyNorm verifies:
//
//     det(Embed(q)) = Norm(q) mod p^N
func (e Embedding) VerifyNorm(
	q algebra.Quaternion,
) bool {
	matrix, err := e.Embed(q)
	if err != nil {
		return false
	}

	determinant := matrix.Determinant(e.Modulus)

	norm := q.Norm()
	norm.Mod(
		norm,
		new(big.Int).SetUint64(e.Modulus),
	)

	return determinant == norm.Uint64()
}

// VerifyGenerators checks the norm identity for an entire
// collection of Hamilton quaternion generators.
func (e Embedding) VerifyGenerators(
	generators []algebra.Quaternion,
) error {
	if !e.Verify() {
		return ErrInvalidEmbedding
	}

	for i, generator := range generators {
		if !e.VerifyNorm(generator) {
			return fmt.Errorf(
				"%w: generator %d: %+v",
				ErrEmbeddingNorm,
				i,
				generator,
			)
		}
	}

	return nil
}

// henselLiftSqrtMinusOne lifts an initial square root of -1
// modulo p to a square root modulo p^precision.
//
// At each step:
//
//     x_(n+1) = x_n + t*p^n
//
// where t is chosen so that:
//
//     x_(n+1)^2 + 1 = 0 mod p^(n+1).
func henselLiftSqrtMinusOne(
	prime uint64,
	precision uint64,
	initial uint64,
) (uint64, error) {
	if precision == 0 {
		return 0, ErrInvalidPrecision
	}

	x := initial % prime

	if addMod(
		mulMod(x, x, prime),
		1,
		prime,
	) != 0 {
		return 0, ErrHenselLift
	}

	currentModulus := prime

	for k := uint64(1); k < precision; k++ {
		// Calculate x^2 + 1 exactly.
		xSquared := new(big.Int).Mul(
			new(big.Int).SetUint64(x),
			new(big.Int).SetUint64(x),
		)

		xSquared.Add(xSquared, big.NewInt(1))

		// This must be divisible by p^k.
		divisor := new(big.Int).SetUint64(currentModulus)

		quotient := new(big.Int)
		remainder := new(big.Int)

		quotient.QuoRem(
			xSquared,
			divisor,
			remainder,
		)

		if remainder.Sign() != 0 {
			return 0, ErrHenselLift
		}

		// Derivative: f'(x) = 2x mod p.
		derivative := mulMod(
			2%prime,
			x%prime,
			prime,
		)

		inverse := new(big.Int).ModInverse(
			new(big.Int).SetUint64(derivative),
			new(big.Int).SetUint64(prime),
		)

		if inverse == nil {
			return 0, ErrHenselLift
		}

		// t = -quotient * (2x)^(-1) mod p.
		qMod := new(big.Int).Mod(
			quotient,
			new(big.Int).SetUint64(prime),
		)

		t := new(big.Int).Mul(qMod, inverse)
		t.Neg(t)
		t.Mod(t, new(big.Int).SetUint64(prime))

		// x_new = x + t*p^k.
		increment := new(big.Int).Mul(
			t,
			divisor,
		)

		xBig := new(big.Int).Add(
			new(big.Int).SetUint64(x),
			increment,
		)

		nextModulus := new(big.Int).Mul(
			divisor,
			new(big.Int).SetUint64(prime),
		)

		xBig.Mod(xBig, nextModulus)

		if !xBig.IsUint64() || !nextModulus.IsUint64() {
			return 0, ErrHenselLift
		}

		x = xBig.Uint64()
		currentModulus = nextModulus.Uint64()
	}

	modulus, err := pAdicModulus(prime, precision)
	if err != nil {
		return 0, err
	}

	if addMod(
		mulMod(x, x, modulus),
		1,
		modulus,
	) != 0 {
		return 0, ErrHenselLift
	}

	return x, nil
}

func embeddingSignedMod(
	value int64,
	modulus uint64,
) uint64 {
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

func addMod(a, b, modulus uint64) uint64 {
	result := new(big.Int).Add(
		new(big.Int).SetUint64(a),
		new(big.Int).SetUint64(b),
	)

	result.Mod(
		result,
		new(big.Int).SetUint64(modulus),
	)

	return result.Uint64()
}

func subMod(a, b, modulus uint64) uint64 {
	result := new(big.Int).Sub(
		new(big.Int).SetUint64(a),
		new(big.Int).SetUint64(b),
	)

	result.Mod(
		result,
		new(big.Int).SetUint64(modulus),
	)

	return result.Uint64()
}

func negMod(a, modulus uint64) uint64 {
	if a == 0 {
		return 0
	}

	return modulus - a
}

func mulMod(a, b, modulus uint64) uint64 {
	result := new(big.Int).Mul(
		new(big.Int).SetUint64(a),
		new(big.Int).SetUint64(b),
	)

	result.Mod(
		result,
		new(big.Int).SetUint64(modulus),
	)

	return result.Uint64()
}

// aValue is an identity helper for keeping the embedding
// arithmetic expressions explicit.
func aValue(value uint64) uint64 {
	return value
}
