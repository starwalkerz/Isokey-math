
package bruhat_tits

import (
	"errors"
	"testing"
)

func TestIndexPNeighborsCount(t *testing.T) {
	tests := []struct {
		prime uint64
		count int
	}{
		{2, 3},
		{3, 4},
		{5, 6},
		{7, 8},
	}

	for _, test := range tests {
		root, err := IdentityLattice(test.prime, 4)
		if err != nil {
			t.Fatalf("IdentityLattice(%d): %v", test.prime, err)
		}

		neighbors, err := root.IndexPNeighbors()
		if err != nil {
			t.Fatalf("IndexPNeighbors(%d): %v", test.prime, err)
		}

		if len(neighbors) != test.count {
			t.Errorf(
				"prime %d: got %d neighbors, want %d",
				test.prime,
				len(neighbors),
				test.count,
			)
		}
	}
}

func TestIndexPNeighborsIndexValuation(t *testing.T) {
	root, err := IdentityLattice(3, 4)
	if err != nil {
		t.Fatal(err)
	}

	parentIndex, err := root.IndexValuation()
	if err != nil {
		t.Fatal(err)
	}

	neighbors, err := root.IndexPNeighbors()
	if err != nil {
		t.Fatal(err)
	}

	for _, neighbor := range neighbors {
		childIndex, err := neighbor.Lattice.IndexValuation()
		if err != nil {
			t.Fatalf(
				"direction %d: IndexValuation: %v",
				neighbor.Direction,
				err,
			)
		}

		if childIndex != parentIndex+1 {
			t.Errorf(
				"direction %d: index valuation = %d, want %d",
				neighbor.Direction,
				childIndex,
				parentIndex+1,
			)
		}
	}
}

func TestIndexPNeighborsDirectionLabels(t *testing.T) {
	root, err := IdentityLattice(3, 4)
	if err != nil {
		t.Fatal(err)
	}

	neighbors, err := root.IndexPNeighbors()
	if err != nil {
		t.Fatal(err)
	}

	seen := make(map[uint64]bool)

	for _, neighbor := range neighbors {
		if neighbor.Direction > root.Prime {
			t.Errorf(
				"invalid direction label %d",
				neighbor.Direction,
			)
		}

		if seen[neighbor.Direction] {
			t.Errorf(
				"duplicate direction label %d",
				neighbor.Direction,
			)
		}

		seen[neighbor.Direction] = true
	}

	if len(seen) != int(root.Prime+1) {
		t.Fatalf(
			"got %d unique labels, want %d",
			len(seen),
			root.Prime+1,
		)
	}
}

func TestIndexPSubLatticeFiniteDirections(t *testing.T) {
	root, err := IdentityLattice(3, 4)
	if err != nil {
		t.Fatal(err)
	}

	// For the identity basis and direction t:
	//
	// [1 0] [1 0]   [1 0]
	// [0 1] [t p] = [t p]
	//
	// NewLattice preserves this basis without normalization.
	for direction := uint64(0); direction < root.Prime; direction++ {
		child, err := root.IndexPSubLattice(direction)
		if err != nil {
			t.Fatalf(
				"direction %d: %v",
				direction,
				err,
			)
		}

		if child.A != 1 ||
			child.B != 0 ||
			child.C != direction ||
			child.D != root.Prime {
			t.Errorf(
				"direction %d: unexpected basis %+v",
				direction,
				child.Basis(),
			)
		}
	}
}

func TestIndexPSubLatticeInfinityDirection(t *testing.T) {
	root, err := IdentityLattice(3, 4)
	if err != nil {
		t.Fatal(err)
	}

	child, err := root.IndexPSubLattice(root.Prime)
	if err != nil {
		t.Fatal(err)
	}

	if child.A != root.Prime ||
		child.B != 0 ||
		child.C != 0 ||
		child.D != 1 {
		t.Fatalf(
			"unexpected infinity basis: %+v",
			child.Basis(),
		)
	}
}

func TestIndexPSubLatticePreservesScale(t *testing.T) {
	parent, err := NewLattice(
		3,
		4,
		3, 0,
		0, 3,
	)
	if err != nil {
		t.Fatal(err)
	}

	if parent.Scale != 1 {
		t.Fatalf("parent scale = %d, want 1", parent.Scale)
	}

	child, err := parent.IndexPSubLattice(0)
	if err != nil {
		t.Fatal(err)
	}

	if child.Scale != parent.Scale {
		t.Errorf(
			"child scale = %d, want %d",
			child.Scale,
			parent.Scale,
		)
	}

	parentIndex, err := parent.IndexValuation()
	if err != nil {
		t.Fatal(err)
	}

	childIndex, err := child.IndexValuation()
	if err != nil {
		t.Fatal(err)
	}

	if childIndex != parentIndex+1 {
		t.Errorf(
			"child index valuation = %d, want %d",
			childIndex,
			parentIndex+1,
		)
	}
}

func TestIndexPSubLatticeRejectsInvalidDirection(t *testing.T) {
	root, err := IdentityLattice(3, 4)
	if err != nil {
		t.Fatal(err)
	}

	_, err = root.IndexPSubLattice(4)

	if !errors.Is(err, ErrInvalidEdgeLabel) {
		t.Fatalf(
			"got %v, want ErrInvalidEdgeLabel",
			err,
		)
	}
}

func TestIndexPSubLatticeRejectsInvalidLattice(t *testing.T) {
	lattice := Lattice{
		Prime:     3,
		Precision: 4,
		A:         0,
		B:         0,
		C:         0,
		D:         0,
	}

	_, err := lattice.IndexPSubLattice(0)

	if !errors.Is(err, ErrInvalidLattice) {
		t.Fatalf(
			"got %v, want ErrInvalidLattice",
			err,
		)
	}
}

func TestIndexPSubLatticeInsufficientPrecision(t *testing.T) {
	// At precision one, multiplying a basis column by p
	// makes that column zero modulo p.
	root, err := IdentityLattice(3, 1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = root.IndexPSubLattice(0)

	if !errors.Is(err, ErrInsufficientPrec) {
		t.Fatalf(
			"got %v, want ErrInsufficientPrec",
			err,
		)
	}
}

func TestIndexPNeighborsNontrivialBasis(t *testing.T) {
	parent, err := NewLattice(
		3,
		4,
		1, 1,
		0, 1,
	)
	if err != nil {
		t.Fatal(err)
	}

	neighbors, err := parent.IndexPNeighbors()
	if err != nil {
		t.Fatal(err)
	}

	if len(neighbors) != 4 {
		t.Fatalf("got %d neighbors, want 4", len(neighbors))
	}

	for _, neighbor := range neighbors {
		if !neighbor.Lattice.Verify() {
			t.Errorf(
				"direction %d produced invalid lattice",
				neighbor.Direction,
			)
		}

		parentIndex, err := parent.IndexValuation()
		if err != nil {
			t.Fatal(err)
		}

		childIndex, err := neighbor.Lattice.IndexValuation()
		if err != nil {
			t.Fatal(err)
		}

		if childIndex != parentIndex+1 {
			t.Errorf(
				"direction %d: child index valuation %d, want %d",
				neighbor.Direction,
				childIndex,
				parentIndex+1,
			)
		}
	}
}
