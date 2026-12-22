
package bruhat_tits

import (
	"testing"
)

func newTestLattice(
	t *testing.T,
	prime uint64,
	precision uint64,
	a, b, c, d uint64,
) Lattice {
	t.Helper()

	lattice, err := NewLattice(
		prime,
		precision,
		a, b, c, d,
	)
	if err != nil {
		t.Fatalf("NewLattice failed: %v", err)
	}

	return lattice
}

func TestHomothetyVertexEquivalence(t *testing.T) {
	root := newTestLattice(t, 3, 8, 1, 0, 0, 1)

	// A unimodular change of basis:
	//
	// U = [1 1]
	//     [0 1]
	//
	// det(U) = 1.
	transformed := newTestLattice(t, 3, 8, 1, 1, 0, 1)

	equal, err := root.CompareHomothety(transformed)
	if err != nil {
		t.Fatal(err)
	}
	if !equal {
		t.Fatal("unimodular basis change must preserve the vertex")
	}
}

func TestHomothetyVertexScaleInvariance(t *testing.T) {
	root := newTestLattice(t, 3, 8, 1, 0, 0, 1)

	scaled := root
	scaled.Scale += 7

	equal, err := root.CompareHomothety(scaled)
	if err != nil {
		t.Fatal(err)
	}
	if !equal {
		t.Fatal("scalar p-power must preserve the vertex")
	}
}

func TestHomothetyVertexIndexPNeighbors(t *testing.T) {
	const prime = uint64(3)

	root := newTestLattice(t, prime, 8, 1, 0, 0, 1)

	neighbors, err := root.IndexPNeighbors()
	if err != nil {
		t.Fatal(err)
	}

	expected := int(prime + 1)
	if len(neighbors) != expected {
		t.Fatalf(
			"expected %d neighbors, got %d",
			expected,
			len(neighbors),
		)
	}

	// Every index-p neighbor must represent a different
	// vertex from the root.
	for i, neighbor := range neighbors {
		equal, err := root.CompareHomothety(neighbor.Lattice)
		if err != nil {
			t.Fatalf("neighbor %d: %v", i, err)
		}

		if equal {
			t.Errorf(
				"neighbor %d is incorrectly equivalent to root",
				i,
			)
		}
	}
}

func TestHomothetyVertexNeighborsArePairwiseDistinct(t *testing.T) {
	const prime = uint64(3)

	root := newTestLattice(t, prime, 8, 1, 0, 0, 1)

	neighbors, err := root.IndexPNeighbors()
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < len(neighbors); i++ {
		for j := i + 1; j < len(neighbors); j++ {
			equal, err := neighbors[i].Lattice.CompareHomothety(
				neighbors[j].Lattice,
			)
			if err != nil {
				t.Fatalf(
					"comparison of directions %d and %d: %v",
					neighbors[i].Direction,
					neighbors[j].Direction,
					err,
				)
			}

			if equal {
				t.Errorf(
					"directions %d and %d represent the same vertex",
					neighbors[i].Direction,
					neighbors[j].Direction,
				)
			}
		}
	}
}

func TestHomothetyVertexParentScaleInvariance(t *testing.T) {
	root := newTestLattice(t, 3, 8, 1, 0, 0, 1)
	root.Scale = 5

	neighbors, err := root.IndexPNeighbors()
	if err != nil {
		t.Fatal(err)
	}

	for _, neighbor := range neighbors {
		original := neighbor.Lattice

		// Changing only the homothety scale must not
		// change the represented vertex.
		shifted := original
		shifted.Scale += 11

		equal, err := original.CompareHomothety(shifted)
		if err != nil {
			t.Fatal(err)
		}

		if !equal {
			t.Errorf(
				"direction %d: changing Scale changed vertex identity",
				neighbor.Direction,
			)
		}
	}
}
