
package lps

import (
	"fmt"

	"isokey-math/internal/algebra"
)

type CayleyEdge struct {
	From uint64
	To   uint64
}

type CayleyGraph struct {
	Vertices  []ProjectiveMatrix
	Edges     []CayleyEdge
	Adjacency [][]uint64

	Degree uint64
}

// ProjectiveInverse returns the canonical projective inverse.
//
// For a matrix:
//
//     [ A B ]
//     [ C D ]
//
// its inverse is projectively equivalent to:
//
//     [  D -B ]
//     [ -C  A ]
//
// The determinant's inverse is unnecessary because projective
// scalar multiples represent the same element.
func (m ProjectiveMatrix) ProjectiveInverse(
	f algebra.Field,
) (ProjectiveMatrix, error) {
	return CanonicalProjectiveMatrix(
		Matrix2{
			A: m.D,
			B: f.Neg(m.B),
			C: f.Neg(m.C),
			D: m.A,
		},
		f,
	)
}

// BuildCayleyGraph constructs the right Cayley graph of a
// verified finite projective group.
//
// The generating set must be closed under projective inverses.
// Every resulting vertex must have exactly one neighbor per
// distinct generator.
func BuildCayleyGraph(
	group GeneratedGroup,
	field algebra.Field,
) (CayleyGraph, error) {
	if !group.Complete || !group.Verified {
		return CayleyGraph{}, fmt.Errorf(
			"cannot build graph from an unverified group",
		)
	}

	q := group.ReductionPrime

	if q != field.Modulus() {
		return CayleyGraph{}, fmt.Errorf(
			"field modulus does not match generated group",
		)
	}

	validatedField, err := algebra.NewField(q)
	if err != nil {
		return CayleyGraph{}, err
	}

	parameters, err := NewParameters(
		group.TreePrime,
		group.ReductionPrime,
	)
	if err != nil {
		return CayleyGraph{}, err
	}

	if parameters.ProjectiveGroup() != group.ExpectedGroup {
		return CayleyGraph{}, fmt.Errorf(
			"expected projective group classification mismatch",
		)
	}

	expectedOrder, err := expectedProjectiveOrder(
		group.ExpectedGroup,
		q,
	)
	if err != nil {
		return CayleyGraph{}, err
	}

	if expectedOrder != group.ExpectedOrder ||
		group.ActualOrder != group.ExpectedOrder {
		return CayleyGraph{}, fmt.Errorf(
			"group order does not match theoretical order",
		)
	}

	if uint64(len(group.Elements)) != group.ActualOrder {
		return CayleyGraph{}, fmt.Errorf(
			"element count does not match actual group order",
		)
	}

	if len(group.Elements) == 0 || len(group.Generators) == 0 {
		return CayleyGraph{}, fmt.Errorf(
			"group must contain vertices and generators",
		)
	}

	index := make(
		map[ProjectiveMatrix]uint64,
		len(group.Elements),
	)

	// Validate canonical vertices and reject duplicates.
	for i, vertex := range group.Elements {
		canonical, err := CanonicalProjectiveMatrix(
			Matrix2{
				A: vertex.A,
				B: vertex.B,
				C: vertex.C,
				D: vertex.D,
			},
			validatedField,
		)
		if err != nil {
			return CayleyGraph{}, err
		}

		if canonical != vertex {
			return CayleyGraph{}, fmt.Errorf(
				"vertex %d is not canonical",
				i,
			)
		}

		if _, exists := index[vertex]; exists {
			return CayleyGraph{}, fmt.Errorf(
				"duplicate projective vertex",
			)
		}

		index[vertex] = uint64(i)
	}

	// Validate generators and construct their membership set.
	generatorSet := make(
		map[ProjectiveMatrix]struct{},
		len(group.Generators),
	)

	for i, generator := range group.Generators {
		canonical, err := CanonicalProjectiveMatrix(
			Matrix2{
				A: generator.A,
				B: generator.B,
				C: generator.C,
				D: generator.D,
			},
			validatedField,
		)
		if err != nil {
			return CayleyGraph{}, err
		}

		if canonical != generator {
			return CayleyGraph{}, fmt.Errorf(
				"generator %d is not canonical",
				i,
			)
		}

		if _, exists := generatorSet[generator]; exists {
			return CayleyGraph{}, fmt.Errorf(
				"duplicate projective generator",
			)
		}

		generatorSet[generator] = struct{}{}
	}

	// Verify inverse closure before constructing an undirected graph.
	for generator := range generatorSet {
		inverse, err := generator.ProjectiveInverse(
			validatedField,
		)
		if err != nil {
			return CayleyGraph{}, err
		}

		if _, exists := generatorSet[inverse]; !exists {
			return CayleyGraph{}, fmt.Errorf(
				"generating set is not closed under inverses",
			)
		}
	}

	adjacency := make(
		[][]uint64,
		len(group.Elements),
	)

	// Construct right-multiplication adjacency.
	for i, vertex := range group.Elements {
		neighbors := make(
			map[uint64]struct{},
			len(group.Generators),
		)

		adjacency[i] = make(
			[]uint64,
			0,
			len(group.Generators),
		)

		for _, generator := range group.Generators {
			next, err := vertex.Mul(generator, validatedField)
			if err != nil {
				return CayleyGraph{}, err
			}

			target, exists := index[next]
			if !exists {
				return CayleyGraph{}, fmt.Errorf(
					"generator multiplication escaped group",
				)
			}

			if target == uint64(i) {
				return CayleyGraph{}, fmt.Errorf(
					"self-loop detected at vertex %d",
					i,
				)
			}

			if _, exists := neighbors[target]; exists {
				return CayleyGraph{}, fmt.Errorf(
					"duplicate neighbor at vertex %d",
					i,
				)
			}

			neighbors[target] = struct{}{}
			adjacency[i] = append(adjacency[i], target)
		}

		if uint64(len(adjacency[i])) != uint64(len(group.Generators)) {
			return CayleyGraph{}, fmt.Errorf(
				"irregular vertex degree at vertex %d",
				i,
			)
		}
	}

	// Verify adjacency symmetry independently.
	for from, neighbors := range adjacency {
		for _, to := range neighbors {
			found := false

			for _, reverse := range adjacency[to] {
				if reverse == uint64(from) {
					found = true
					break
				}
			}

			if !found {
				return CayleyGraph{}, fmt.Errorf(
					"missing reverse edge: %d -> %d",
					from,
					to,
				)
			}
		}
	}

	// Store each undirected edge exactly once.
	edgeCount := uint64(len(group.Elements)) *
		uint64(len(group.Generators)) / 2

	edges := make(
		[]CayleyEdge,
		0,
		int(edgeCount),
	)

	for from, neighbors := range adjacency {
		for _, to := range neighbors {
			if uint64(from) < to {
				edges = append(edges, CayleyEdge{
					From: uint64(from),
					To:   to,
				})
			}
		}
	}

	return CayleyGraph{
		Vertices:  group.Elements,
		Edges:     edges,
		Adjacency: adjacency,
		Degree:    uint64(len(group.Generators)),
	}, nil
}

