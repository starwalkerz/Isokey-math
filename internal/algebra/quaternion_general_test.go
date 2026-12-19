
package algebra

import (
	"errors"
	"math/big"
	"testing"
)

func testGeneralAlgebra(t *testing.T) GeneralAlgebra {
	t.Helper()

	algebra, err := NewGeneralAlgebraInt(1, 1)
	if err != nil {
		t.Fatalf("NewGeneralAlgebraInt: %v", err)
	}

	return algebra
}

func testHurwitzBasis() [4]GeneralQuaternion {
	return [4]GeneralQuaternion{
		GeneralQuaternionInt(1, 0, 0, 0),
		GeneralQuaternionInt(0, 1, 0, 0),
		GeneralQuaternionInt(0, 0, 1, 0),
		NewGeneralQuaternion(
			big.NewRat(1, 2),
			big.NewRat(1, 2),
			big.NewRat(1, 2),
			big.NewRat(1, 2),
		),
	}
}

func TestGeneralAlgebraConstruction(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	a, b := algebra.Parameters()

	if a.Cmp(big.NewInt(1)) != 0 {
		t.Fatalf("expected A=1, got %s", a)
	}

	if b.Cmp(big.NewInt(1)) != 0 {
		t.Fatalf("expected B=1, got %s", b)
	}
}

func TestGeneralAlgebraRejectsInvalidParameters(t *testing.T) {
	tests := []struct {
		name string
		a    *big.Int
		b    *big.Int
		want error
	}{
		{
			name: "nil A",
			a:    nil,
			b:    big.NewInt(1),
			want: ErrNilQuaternionParameter,
		},
		{
			name: "nil B",
			a:    big.NewInt(1),
			b:    nil,
			want: ErrNilQuaternionParameter,
		},
		{
			name: "zero A",
			a:    big.NewInt(0),
			b:    big.NewInt(1),
			want: ErrInvalidQuaternionParameters,
		},
		{
			name: "negative B",
			a:    big.NewInt(1),
			b:    big.NewInt(-1),
			want: ErrInvalidQuaternionParameters,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewGeneralAlgebra(test.a, test.b)

			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
		})
	}
}

func TestQuaternionGeneratorRelations(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	i := algebra.I()
	j := algebra.J()
	k := algebra.K()

	minusOne := GeneralQuaternionInt(-1, 0, 0, 0)

	// i² = -1
	if got := algebra.Mul(i, i); !got.Equal(minusOne) {
		t.Fatalf("i²: expected -1, got %+v", got)
	}

	// j² = -1
	if got := algebra.Mul(j, j); !got.Equal(minusOne) {
		t.Fatalf("j²: expected -1, got %+v", got)
	}

	// ij = k
	if got := algebra.Mul(i, j); !got.Equal(k) {
		t.Fatalf("ij: expected k, got %+v", got)
	}

	// ji = -k
	if got := algebra.Mul(j, i); !got.Equal(
		GeneralQuaternionInt(0, 0, 0, -1),
	) {
		t.Fatalf("ji: expected -k, got %+v", got)
	}

	// k² = -1
	if got := algebra.Mul(k, k); !got.Equal(minusOne) {
		t.Fatalf("k²: expected -1, got %+v", got)
	}
}

func TestGeneralQuaternionMultiplication(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	x := GeneralQuaternionInt(1, 2, 3, 4)
	y := GeneralQuaternionInt(5, 6, 7, 8)

	// Independently calculated Hamilton product:
	//
	// scalar = 1*5 - 2*6 - 3*7 - 4*8 = -60
	// i      = 1*6 + 2*5 + 3*8 - 4*7 = 12
	// j      = 1*7 - 2*8 + 3*5 + 4*6 = 30
	// k      = 1*8 + 2*7 - 3*6 + 4*5 = 24
	expected := GeneralQuaternionInt(-60, 12, 30, 24)

	got := algebra.Mul(x, y)

	if !got.Equal(expected) {
		t.Fatalf("product mismatch: got %+v, want %+v", got, expected)
	}
}

func TestGeneralQuaternionConjugation(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	q := GeneralQuaternionInt(1, 2, 3, 4)

	expected := GeneralQuaternionInt(1, -2, -3, -4)

	if got := algebra.Conj(q); !got.Equal(expected) {
		t.Fatalf("conjugation mismatch")
	}

	// Conjugation is an involution.
	doubleConjugate := algebra.Conj(algebra.Conj(q))

	if !doubleConjugate.Equal(q) {
		t.Fatalf("double conjugation must recover original element")
	}
}

