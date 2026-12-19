
package lps

import (
	"testing"

	"isokey-math/internal/algebra"
)

func buildTestCayleyGraph(
	t *testing.T,
	treePrime uint64,
	reductionPrime uint64,
	expectedOrder uint64,
) (GeneratedGroup, CayleyGraph) {
	t.Helper()

	parameters, err := NewParameters(treePrime, reductionPrime)
	if err != nil {
		t.Fatalf(
			"NewParameters(%d, %d): %v",
			treePrime,
			reductionPrime,
			err,
		)
	}

	group, err := GenerateGroup(parameters, expectedOrder)
	if err != nil {
		t.Fatalf("GenerateGroup: %v", err)
	}

	if !group.Complete || !group.Verified {
		t.Fatal("expected a complete, verified generated group")
	}

	field, err := algebra.NewField(reductionPrime)
	if err != nil {
		t.Fatalf("NewField: %v", err)
	}

	graph, err := BuildCayleyGraph(group, field)
	if err != nil {
		t.Fatalf("BuildCayleyGraph: %v", err)
	}

	return group, graph
}

func assertCayleyGraphInvariants(
	t *testing.T,
	graph CayleyGraph,
	expectedVertices uint64,
	expectedDegree uint64,
	expectedBipartite bool,
) {
	t.Helper()

	if uint64(len(graph.Vertices)) != expectedVertices {
		t.Fatalf(
			"expected %d vertices, got %d",
			expectedVertices,
			len(graph.Vertices),
		)
	}

	if graph.Degree != expectedDegree {
		t.Fatalf(
			"expected degree %d, got %d",
			expectedDegree,
			graph.Degree,
		)
	}

	if len(graph.Adjacency) != len(graph.Vertices) {
		t.Fatalf(
			"adjacency length %d does not match vertex count %d",
			len(graph.Adjacency),
			len(graph.Vertices),
		)
	}

	for vertex, neighbors := range graph.Adjacency {
		if uint64(len(neighbors)) != expectedDegree {
			t.Fatalf(
				"vertex %d has degree %d, expected %d",
				vertex,
				len(neighbors),
				expectedDegree,
			)
		}

		seen := make(map[uint64]struct{}, len(neighbors))

		for _, neighbor := range neighbors {
			if neighbor >= uint64(len(graph.Vertices)) {
				t.Fatalf(
					"vertex %d has out-of-range neighbor %d",
					vertex,
					neighbor,
				)
			}

			if neighbor == uint64(vertex) {
				t.Fatalf("self-loop at vertex %d", vertex)
			}

			if _, exists := seen[neighbor]; exists {
				t.Fatalf(
					"duplicate neighbor %d at vertex %d",
					neighbor,
					vertex,
				)
			}

			seen[neighbor] = struct{}{}
		}
	}

	// Independently verify that every adjacency relation is symmetric.
	for from, neighbors := range graph.Adjacency {
		for _, to := range neighbors {
			found := false

			for _, reverse := range graph.Adjacency[to] {
				if reverse == uint64(from) {
					found = true
					break
				}
			}

			if !found {
				t.Fatalf(
					"adjacency is asymmetric: %d -> %d",
					from,
					to,
				)
			}
		}
	}

	// Every undirected edge must occur exactly once.
	expectedEdges := expectedVertices * expectedDegree / 2

	if uint64(len(graph.Edges)) != expectedEdges {
		t.Fatalf(
			"expected %d undirected edges, got %d",
			expectedEdges,
			len(graph.Edges),
		)
	}

	seenEdges := make(map[CayleyEdge]struct{}, len(graph.Edges))

	for _, edge := range graph.Edges {
		if edge.From >= edge.To {
			t.Fatalf(
				"edge is not in canonical order: %d -> %d",
				edge.From,
				edge.To,
			)
		}

		if edge.To >= expectedVertices {
			t.Fatalf(
				"edge endpoint out of range: %d -> %d",
				edge.From,
				edge.To,
			)
		}

		if _, exists := seenEdges[edge]; exists {
			t.Fatalf(
				"duplicate undirected edge: %d -- %d",
				edge.From,
				edge.To,
			)
		}

		seenEdges[edge] = struct{}{}

		forward := false
		reverse := false

		for _, neighbor := range graph.Adjacency[edge.From] {
			if neighbor == edge.To {
				forward = true
				break
			}
		}

		for _, neighbor := range graph.Adjacency[edge.To] {
			if neighbor == edge.From {
				reverse = true
				break
			}
		}

		if !forward || !reverse {
			t.Fatalf(
				"edge %d -- %d is not represented symmetrically in adjacency",
				edge.From,
				edge.To,
			)
		}
	}

	if !graph.Connected() {
		t.Fatal("expected Cayley graph to be connected")
	}

	if graph.IsBipartite() != expectedBipartite {
		t.Fatalf(
			"bipartite result mismatch: expected %t, got %t",
			expectedBipartite,
			graph.IsBipartite(),
		)
	}
}

func TestBuildCayleyGraphPGL2(t *testing.T) {
	_, graph := buildTestCayleyGraph(
		t,
		5,
		13,
		2184,
	)

	assertCayleyGraphInvariants(
		t,
		graph,
		2184,
		6,
		true,
	)
}

func TestBuildCayleyGraphPSL2(t *testing.T) {
	_, graph := buildTestCayleyGraph(
		t,
		5,
		29,
		12180,
	)

	assertCayleyGraphInvariants(
		t,
		graph,
		12180,
		6,
		false,
	)
}

func TestBuildCayleyGraphRejectsWrongField(t *testing.T) {
	group, _ := buildTestCayleyGraph(
		t,
		5,
		13,
		2184,
	)

	wrongField, err := algebra.NewField(29)
	if err != nil {
		t.Fatalf("NewField: %v", err)
	}

	_, err = BuildCayleyGraph(group, wrongField)
	if err == nil {
		t.Fatal("expected mismatched field to be rejected")
	}
}

func TestBuildCayleyGraphRejectsUnverifiedGroup(t *testing.T) {
	group, _ := buildTestCayleyGraph(
		t,
		5,
		13,
		2184,
	)

	field, err := algebra.NewField(13)
	if err != nil {
		t.Fatalf("NewField: %v", err)
	}

	group.Verified = false

	_, err = BuildCayleyGraph(group, field)
	if err == nil {
		t.Fatal("expected unverified group to be rejected")
	}
}

func TestBuildCayleyGraphRejectsIncompleteGroup(t *testing.T) {
	parameters, err := NewParameters(5, 13)
	if err != nil {
		t.Fatalf("NewParameters: %v", err)
	}

	group, err := GenerateGroup(parameters, 10)
	if err != nil {
		t.Fatalf("GenerateGroup: %v", err)
	}

	field, err := algebra.NewField(13)
	if err != nil {
		t.Fatalf("NewField: %v", err)
	}

	_, err = BuildCayleyGraph(group, field)
	if err == nil {
		t.Fatal("expected incomplete group to be rejected")
	}
}

func TestBuildCayleyGraphRejectsNonInverseClosedGenerators(t *testing.T) {
	group, _ := buildTestCayleyGraph(
		t,
		5,
		13,
		2184,
	)

	field, err := algebra.NewField(13)
	if err != nil {
		t.Fatalf("NewField: %v", err)
	}

	if len(group.Generators) < 2 {
		t.Fatal("test requires at least two generators")
	}

	group.Generators = group.Generators[:len(group.Generators)-1]

	_, err = BuildCayleyGraph(group, field)
	if err == nil {
		t.Fatal("expected generator set without inverse closure to be rejected")
	}
}
