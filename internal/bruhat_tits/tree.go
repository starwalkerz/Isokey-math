
package bruhat_tits

import (
	"errors"
	"math"
)

var (
	ErrVertexNotFound    = errors.New("tree vertex not found")
	ErrDuplicateVertex   = errors.New("duplicate tree vertex")
	ErrInvalidEdge       = errors.New("invalid tree edge")
	ErrInvalidParent     = errors.New("invalid parent vertex")
	ErrInvalidChildCount = errors.New("invalid child count")
	ErrTreeInvariant     = errors.New("tree invariant violation")
	ErrInvalidEdgeLabel  = errors.New("invalid or duplicate edge label")
)

// Vertex represents a vertex in a rooted tree.
//
// Its mathematical identity is a homothety class of lattices.
// ID is a tree-local identifier, not a canonical lattice or
// homothety-class identifier.
//
// The stored Lattice is an explicit finite-precision representative.
type Vertex struct {
	ID uint64

	Lattice Lattice

	Parent    uint64
	HasParent bool

	Children []uint64

	Depth uint64
}

// Tree represents a finite rooted subtree.
//
// The root has p+1 forward directions.
// Every non-root vertex has one parent and at most p children.
//
// Precision is the maximum precision permitted for representatives.
// Individual vertices may have lower precision after normalization.
//
// Every stored parent-child edge is checked for index-p adjacency.
// Edge labels remain caller-assigned identifiers, not canonical
// P^1(F_p) coordinates.
type Tree struct {
	Prime     uint64
	Precision uint64

	Root uint64

	vertices map[uint64]*Vertex

	nextID uint64

	edgeLabels map[uint64]map[uint64]uint64
}

// NewTree constructs a rooted tree from a valid root lattice.
func NewTree(root Lattice) (*Tree, error) {
	if !root.Verify() {
		return nil, ErrInvalidLattice
	}

	tree := &Tree{
		Prime:     root.Prime,
		Precision: root.Precision,
		Root:      0,
		vertices:  make(map[uint64]*Vertex),
		nextID:    1,
		edgeLabels: make(
			map[uint64]map[uint64]uint64,
		),
	}

	tree.vertices[0] = &Vertex{
		ID:      0,
		Lattice: root,
		Depth:   0,
	}

	return tree, nil
}

// AddChild attaches an explicit lattice representative to a parent.
//
// edgeLabel is a caller-assigned direction identifier.
//
// Root labels range from 0 through p.
// Non-root vertices may have at most p children.
//
// The lattice must use the tree's prime and must not exceed
// the tree's declared maximum precision.
//
// The candidate must represent an index-p neighbor of the parent.
// Homothety comparisons are performed against all existing vertices.
//
// If finite precision cannot decide a required comparison,
// insertion is rejected with ErrInsufficientPrec.
func (t *Tree) AddChild(
	parentID uint64,
	edgeLabel uint64,
	lattice Lattice,
) (uint64, error) {
	if t == nil {
		return 0, ErrTreeInvariant
	}

	parent, ok := t.vertices[parentID]
	if !ok || parent == nil {
		return 0, ErrVertexNotFound
	}

	if !lattice.Verify() {
		return 0, ErrInvalidLattice
	}

	if lattice.Prime != t.Prime ||
		lattice.Precision > t.Precision {
		return 0, ErrInvalidLattice
	}

	if edgeLabel > t.Prime {
		return 0, ErrInvalidEdgeLabel
	}

	maxChildren := t.Prime
	if parentID == t.Root {
		maxChildren++
	}

	if uint64(len(parent.Children)) >= maxChildren {
		return 0, ErrInvalidChildCount
	}

	labels := t.edgeLabels[parentID]
	if labels == nil {
		labels = make(map[uint64]uint64)
	}

	if _, exists := labels[edgeLabel]; exists {
		return 0, ErrInvalidEdgeLabel
	}

	// The proposed child must be an actual index-p neighbor
	// of the declared parent, up to homothety.
	adjacent, err := isIndexPNeighbor(parent.Lattice, lattice)
	if err != nil {
		return 0, err
	}
	if !adjacent {
		return 0, ErrInvalidEdge
	}

	// A tree vertex represents a homothety class, not merely
	// a particular matrix representative.
	for _, existing := range t.vertices {
		if existing == nil {
			return 0, ErrTreeInvariant
		}

		equivalent, err := existing.Lattice.CompareHomothety(lattice)
		if err != nil {
			return 0, err
		}

		if equivalent {
			return 0, ErrDuplicateVertex
		}
	}

	if t.nextID == math.MaxUint64 {
		return 0, ErrTreeInvariant
	}

	if parent.Depth == math.MaxUint64 {
		return 0, ErrTreeInvariant
	}

	id := t.nextID

	child := &Vertex{
		ID:        id,
		Lattice:   lattice,
		Parent:    parentID,
		HasParent: true,
		Depth:     parent.Depth + 1,
	}

	// Commit the insertion only after all checks succeed.
	t.nextID++
	t.vertices[id] = child
	parent.Children = append(parent.Children, id)

	labels[edgeLabel] = id
	t.edgeLabels[parentID] = labels

	return id, nil
}