func TestGeneralQuaternionNorm(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	q := GeneralQuaternionInt(1, 2, 3, 4)

	// 1² + 2² + 3² + 4² = 30
	expected := big.NewRat(30, 1)

	if got := algebra.Norm(q); got.Cmp(expected) != 0 {
		t.Fatalf("norm mismatch: got %s, want %s", got, expected)
	}

	// q * conjugate(q) = N(q)
	product := algebra.Mul(q, algebra.Conj(q))

	expectedQuaternion := GeneralQuaternionInt(30, 0, 0, 0)

	if !product.Equal(expectedQuaternion) {
		t.Fatalf("q * conjugate(q) != N(q)")
	}
}

func TestGeneralQuaternionTrace(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	q := GeneralQuaternionInt(3, 2, 1, 4)

	expected := big.NewRat(6, 1)

	if got := algebra.Trace(q); got.Cmp(expected) != 0 {
		t.Fatalf("trace mismatch: got %s, want %s", got, expected)
	}
}

func TestGeneralQuaternionAssociativity(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	x := GeneralQuaternionInt(1, 2, 3, 4)
	y := GeneralQuaternionInt(2, 3, 5, 7)
	z := GeneralQuaternionInt(3, 1, 4, 2)

	left := algebra.Mul(
		algebra.Mul(x, y),
		z,
	)

	right := algebra.Mul(
		x,
		algebra.Mul(y, z),
	)

	if !left.Equal(right) {
		t.Fatalf("quaternion multiplication is not associative")
	}
}

func TestGeneralQuaternionNormMultiplicativity(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	x := GeneralQuaternionInt(1, 2, 3, 4)
	y := GeneralQuaternionInt(2, 3, 5, 7)

	product := algebra.Mul(x, y)

	left := algebra.Norm(product)

	right := new(big.Rat).Mul(
		algebra.Norm(x),
		algebra.Norm(y),
	)

	if left.Cmp(right) != 0 {
		t.Fatalf(
			"norm multiplicativity failed: got %s, want %s",
			left,
			right,
		)
	}
}

func TestGeneralQuaternionTraceCyclicity(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	x := GeneralQuaternionInt(1, 2, 3, 4)
	y := GeneralQuaternionInt(5, 6, 7, 8)

	left := algebra.Trace(algebra.Mul(x, y))
	right := algebra.Trace(algebra.Mul(y, x))

	if left.Cmp(right) != 0 {
		t.Fatalf("reduced trace is not cyclic")
	}
}

func TestGeneralQuaternionInverse(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	q := GeneralQuaternionInt(1, 2, 3, 4)

	inverse, err := algebra.Inverse(q)
	if err != nil {
		t.Fatalf("inverse: %v", err)
	}

	identity := algebra.One()

	left := algebra.Mul(q, inverse)
	right := algebra.Mul(inverse, q)

	if !left.Equal(identity) {
		t.Fatalf("q * inverse(q) != 1")
	}

	if !right.Equal(identity) {
		t.Fatalf("inverse(q) * q != 1")
	}
}

func TestGeneralQuaternionInverseZero(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	_, err := algebra.Inverse(algebra.Zero())

	if !errors.Is(err, ErrDivisionByZero) {
		t.Fatalf("expected division by zero, got %v", err)
	}
}

func TestGeneralQuaternionNontrivialParameters(t *testing.T) {
	algebra, err := NewGeneralAlgebraInt(2, 3)
	if err != nil {
		t.Fatal(err)
	}

	i := algebra.I()
	j := algebra.J()

	// i² = -2
	if got := algebra.Mul(i, i); !got.Equal(
		GeneralQuaternionInt(-2, 0, 0, 0),
	) {
		t.Fatalf("incorrect i² for (-2,-3)")
	}

	// j² = -3
	if got := algebra.Mul(j, j); !got.Equal(
		GeneralQuaternionInt(-3, 0, 0, 0),
	) {
		t.Fatalf("incorrect j² for (-2,-3)")
	}

	// Norm(1+i+j+k) = 1+2+3+6 = 12
	q := GeneralQuaternionInt(1, 1, 1, 1)

	if got := algebra.Norm(q); got.Cmp(big.NewRat(12, 1)) != 0 {
		t.Fatalf("incorrect generalized norm: %s", got)
	}
}

