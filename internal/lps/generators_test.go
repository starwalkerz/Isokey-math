package lps

import (
	"testing"

	"isokey-math/internal/algebra"
)

func TestLPSGeneratorCountAndNorm(t *testing.T) {
	for _, p := range []uint64{5, 13, 17, 29, 37, 41} {
		generators, err := LPSGenerators(p)
		if err != nil {
			t.Fatalf("p=%d: %v", p, err)
		}

		if uint64(len(generators)) != p+1 {
			t.Fatalf("p=%d: got %d generators, want %d",
				p, len(generators), p+1)
		}

		for _, g := range generators {
			if g.A <= 0 || g.A%2 != 1 {
				t.Errorf("invalid scalar coordinate: %+v", g)
			}
			if g.B%2 != 0 || g.C%2 != 0 || g.D%2 != 0 {
				t.Errorf("non-even imaginary coordinate: %+v", g)
			}
			if g.Norm().Uint64() != p {
				t.Errorf("invalid norm for %+v", g)
			}
		}
	}
}

func TestLPSGeneratorConjugateClosure(t *testing.T) {
	generators, err := LPSGenerators(13)
	if err != nil {
		t.Fatal(err)
	}

	set := make(map[algebra.Quaternion]bool)
	for _, g := range generators {
		set[g] = true
	}

	for _, g := range generators {
		conjugate, err := g.Conjugate()
		if err != nil {
			t.Fatal(err)
		}
		if !set[conjugate] {
			t.Errorf("generator set is not conjugate-closed: %+v", g)
		}
	}
}