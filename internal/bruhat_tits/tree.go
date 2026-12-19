
package bruhat_tits

import (
	"errors"
	"fmt"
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

// Vertex represents a vertex in the Bruhat-Tits tree.
//
// Its mathematical identity is a homothety class of lattices.
// ID is a tree-local identifier, not a canonical lattice identifier.
type Vertex struct {
	ID uint64

	Lattice Lattice

	Parent    uint64
	HasParent bool

	Children []uint64

	Depth uint64
}

// Tree represents a rooted, locally finite Bruhat-Tits tree.
//
// The root has p+1 forward neighbors.
// Every non-root vertex has one parent and p forward neighbors.
//
// Arithmetic neighbor construction is deliberately separate.
// Vertices are attached using explicit lattice representatives.
type Tree struct {
	Prime     uint64
	Precision uint64

	Root uint64

	vertices map[uint64]*Vertex

	nextID uint64

	// edgeLabels records the local direction used to reach
	// each child from its parent.
	edgeLabels map[uint64]map[uint64]uint64
}

// NewTree constructs a rooted tree from a root lattice.
func NewTree(root Lattice) (*Tree, error) {
	if root.Prime < 2 || root.Precision == 0 {
		return nil, ErrInvalidLattice
	}

	if _, err := root.Determinant(); err != nil {
		return nil, fmt.Errorf(
			"invalid root lattice: %w",
			err,
		)
	}

	tree := &Tree{
		Prime:     root.Prime,
		Precision: root.Precision,

		Root: 0,

		vertices: make(map[uint64]*Vertex),

		nextID: 1,

		edgeLabels: make(map[uint64]map[uint64]uint64),
	}

	tree.vertices[0] = &Vertex{
		ID:      0,
		Lattice: root,
		Depth:   0,
	}

	return tree, nil
}

// AddChild attaches a lattice vertex to an existing parent.
//
// edgeLabel identifies the local direction among p+1 possible
// directions at the parent.
//
// Root labels range from 0 to p.
// Non-root labels range from 0 to p, with the parent direction
// already occupied and therefore unavailable for another child.
//
// The caller is responsible for supplying a mathematically
// valid neighboring lattice.
func (t *Tree) AddChild(
	parentID uint64,
	edgeLabel uint64,
	lattice Lattice,
) (uint64, error) {
	parent, ok := t.vertices[parentID]
	if !ok {
		return 0, ErrVertexNotFound
	}

	if lattice.Prime != t.Prime ||
		lattice.Precision != t.Precision {
		return 0, ErrInvalidLattice
	}

	if _, err := lattice.Determinant(); err != nil {
		return 0, fmt.Errorf(
			"invalid child lattice: %w",
			err,
		)
	}

	if edgeLabel > t.Prime {
		return 0, ErrInvalidEdgeLabel
	}

	if len(parent.Children) >= int(t.Prime+1) {
		return 0, ErrInvalidChildCount
	}

	labels := t.edgeLabels[parentID]

	if labels == nil {
		labels = make(map[uint64]uint64)
		t.edgeLabels[parentID] = labels
	}

	if _, exists := labels[edgeLabel]; exists {
		return 0, ErrInvalidEdgeLabel
	}

	if t.nextID == ^uint64(0) {
		return 0, ErrTreeInvariant
	}

	id := t.nextID
	t.nextID++

	child := &Vertex{
		ID:        id,
		Lattice:   lattice,
		Parent:    parentID,
		HasParent: true,
		Depth:     parent.Depth + 1,
	}

	t.vertices[id] = child

	parent.Children = append(parent.Children, id)

	labels[edgeLabel] = id

	return id, nil
}

// Vertex returns a copy of a vertex.
//
// Children is copied to prevent external mutation of tree state.
func (t *Tree) Vertex(id uint64) (Vertex, error) {
	vertex, ok := t.vertices[id]
	if !ok {
		return Vertex{}, ErrVertexNotFound
	}

	result := *vertex

	result.Children = append(
		[]uint64(nil),
		vertex.Children...,
	)

	return result, nil
}

// RootVertex returns the root vertex.
func (t *Tree) RootVertex() Vertex {
	vertex := t.vertices[t.Root]

	result := *vertex

	result.Children = append(
		[]uint64(nil),
		vertex.Children...,
	)

	return result
}

// Vertices returns all vertex identifiers in insertion order.
func (t *Tree) Vertices() []uint64 {
	ids := make([]uint64, 0, len(t.vertices))

	for id := uint64(0); id < t.nextID; id++ {
		if _, ok := t.vertices[id]; ok {
			ids = append(ids, id)
		}
	}

	return ids
}

// Order returns the number of vertices currently stored.
func (t *Tree) Order() uint64 {
	return uint64(len(t.vertices))
}

// Degree returns the currently known degree of a vertex.
//
// This is the degree in the constructed finite subtree,
// not necessarily the full degree in the infinite tree.
func (t *Tree) Degree(id uint64) (uint64, error) {
	vertex, ok := t.vertices[id]
	if !ok {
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
	vertex, ok := t.vertices[id]
	if !ok {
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

	neighbors = append(
		neighbors,
		vertex.Children...,
	)

	return neighbors, nil
}

// EdgeLabel returns the local direction assigned to a child edge.
func (t *Tree) EdgeLabel(
	parentID uint64,
	childID uint64,
) (uint64, error) {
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
	return id == t.Root
}

// IsLeaf reports whether a vertex has no known children.
func (t *Tree) IsLeaf(id uint64) bool {
	vertex, ok := t.vertices[id]

	return ok && len(vertex.Children) == 0
}

// Validate checks the structural invariants of the constructed tree.
//
// It verifies:
//   - exactly one root;
//   - valid parent-child relationships;
//   - consistent depths;
//   - no duplicate child edges;
//   - no cycles in parent relationships;
//   - no vertex with more than p+1 neighbors.
func (t *Tree) Validate() error {
	root, ok := t.vertices[t.Root]
	if !ok {
		return ErrTreeInvariant
	}

	if root.HasParent || root.Depth != 0 {
		return ErrTreeInvariant
	}

	for id, vertex := range t.vertices {
		if vertex.ID != id {
			return ErrTreeInvariant
		}

		if vertex.Lattice.Prime != t.Prime ||
			vertex.Lattice.Precision != t.Precision {
			return ErrTreeInvariant
		}

		if len(vertex.Children) > int(t.Prime+1) {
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
			if !exists {
				return ErrInvalidParent
			}

			if vertex.Depth != parent.Depth+1 {
				return ErrTreeInvariant
			}
		}

		seen := make(map[uint64]struct{})

		for _, childID := range vertex.Children {
			if _, duplicate := seen[childID]; duplicate {
				return ErrDuplicateVertex
			}

			seen[childID] = struct{}{}

			child, exists := t.vertices[childID]
			if !exists {
				return ErrVertexNotFound
			}

			if !child.HasParent || child.Parent != id {
				return ErrInvalidParent
			}

			if child.Depth != vertex.Depth+1 {
				return ErrTreeInvariant
			}
		}

		if uint64(len(vertex.Children))+
			boolUint64(vertex.HasParent) > t.Prime+1 {
			return ErrTreeInvariant
		}

		if len(vertex.Children) != len(t.edgeLabels[id]) {
			return ErrTreeInvariant
		}

		for label, childID := range t.edgeLabels[id] {
			if label > t.Prime {
				return ErrInvalidEdgeLabel
			}

			if _, exists := seen[childID]; !exists {
				return ErrTreeInvariant
			}
		}
	}

	// Every vertex must reach the root through its parent chain.
	for id := range t.vertices {
		current := id
		visited := make(map[uint64]struct{})

		for current != t.Root {
			if _, exists := visited[current]; exists {
				return ErrTreeInvariant
			}

			visited[current] = struct{}{}

			vertex, exists := t.vertices[current]
			if !exists || !vertex.HasParent {
				return ErrTreeInvariant
			}

			current = vertex.Parent
		}
	}

	return nil
}

// IsComplete reports whether every currently stored vertex
// has all its forward child directions populated.
func (t *Tree) IsComplete() bool {
	for id, vertex := range t.vertices {
		expected := t.Prime

		if id == t.Root {
			expected = t.Prime + 1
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
