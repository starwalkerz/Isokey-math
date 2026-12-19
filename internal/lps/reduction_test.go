package lps

import (
	"testing"

	"isokey-math/internal/algebra"
)

func TestReductionSquareRootOfMinusOne(t *testing.T) {
	r, err := NewReduction(13)
	if err != nil {
		t.Fatal(err)
	}

	f, _ := algebra.NewField(13)
	if f.Mul(r.Epsilon(), r.Epsilon()) != 12 {
		t.Fatal("epsilon squared is not -1 modulo 13")
	}
}

func TestReductionDeterminantEqualsNorm(t *testing.T) {
	r, err := NewReduction(13)
	if err != nil {
		t.Fatal(err)
	}

	generators, err := LPSGenerators(5)
	if err != nil {
		t.Fatal(err)
	}

	for _, g := range generators {
		if !r.VerifyNorm(g) {
			t.Errorf("determinant/norm mismatch for %+v", g)
		}
	}
}

func TestQuaternionReductionHomomorphism(t *testing.T) {
	r, err := NewReduction(13)
	if err != nil {
		t.Fatal(err)
	}

	f, _ := algebra.NewField(13)

	x := algebra.Quaternion{A: 1, B: 2, C: 4, D: 2}
	y := algebra.Quaternion{A: 3, B: -2, C: 2, D: 4}

	xy, err := x.Mul(y)
	if err != nil {
		t.Fatal(err)
	}

	left := r.Map(xy)
	right := r.Map(x).Mul(r.Map(y), f)

	if left != right {
		t.Fatalf("homomorphism failed: left=%+v right=%+v", left, right)
	}
}