func TestGeneralQuaternionDefensiveCopies(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	original := big.NewRat(1, 2)

	q := NewGeneralQuaternion(
		original,
		nil,
		nil,
		nil,
	)

	original.SetInt64(99)

	if q.C[0].Cmp(big.NewRat(1, 2)) != 0 {
		t.Fatalf("constructor did not copy coefficient")
	}

	a, _ := algebra.Parameters()

	a.SetInt64(99)

	updatedA, _ := algebra.Parameters()

	if updatedA.Cmp(big.NewInt(1)) != 0 {
		t.Fatalf("parameter accessor exposed internal state")
	}
}

func TestHurwitzOrderConstruction(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	order, err := NewOrder(algebra, testHurwitzBasis())
	if err != nil {
		t.Fatalf("failed to construct Hurwitz order: %v", err)
	}

	if order.Lattice.Denominator().Cmp(big.NewInt(2)) != 0 {
		t.Fatalf("expected normalized denominator 2")
	}
}

func TestHurwitzOrderDiscriminant(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	order, err := NewOrder(algebra, testHurwitzBasis())
	if err != nil {
		t.Fatal(err)
	}

	discriminant, err := order.AbsoluteDiscriminant()
	if err != nil {
		t.Fatal(err)
	}

	// The Hamilton quaternion algebra is split at every finite
	// place, so its algebra discriminant is 1.
	//
	// The Hurwitz maximal order has reduced-trace discriminant 1.
	if discriminant.Cmp(big.NewInt(1)) != 0 {
		t.Fatalf(
			"expected Hurwitz discriminant 1, got %s",
			discriminant,
		)
	}

	maximal, err := order.IsMaximalDiscriminant(big.NewInt(1))
	if err != nil {
		t.Fatal(err)
	}

	if !maximal {
		t.Fatalf("expected maximal discriminant condition")
	}
}

func TestIntegralLatticeCanonicalHNF(t *testing.T) {
	basis := testHurwitzBasis()

	first, err := NewIntegralLattice(basis)
	if err != nil {
		t.Fatal(err)
	}

	// Permute the input generators without changing the lattice.
	permuted := [4]GeneralQuaternion{
		basis[2],
		basis[0],
		basis[3],
		basis[1],
	}

	second, err := NewIntegralLattice(permuted)
	if err != nil {
		t.Fatal(err)
	}

	if !first.Equal(second) {
		t.Fatalf("equivalent lattices did not normalize identically")
	}
}

func TestIntegralLatticeMembership(t *testing.T) {
	lattice, err := NewIntegralLattice(testHurwitzBasis())
	if err != nil {
		t.Fatal(err)
	}

	// Every basis element belongs to its lattice.
	for i, q := range lattice.Basis() {
		if err := lattice.Contains(q); err != nil {
			t.Fatalf("basis element %d not contained: %v", i, err)
		}
	}

	// The identity belongs to the Hurwitz order.
	if err := lattice.Contains(GeneralQuaternionInt(1, 0, 0, 0)); err != nil {
		t.Fatalf("identity not contained: %v", err)
	}

	// A quaternion with coefficient 1/3 does not belong to
	// this particular lattice.
	outside := NewGeneralQuaternion(
		big.NewRat(1, 3),
		big.NewRat(0, 1),
		big.NewRat(0, 1),
		big.NewRat(0, 1),
	)

	if err := lattice.Contains(outside); !errors.Is(err, ErrNotInLattice) {
		t.Fatalf("expected non-membership, got %v", err)
	}
}

func TestScalarMultipleIdeal(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	order, err := NewOrder(algebra, testHurwitzBasis())
	if err != nil {
		t.Fatal(err)
	}

	var scaled [4]GeneralQuaternion

	for i, q := range order.Lattice.Basis() {
		scaled[i] = algebra.Scale(q, big.NewRat(2, 1))
	}

	ideal, err := NewLeftIdeal(order, scaled)
	if err != nil {
		t.Fatalf("failed to construct 2O: %v", err)
	}

	index, err := ideal.Index()
	if err != nil {
		t.Fatal(err)
	}

	if index.Cmp(big.NewInt(16)) != 0 {
		t.Fatalf("expected ideal index 16, got %s", index)
	}

	norm, err := ideal.Norm()
	if err != nil {
		t.Fatal(err)
	}

	if norm.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("expected ideal norm 4, got %s", norm)
	}
}

func TestZeroQuaternion(t *testing.T) {
	algebra := testGeneralAlgebra(t)

	zero := algebra.Zero()

	if !zero.IsZero() {
		t.Fatalf("zero quaternion not recognized")
	}

	if algebra.Norm(zero).Sign() != 0 {
		t.Fatalf("zero quaternion has nonzero norm")
	}

	if algebra.Trace(zero).Sign() != 0 {
		t.Fatalf("zero quaternion has nonzero trace")
	}
}