// Vertex returns a copy of a vertex.
//
// Children is copied to prevent external mutation of tree state.
func (t *Tree) Vertex(id uint64) (Vertex, error) {
	if t == nil {
		return Vertex{}, ErrVertexNotFound
	}

	vertex, ok := t.vertices[id]
	if !ok || vertex == nil {
		return Vertex{}, ErrVertexNotFound
	}

	result := *vertex
	result.Children = append([]uint64(nil), vertex.Children...)

	return result, nil
}

// RootVertex returns a copy of the root vertex.
func (t *Tree) RootVertex() Vertex {
	if t == nil {
		return Vertex{}
	}

	vertex := t.vertices[t.Root]
	if vertex == nil {
		return Vertex{}
	}

	result := *vertex
	result.Children = append([]uint64(nil), vertex.Children...)

	return result
}

// Vertices returns vertex identifiers in insertion order.
func (t *Tree) Vertices() []uint64 {
	if t == nil {
		return nil
	}

	ids := make([]uint64, 0, len(t.vertices))

	for id := uint64(0); id < t.nextID; id++ {
		if _, ok := t.vertices[id]; ok {
			ids = append(ids, id)
		}
	}

	return ids
}

// Order returns the number of stored vertices.
func (t *Tree) Order() uint64 {
	if t == nil {
		return 0
	}

	return uint64(len(t.vertices))
}

// Degree returns the currently known degree of a vertex.
//
// This is the degree in the finite constructed subtree,
// not necessarily the full degree in the infinite tree.
func (t *Tree) Degree(id uint64) (uint64, error) {
	if t == nil {
		return 0, ErrVertexNotFound
	}

	vertex, ok := t.vertices[id]
	if !ok || vertex == nil {
		return 0, ErrVertexNotFound
	}

	degree := uint64(len(vertex.Children))
	if vertex.HasParent {
		degree++
	}

	return degree, nil
}

// Neighbors returns the known adjacent vertices.
func (t *Tree) Neighbors(id uint64) ([]uint64, error) {
	if t == nil {
		return nil, ErrVertexNotFound
	}

	vertex, ok := t.vertices[id]
	if !ok || vertex == nil {
		return nil, ErrVertexNotFound
	}

	neighbors := make(
		[]uint64,
		0,
		len(vertex.Children)+1,
	)

	if vertex.HasParent {
		neighbors = append(neighbors, vertex.Parent)
	}

	neighbors = append(neighbors, vertex.Children...)

	return neighbors, nil
}

// EdgeLabel returns the assigned direction label for a child edge.
func (t *Tree) EdgeLabel(
	parentID uint64,
	childID uint64,
) (uint64, error) {
	if t == nil {
		return 0, ErrVertexNotFound
	}

	if _, ok := t.vertices[parentID]; !ok {
		return 0, ErrVertexNotFound
	}

	if _, ok := t.vertices[childID]; !ok {
		return 0, ErrVertexNotFound
	}

	labels := t.edgeLabels[parentID]

	for label, id := range labels {
		if id == childID {
			return label, nil
		}
	}

	return 0, ErrInvalidEdge
}

// IsRoot reports whether a vertex is the root.
func (t *Tree) IsRoot(id uint64) bool {
	return t != nil && id == t.Root
}

// IsLeaf reports whether a vertex has no known children.
func (t *Tree) IsLeaf(id uint64) bool {
	if t == nil {
		return false
	}

	vertex, ok := t.vertices[id]

	return ok && vertex != nil && len(vertex.Children) == 0
}

