package lps

import (
	"fmt"

	"isokey-math/internal/algebra"
)

type Matrix2 struct {
	A uint64
	B uint64
	C uint64
	D uint64
}

func (m Matrix2) Mul(n Matrix2, f algebra.Field) Matrix2 {
	return Matrix2{
		A: f.Add(f.Mul(m.A, n.A), f.Mul(m.B, n.C)),
		B: f.Add(f.Mul(m.A, n.B), f.Mul(m.B, n.D)),
		C: f.Add(f.Mul(m.C, n.A), f.Mul(m.D, n.C)),
		D: f.Add(f.Mul(m.C, n.B), f.Mul(m.D, n.D)),
	}
}

func (m Matrix2) Det(f algebra.Field) uint64 {
	return f.Sub(f.Mul(m.A, m.D), f.Mul(m.B, m.C))
}

type Reduction struct {
	field   algebra.Field
	epsilon uint64
}

func NewReduction(q uint64) (Reduction, error) {
	if !algebra.IsPrime(q) || q%4 != 1 {
		return Reduction{}, fmt.Errorf("q must be prime and congruent to 1 modulo 4")
	}

	field, err := algebra.NewField(q)
	if err != nil {
		return Reduction{}, err
	}

	epsilon, ok, err := algebra.SqrtModPrime(q-1, q)
	if err != nil {
		return Reduction{}, err
	}
	if !ok {
		return Reduction{}, fmt.Errorf("no square root of -1 found modulo q")
	}

	if field.Mul(epsilon, epsilon) != q-1 {
		return Reduction{}, fmt.Errorf("invalid square root of -1")
	}

	return Reduction{field: field, epsilon: epsilon}, nil
}

func (r Reduction) Modulus() uint64 {
	return r.field.Modulus()
}

func (r Reduction) Epsilon() uint64 {
	return r.epsilon
}

func signedElement(x int64, f algebra.Field) uint64 {
	m := f.Modulus()

	if x >= 0 {
		return uint64(x) % m
	}

	// Avoid negating MinInt64 directly.
	magnitude := uint64(-(x + 1)) + 1
	remainder := magnitude % m
	if remainder == 0 {
		return 0
	}
	return m - remainder
}

func (r Reduction) Map(q algebra.Quaternion) Matrix2 {
	f := r.field

	a := signedElement(q.A, f)
	b := signedElement(q.B, f)
	c := signedElement(q.C, f)
	d := signedElement(q.D, f)

	eb := f.Mul(r.epsilon, b)
	ed := f.Mul(r.epsilon, d)

	return Matrix2{
		A: f.Add(a, eb),
		B: f.Add(c, ed),
		C: f.Add(f.Neg(c), ed),
		D: f.Sub(a, eb),
	}
}

// VerifyNorm checks that the matrix determinant equals the
// quaternion norm modulo the reduction prime.
func (r Reduction) VerifyNorm(q algebra.Quaternion) bool {
	norm := newModNorm(q, r.field)
	return r.Map(q).Det(r.field) == norm
}

func newModNorm(q algebra.Quaternion, f algebra.Field) uint64 {
	a := signedElement(q.A, f)
	b := signedElement(q.B, f)
	c := signedElement(q.C, f)
	d := signedElement(q.D, f)

	n := f.Mul(a, a)
	n = f.Add(n, f.Mul(b, b))
	n = f.Add(n, f.Mul(c, c))
	n = f.Add(n, f.Mul(d, d))
	return n
}