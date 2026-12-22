
package bruhat_tits

import (
	"errors"
	"testing"
)

func TestTreeRejectsHomotheticRoot(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	alternate, err := NewLattice(
		3, 8,
		1, 1,
		0, 1,
	)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	_, err = tree.AddChild(
		tree.Root,
		0,
		alternate,
	)

	if !errors.Is(err, ErrDuplicateVertex) {
		t.Fatalf("expected ErrDuplicateVertex, got %v", err)
	}

	if tree.Order() != 1 {
		t.Fatalf("expected tree order 1, got %d", tree.Order())
	}

	if err := tree.Validate(); err != nil {
		t.Fatalf("tree invalid after rejected insertion: %v", err)
	}
}

func TestTreeRejectsScaleEquivalentVertex(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	alternate := root
	alternate.Scale += 5

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	_, err = tree.AddChild(tree.Root, 0, alternate)

	if !errors.Is(err, ErrDuplicateVertex) {
		t.Fatalf("expected ErrDuplicateVertex, got %v", err)
	}

	if tree.Order() != 1 {
		t.Fatal("tree changed after duplicate insertion")
	}
}

func TestTreeValidateDetectsHomotheticVertices(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	alternate, err := NewLattice(
		3, 8,
		1, 1,
		0, 1,
	)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	// Inject a structurally valid second vertex to verify
	// that Validate detects duplicate homothety classes.
	tree.vertices[1] = &Vertex{
		ID:        1,
		Lattice:   alternate,
		Parent:    tree.Root,
		HasParent: true,
		Depth:     1,
	}

	tree.vertices[tree.Root].Children = []uint64{1}

	tree.edgeLabels[tree.Root] = map[uint64]uint64{
		0: 1,
	}

	tree.nextID = 2

	err = tree.Validate()

	if !errors.Is(err, ErrDuplicateVertex) {
		t.Fatalf("expected ErrDuplicateVertex, got %v", err)
	}
}

func TestTreePreservesStateAfterRejectedDuplicate(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	alternate, err := NewLattice(
		3, 8,
		1, 1,
		0, 1,
	)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	before := tree.RootVertex()

	_, err = tree.AddChild(tree.Root, 0, alternate)
	if !errors.Is(err, ErrDuplicateVertex) {
		t.Fatalf("expected duplicate error, got %v", err)
	}

	after := tree.RootVertex()

	if before.ID != after.ID ||
		before.Depth != after.Depth ||
		len(before.Children) != len(after.Children) {
		t.Fatal("rejected insertion modified root state")
	}

	if tree.Order() != 1 {
		t.Fatal("rejected insertion modified vertex registry")
	}
}

func TestTreeAcceptsDistinctIndexPNeighbor(t *testing.T) {
	root, err := IdentityLattice(3, 8)
	if err != nil {
		t.Fatal(err)
	}

	neighbor, err := root.IndexPSubLattice(0)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	id, err := tree.AddChild(tree.Root, 0, neighbor)
	if err != nil {
		t.Fatalf("expected distinct neighbor insertion: %v", err)
	}

	if id == tree.Root {
		t.Fatal("child ID must differ from root ID")
	}

	if tree.Order() != 2 {
		t.Fatalf("expected tree order 2, got %d", tree.Order())
	}

	if err := tree.Validate(); err != nil {
		t.Fatalf("tree validation failed: %v", err)
	}
}