// Validate checks the structural, homothety, and adjacency
// invariants of the finite tree.
//
// It verifies:
//   - exactly one root;
//   - valid lattice representatives;
//   - valid parent-child relationships;
//   - consistent depths;
//   - no duplicate child edges;
//   - no cycles in parent relationships;
//   - consistent edge-label mappings;
//   - no vertex with more than p+1 neighbors;
//   - no duplicate homothety classes;
//   - every parent-child edge is an index-p adjacency.
//
// Individual vertex precision may be lower than the tree's
// declared maximum precision.
func (t *Tree) Validate() error {
	if t == nil {
		return ErrTreeInvariant
	}

	root, ok := t.vertices[t.Root]
	if !ok || root == nil {
		return ErrTreeInvariant
	}

	if root.ID != t.Root ||
		root.HasParent ||
		root.Depth != 0 {
		return ErrTreeInvariant
	}

	if root.Lattice.Prime != t.Prime ||
		root.Lattice.Precision != t.Precision ||
		!root.Lattice.Verify() {
		return ErrTreeInvariant
	}

	if uint64(len(t.vertices)) == 0 {
		return ErrTreeInvariant
	}

	// Every non-root vertex must have a valid parent.
	// Every parent-child relationship must be reciprocal.
	for id, vertex := range t.vertices {
		if vertex == nil || vertex.ID != id {
			return ErrTreeInvariant
		}

		if vertex.Lattice.Prime != t.Prime ||
			vertex.Lattice.Precision > t.Precision ||
			!vertex.Lattice.Verify() {
			return ErrTreeInvariant
		}

		maxChildren := t.Prime
		if id == t.Root {
			maxChildren++
		}

		if uint64(len(vertex.Children)) > maxChildren {
			return ErrInvalidChildCount
		}

		if id == t.Root {
			if vertex.HasParent {
				return ErrTreeInvariant
			}
		} else {
			if !vertex.HasParent {
				return ErrInvalidParent
			}

			parent, exists := t.vertices[vertex.Parent]
			if !exists || parent == nil {
				return ErrInvalidParent
			}

			if parent.Depth == math.MaxUint64 ||
				vertex.Depth != parent.Depth+1 {
				return ErrTreeInvariant
			}

			// Validate the mathematical edge, not just
			// the stored parent-child relationship.
			adjacent, err := isIndexPNeighbor(
				parent.Lattice,
				vertex.Lattice,
			)
			if err != nil {
				return err
			}
			if !adjacent {
				return ErrInvalidEdge
			}
		}

		seen := make(map[uint64]struct{})

		for _, childID := range vertex.Children {
			if _, duplicate := seen[childID]; duplicate {
				return ErrDuplicateVertex
			}

			seen[childID] = struct{}{}

			child, exists := t.vertices[childID]
			if !exists || child == nil {
				return ErrVertexNotFound
			}

			if childID == t.Root {
				return ErrTreeInvariant
			}

			if !child.HasParent || child.Parent != id {
				return ErrInvalidParent
			}

			if vertex.Depth == math.MaxUint64 ||
				child.Depth != vertex.Depth+1 {
				return ErrTreeInvariant
			}
		}

		degree := uint64(len(vertex.Children)) +
			boolUint64(vertex.HasParent)

		if degree > t.Prime+1 {
			return ErrTreeInvariant
		}

		labels := t.edgeLabels[id]

		if len(vertex.Children) != len(labels) {
			return ErrTreeInvariant
		}

		for label, childID := range labels {
			if label > t.Prime {
				return ErrInvalidEdgeLabel
			}

			if _, exists := seen[childID]; !exists {
				return ErrTreeInvariant
			}
		}
	}

	// Edge-label entries must not reference nonexistent parents.
	for parentID := range t.edgeLabels {
		if _, exists := t.vertices[parentID]; !exists {
			return ErrTreeInvariant
		}
	}

	// Every stored vertex must reach the root through its
	// parent chain. This also detects cycles.
	for id := range t.vertices {
		current := id
		visited := make(map[uint64]struct{})

		for current != t.Root {
			if _, exists := visited[current]; exists {
				return ErrTreeInvariant
			}

			visited[current] = struct{}{}

			vertex, exists := t.vertices[current]
			if !exists || vertex == nil || !vertex.HasParent {
				return ErrTreeInvariant
			}

			current = vertex.Parent
		}
	}

	// A tree vertex represents a homothety class.
	// Check every pair, not just parent-child pairs.
	ids := t.Vertices()

	for i := 0; i < len(ids); i++ {
		left := t.vertices[ids[i]]
		if left == nil {
			return ErrTreeInvariant
		}

		for j := i + 1; j < len(ids); j++ {
			right := t.vertices[ids[j]]
			if right == nil {
				return ErrTreeInvariant
			}

			equivalent, err := left.Lattice.CompareHomothety(
				right.Lattice,
			)
			if err != nil {
				return err
			}

			if equivalent {
				return ErrDuplicateVertex
			}
		}
	}

	return nil
}

// IsComplete reports whether every currently stored vertex
// has all its forward child directions populated.
//
// This is a structural completeness check. It does not prove
// that all possible neighbors have been enumerated.
func (t *Tree) IsComplete() bool {
	if t == nil {
		return false
	}

	for id, vertex := range t.vertices {
		if vertex == nil {
			return false
		}

		expected := t.Prime
		if id == t.Root {
			expected++
		}

		if uint64(len(vertex.Children)) != expected {
			return false
		}
	}

	return true
}

func boolUint64(value bool) uint64 {
	if value {
		return 1
	}

	return 0
}
