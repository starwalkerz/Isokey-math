
package bruhat_tits

import "testing"

func TestTreeMultiLevelForwardExpansion(t *testing.T) {
	const prime uint64 = 3
	const precision uint64 = 8

	root, err := IdentityLattice(prime, precision)
	if err != nil {
		t.Fatal(err)
	}

	tree, err := NewTree(root)
	if err != nil {
		t.Fatal(err)
	}

	// First level: attach one genuine neighbor to the root.
	firstChild, err := root.IndexPSubLattice(0)
	if err != nil {
		t.Fatal(err)
	}

	firstChildID, err := tree.AddChild(0, 0, firstChild)
	if err != nil {
		t.Fatalf("failed to attach first-level child: %v", err)
	}

	// Identify the direction from the child back to the root.
	backDirection, err := indexPNeighborDirection(firstChild, root)
	if err != nil {
		t.Fatalf("failed to identify reverse direction: %v", err)
	}

	if backDirection > prime {
		t.Fatalf("reverse direction out of range: %d", backDirection)
	}

	// Second level: enumerate all p+1 neighbors of the first child.
	// Exactly one must represent the parent; the other p are
	// forward neighbors.
	var forwardCount uint64

	for direction := uint64(0); direction <= prime; direction++ {
		candidate, err := firstChild.IndexPSubLattice(direction)
		if err != nil {
			t.Fatalf(
				"failed to generate direction %d: %v",
				direction,
				err,
			)
		}

		equivalentToParent, err := candidate.CompareHomothety(root)
		if err != nil {
			t.Fatalf(
				"failed to compare direction %d with root: %v",
				direction,
				err,
			)
		}

		if direction == backDirection {
			if !equivalentToParent {
				t.Fatalf(
					"reverse direction %d does not represent parent",
					direction,
				)
			}
			continue
		}

		if equivalentToParent {
			t.Fatalf(
				"forward direction %d unexpectedly represents root",
				direction,
			)
		}

		grandchildID, err := tree.AddChild(
			firstChildID,
			direction,
			candidate,
		)
		if err != nil {
			t.Fatalf(
				"failed to attach forward direction %d: %v",
				direction,
				err,
			)
		}

		storedLabel, err := tree.EdgeLabel(firstChildID, grandchildID)
		if err != nil {
			t.Fatalf("failed to retrieve edge label: %v", err)
		}

		if storedLabel != direction {
			t.Fatalf(
				"stored label %d, expected %d",
				storedLabel,
				direction,
			)
		}

		forwardCount++
	}

	if forwardCount != prime {
		t.Fatalf(
			"expected %d forward neighbors, got %d",
			prime,
			forwardCount,
		)
	}

	firstChildVertex, err := tree.Vertex(firstChildID)
	if err != nil {
		t.Fatal(err)
	}

	if uint64(len(firstChildVertex.Children)) != prime {
		t.Fatalf(
			"expected first child to have %d children, got %d",
			prime,
			len(firstChildVertex.Children),
		)
	}

	// The first child has one parent and p forward children.
	degree, err := tree.Degree(firstChildID)
	if err != nil {
		t.Fatal(err)
	}

	if degree != prime+1 {
		t.Fatalf(
			"expected degree %d, got %d",
			prime+1,
			degree,
		)
	}

	// Verify that every grandchild has the first child as its
	// parent and has exactly p forward directions available.
	for _, grandchildID := range firstChildVertex.Children {
		grandchild, err := tree.Vertex(grandchildID)
		if err != nil {
			t.Fatal(err)
		}

		if !grandchild.HasParent || grandchild.Parent != firstChildID {
			t.Fatalf(
				"grandchild %d has incorrect parent",
				grandchildID,
			)
		}

		reverse, err := indexPNeighborDirection(
			grandchild.Lattice,
			firstChild,
		)
		if err != nil {
			t.Fatalf(
				"could not identify reverse direction at grandchild %d: %v",
				grandchildID,
				err,
			)
		}

		var available uint64

		for direction := uint64(0); direction <= prime; direction++ {
			candidate, err := grandchild.Lattice.IndexPSubLattice(direction)
			if err != nil {
				t.Fatalf(
					"could not generate grandchild direction %d: %v",
					direction,
					err,
				)
			}

			equivalentToParent, err := candidate.CompareHomothety(
				firstChild,
			)
			if err != nil {
				t.Fatalf(
					"could not compare grandchild direction %d: %v",
					direction,
					err,
				)
			}

			if direction == reverse {
				if !equivalentToParent {
					t.Fatalf(
						"grandchild %d reverse direction does not represent parent",
						grandchildID,
					)
				}
				continue
			}

			if equivalentToParent {
				t.Fatalf(
					"grandchild %d has an unexpected second reverse direction",
					grandchildID,
				)
			}

			available++
		}

		if available != prime {
			t.Fatalf(
				"grandchild %d: expected %d forward directions, got %d",
				grandchildID,
				prime,
				available,
			)
		}
	}

	if err := tree.Validate(); err != nil {
		t.Fatalf("multi-level tree validation failed: %v", err)
	}

	expectedOrder := uint64(1) + 1 + prime
	if tree.Order() != expectedOrder {
		t.Fatalf(
			"expected tree order %d, got %d",
			expectedOrder,
			tree.Order(),
		)
	}
}

func TestTreeForwardDirectionsAreDistinct(t *testing.T) {
	const prime uint64 = 3
	const precision uint64 = 8

	root, err := IdentityLattice(prime, precision)
	if err != nil {
		t.Fatal(err)
	}

	child, err := root.IndexPSubLattice(0)
	if err != nil {
		t.Fatal(err)
	}

	backDirection, err := indexPNeighborDirection(child, root)
	if err != nil {
		t.Fatal(err)
	}

	var forward []Lattice

	for direction := uint64(0); direction <= prime; direction++ {
		candidate, err := child.IndexPSubLattice(direction)
		if err != nil {
			t.Fatal(err)
		}

		if direction == backDirection {
			continue
		}

		for _, existing := range forward {
			equivalent, err := existing.CompareHomothety(candidate)
			if err != nil {
				t.Fatal(err)
			}

			if equivalent {
				t.Fatalf(
					"directions produced duplicate homothety classes: %d",
					direction,
				)
			}
		}

		forward = append(forward, candidate)
	}

	if uint64(len(forward)) != prime {
		t.Fatalf(
			"expected %d distinct forward neighbors, got %d",
			prime,
			len(forward),
		)
	}
}
