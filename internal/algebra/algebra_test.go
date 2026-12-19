package algebra

import (
	"math/big"
	"testing"
)

func TestPrimeField(t *testing.T) {
	f, err := NewField(101)
	if err != nil {
		t.Fatal(err)
	}

	if got := f.Add(99, 5); got != 3 {
		t.Fatalf("Add: got %d, want 3", got)
	}

	if got := f.Mul(37, 89); got != 61 {
		t.Fatalf("Mul: got %d, want 61", got)
	}

	inv, err := f.Inv(7)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Mul(7, inv); got != 1 {
		t.Fatalf("inverse check: got %d, want 1", got)
	}

	if _, err := f.Inv(0); err != ErrDivisionByZero {
		t.Fatalf("expected division-by-zero error, got %v", err)
	}
}

func TestLegendreSymbol(t *testing.T) {
	f, _ := NewField(13)

	tests := []struct {
		value uint64
		want  int
	}{
		{0, 0},
		{1, 1},
		{4, 1},
		{5, -1},
		{12, -1},
	}

	for _, test := range tests {
		got, err := f.LegendreSymbol(test.value)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("LegendreSymbol(%d): got %d, want %d",
				test.value, got, test.want)
		}
	}
}

func TestHamiltonMultiplication(t *testing.T) {
	i := Quaternion{B: 1}
	j := Quaternion{C: 1}
	k := Quaternion{D: 1}

	ij, err := i.Mul(j)
	if err != nil {
		t.Fatal(err)
	}
	if ij != k {
		t.Fatalf("i*j: got %+v, want %+v", ij, k)
	}

	ji, err := j.Mul(i)
	if err != nil {
		t.Fatal(err)
	}
	if ji != (Quaternion{D: -1}) {
		t.Fatalf("j*i: got %+v, want -k", ji)
	}
}

func TestQuaternionNormMultiplicative(t *testing.T) {
	x := Quaternion{A: 1, B: 2, C: 3, D: 4}
	y := Quaternion{A: 2, B: -1, C: 1, D: 3}

	product, err := x.Mul(y)
	if err != nil {
		t.Fatal(err)
	}

	left := product.Norm()
	right := new(big.Int).Mul(x.Norm(), y.Norm())

	if left.Cmp(right) != 0 {
		t.Fatalf("norm multiplicativity failed: %s != %s", left, right)
	}
}

func TestQuaternionConjugate(t *testing.T) {
	q := Quaternion{A: 2, B: 3, C: -4, D: 5}

	conjugate, err := q.Conjugate()
	if err != nil {
		t.Fatal(err)
	}

	product, err := q.Mul(conjugate)
	if err != nil {
		t.Fatal(err)
	}

	want := q.Norm()
	if product != (Quaternion{A: want.Int64()}) {
		t.Fatalf("q*conjugate(q): got %+v, want scalar %s", product, want)
	}
}

func TestQuaternionOverflow(t *testing.T) {
	q := Quaternion{A: 1 << 62, B: 1 << 62}
	_, err := q.Mul(q)
	if err != ErrQuaternionOverflow {
		t.Fatalf("expected overflow error, got %v", err)
	}
}

func TestIsPrime(t *testing.T) {
	tests := []struct {
		value uint64
		want  bool
	}{
		{0, false},
		{1, false},
		{2, true},
		{3, true},
		{4, false},
		{97, true},
		{99, false},
	}

	for _, test := range tests {
		if got := IsPrime(test.value); got != test.want {
			t.Errorf("IsPrime(%d): got %v, want %v",
				test.value, got, test.want)
		}
	}
}