
package bruhat_tits

import (
	"errors"
	"testing"
)

func TestTreeAcceptsIndexPNeighbor(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	child, err := root.IndexPSubLattice(0)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tree.AddChild(0, 0, child); err != nil {
		t.Fatalf("expected valid neighbor to be accepted: %v", err)
	}

	if err := tree.Validate(); err != nil {
		t.Fatalf("expected valid tree: %v", err)
	}
}

func TestTreeRejectsNonNeighbor(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	// diag(1, p^2) is not one of the index-p neighbors
	// of the standard root lattice.
	nonNeighbor, err := NewLattice(
		3, 8,
		1, 0,
		0, 9,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = tree.AddChild(0, 0, nonNeighbor)

	if !errors.Is(err, ErrInvalidEdge) {
		t.Fatalf("expected ErrInvalidEdge, got %v", err)
	}

	if tree.Order() != 1 {
		t.Fatalf("tree changed after rejected insertion")
	}
}

func TestTreeAcceptsAlternateBasisOfNeighbor(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	// Direction zero produces diag(1, 3).
	// Right multiplication by [[1,1],[0,1]] gives
	// an alternate basis for the same lattice.
	alternateBasis, err := NewLattice(
		3, 8,
		1, 1,
		0, 3,
	)
	if err != nil {
		t.Fatal(err)
	}

	// The represented lattice is unchanged, so its direction
	// relative to the root basis remains zero.
	if _, err := tree.AddChild(0, 0, alternateBasis); err != nil {
		t.Fatalf("expected alternate neighbor basis to be accepted: %v", err)
	}

	if err := tree.Validate(); err != nil {
		t.Fatalf("expected valid tree: %v", err)
	}
}

func TestTreeRejectsIncorrectDirectionLabel(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	child, err := root.IndexPSubLattice(0)
	if err != nil {
		t.Fatal(err)
	}

	// The child is a valid neighbor, but its canonical direction
	// is zero, not one.
	_, err = tree.AddChild(0, 1, child)

	if !errors.Is(err, ErrInvalidEdgeLabel) {
		t.Fatalf("expected ErrInvalidEdgeLabel, got %v", err)
	}

	if tree.Order() != 1 {
		t.Fatalf("expected rejected insertion to leave tree unchanged")
	}

	if len(tree.RootVertex().Children) != 0 {
		t.Fatal("rejected insertion modified root children")
	}
}

func TestTreeValidateRejectsNonNeighborEdge(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	nonNeighbor, err := NewLattice(
		3, 8,
		1, 0,
		0, 9,
	)
	if err != nil {
		t.Fatal(err)
	}

	// Deliberately bypass AddChild to simulate corrupted
	// or manually constructed internal tree state.
	tree.vertices[1] = &Vertex{
		ID:        1,
		Lattice:   nonNeighbor,
		Parent:    0,
		HasParent: true,
		Depth:     1,
	}

	tree.vertices[0].Children = append(
		tree.vertices[0].Children,
		1,
	)

	tree.edgeLabels[0] = map[uint64]uint64{
		0: 1,
	}

	tree.nextID = 2

	if err := tree.Validate(); !errors.Is(err, ErrInvalidEdge) {
		t.Fatalf("expected ErrInvalidEdge, got %v", err)
	}
}

func TestTreeValidateRejectsIncorrectDirectionLabel(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	child, err := root.IndexPSubLattice(0)
	if err != nil {
		t.Fatal(err)
	}

	tree.vertices[1] = &Vertex{
		ID:        1,
		Lattice:   child,
		Parent:    0,
		HasParent: true,
		Depth:     1,
	}

	tree.vertices[0].Children = append(
		tree.vertices[0].Children,
		1,
	)

	// Deliberately store direction one instead of direction zero.
	tree.edgeLabels[0] = map[uint64]uint64{
		1: 1,
	}

	tree.nextID = 2

	if err := tree.Validate(); !errors.Is(err, ErrInvalidEdgeLabel) {
		t.Fatalf("expected ErrInvalidEdgeLabel, got %v", err)
	}
}

func TestTreeRejectsNonNeighborWithoutChangingState(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	nonNeighbor, err := NewLattice(
		3, 8,
		1, 0,
		0, 9,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = tree.AddChild(0, 1, nonNeighbor)
	if !errors.Is(err, ErrInvalidEdge) {
		t.Fatalf("expected ErrInvalidEdge, got %v", err)
	}

	if tree.Order() != 1 {
		t.Fatalf("expected tree order 1, got %d", tree.Order())
	}

	if len(tree.RootVertex().Children) != 0 {
		t.Fatal("rejected insertion modified root children")
	}

	if err := tree.Validate(); err != nil {
		t.Fatalf("tree should remain valid: %v", err)
	}
}
