
package bruhat_tits

import (
	"errors"
	"testing"
)

func TestCompareHomothetyEquivalentBases(t *testing.T) {
	l1, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	l2, err := NewLattice(
		3, 8,
		1, 1,
		0, 1,
	)
	if err != nil {
		t.Fatal(err)
	}

	equal, err := l1.CompareHomothety(l2)
	if err != nil {
		t.Fatal(err)
	}

	if !equal {
		t.Fatal("unimodularly equivalent lattices must be homothetic")
	}
}

func TestCompareHomothetyIgnoresScale(t *testing.T) {
	l1, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	l2 := l1
	l2.Scale += 7

	equal, err := l1.CompareHomothety(l2)
	if err != nil {
		t.Fatal(err)
	}

	if !equal {
		t.Fatal("different scalar powers must represent the same vertex")
	}
}

func TestCompareHomothetyDistinguishesLattices(t *testing.T) {
	l1, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	l2, err := NewLattice(
		3, 8,
		1, 0,
		0, 3,
	)
	if err != nil {
		t.Fatal(err)
	}

	equal, err := l1.CompareHomothety(l2)
	if err != nil {
		t.Fatal(err)
	}

	if equal {
		t.Fatal("index-p sublattice must not represent the root vertex")
	}
}

func TestCompareHomothetyIndexPNeighbors(t *testing.T) {
	const prime = uint64(3)

	root, err := IdentityLattice(prime, 8)
	if err != nil {
		t.Fatal(err)
	}

	neighbors, err := root.IndexPNeighbors()
	if err != nil {
		t.Fatal(err)
	}

	if len(neighbors) != int(prime+1) {
		t.Fatalf(
			"expected %d neighbors, got %d",
			prime+1,
			len(neighbors),
		)
	}

	for i, neighbor := range neighbors {
		equal, err := root.CompareHomothety(neighbor.Lattice)
		if err != nil {
			t.Fatalf("neighbor %d: %v", i, err)
		}

		if equal {
			t.Errorf("neighbor %d incorrectly equals root", i)
		}
	}

	for i := range neighbors {
		for j := i + 1; j < len(neighbors); j++ {
			equal, err := neighbors[i].Lattice.CompareHomothety(
				neighbors[j].Lattice,
			)
			if err != nil {
				t.Fatalf(
					"comparison %d/%d: %v",
					i,
					j,
					err,
				)
			}

			if equal {
				t.Errorf(
					"neighbors %d and %d represent the same vertex",
					i,
					j,
				)
			}
		}
	}
}

func TestCompareHomothetyInsufficientPrecision(t *testing.T) {
	l1, err := IdentityLattice(3, 2)
	if err != nil {
		t.Fatal(err)
	}

	// This representative is valid at precision 5,
	// but all entries vanish modulo the shared precision 2.
	l2 := Lattice{
		Prime:     3,
		Precision: 5,
		A:         9,
		B:         0,
		C:         0,
		D:         9,
		Scale:     0,
	}

	if !l2.Verify() {
		t.Fatal("test lattice must be valid at its own precision")
	}

	equal, err := l1.CompareHomothety(l2)

	if equal {
		t.Fatal("comparison must not claim homothety")
	}

	if !errors.Is(err, ErrInsufficientPrec) {
		t.Fatalf(
			"expected ErrInsufficientPrec, got %v",
			err,
		)
	}
}

func TestCompareHomothetyRejectsDifferentPrimes(t *testing.T) {
	l1, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	l2, err := IdentityLattice(5, 8)
	if err != nil {
		t.Fatal(err)
	}

	equal, err := l1.CompareHomothety(l2)

	if equal {
		t.Fatal("different p-adic fields cannot be homothetic")
	}

	if !errors.Is(err, ErrInvalidPrime) {
		t.Fatalf("expected ErrInvalidPrime, got %v", err)
	}
}

func TestCompareHomothetyRejectsInvalidLattice(t *testing.T) {
	l1, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	l2 := Lattice{}

	equal, err := l1.CompareHomothety(l2)

	if equal {
		t.Fatal("invalid lattice must not compare as homothetic")
	}

	if !errors.Is(err, ErrInvalidLattice) {
		t.Fatalf("expected ErrInvalidLattice, got %v", err)
	}
}