// Connected reports whether every vertex is reachable
// from vertex zero.
func (g CayleyGraph) Connected() bool {
	n := len(g.Vertices)

	if n == 0 || len(g.Adjacency) != n {
		return false
	}

	visited := make([]bool, n)
	queue := make([]uint64, 1, n)

	queue[0] = 0
	visited[0] = true

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		if current >= uint64(n) {
			return false
		}

		for _, neighbor := range g.Adjacency[current] {
			if neighbor >= uint64(n) {
				return false
			}

			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	for _, reached := range visited {
		if !reached {
			return false
		}
	}

	return true
}

// IsBipartite independently checks whether the graph admits
// a two-coloring with no monochromatic edge.
func (g CayleyGraph) IsBipartite() bool {
	n := len(g.Vertices)

	if n == 0 || len(g.Adjacency) != n {
		return false
	}

	colors := make([]int8, n)

	for i := range colors {
		colors[i] = -1
	}

	for start := 0; start < n; start++ {
		if colors[start] != -1 {
			continue
		}

		queue := []uint64{uint64(start)}
		colors[start] = 0

		for head := 0; head < len(queue); head++ {
			current := queue[head]

			if current >= uint64(n) {
				return false
			}

			for _, neighbor := range g.Adjacency[current] {
				if neighbor >= uint64(n) {
					return false
				}

				if colors[neighbor] == -1 {
					colors[neighbor] = 1 - colors[current]
					queue = append(queue, neighbor)
					continue
				}

				if colors[neighbor] == colors[current] {
					return false
				}
			}
		}
	}

	return true
}
