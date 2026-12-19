
package lps

import (
	"fmt"
	"math"
)

type SpectrumOptions struct {
	MaxIterations int
	Tolerance     float64
	Seed          int64
}

type SpectrumResult struct {
	Eigenvalues []float64
	Residuals   []float64

	Iterations int
	Converged  bool
	Complete   bool

	Bipartite          bool
	TrivialEigenvalues []float64

	RamanujanBound           float64
	MaxNontrivialAbs         float64
	RamanujanBoundSatisfied  bool
}

// AnalyzeSpectrum computes the complete nontrivial numerical
// spectrum of a connected undirected regular graph.
//
// The constant eigenvector is excluded. For bipartite graphs,
// the alternating-sign eigenvector is excluded as well.
//
// Unlike a single-start Lanczos calculation, this implementation
// constructs an orthonormal basis of the entire nontrivial
// invariant subspace. Consequently, early Krylov breakdown
// cannot silently omit eigenspaces.
//
// This implementation is intended as an exhaustive numerical
// reference for finite graphs. Its memory and computational
// costs are quadratic and cubic, respectively, in the dimension
// of the nontrivial spectral subspace.
//
// Numerical computation is not a formal proof of the Ramanujan
// property.
func AnalyzeSpectrum(
	g CayleyGraph,
	options SpectrumOptions,
) (SpectrumResult, error) {
	if options.MaxIterations <= 0 {
		return SpectrumResult{}, fmt.Errorf(
			"maximum iterations must be positive",
		)
	}

	if options.Tolerance <= 0 ||
		math.IsNaN(options.Tolerance) ||
		math.IsInf(options.Tolerance, 0) {
		return SpectrumResult{}, fmt.Errorf(
			"tolerance must be finite and positive",
		)
	}

	colors, bipartite, err := validateSpectrumGraph(g)
	if err != nil {
		return SpectrumResult{}, err
	}

	n := len(g.Vertices)

	trivial := make([][]float64, 0, 2)

	scale := 1 / math.Sqrt(float64(n))

	constant := make([]float64, n)
	for i := range constant {
		constant[i] = scale
	}
	trivial = append(trivial, constant)

	if bipartite {
		sign := make([]float64, n)
		for i := range sign {
			if colors[i] == 0 {
				sign[i] = scale
			} else {
				sign[i] = -scale
			}
		}
		trivial = append(trivial, sign)
	}

	dimension := n - len(trivial)

	if dimension <= 0 {
		return SpectrumResult{}, fmt.Errorf(
			"graph has no nontrivial spectral subspace",
		)
	}

	// Construct a complete orthonormal basis for the
	// orthogonal complement of the trivial eigenspace.
	basis := make([][]float64, 0, dimension)

	for coordinate := 0; coordinate < n; coordinate++ {
		candidate := make([]float64, n)
		candidate[coordinate] = 1

		projectOut(candidate, trivial)
		projectOut(candidate, basis)

		norm := vectorNorm(candidate)

		if norm <= options.Tolerance {
			continue
		}

		scaleVector(candidate, 1/norm)

		// A second orthogonalization pass controls
		// accumulated floating-point error.
		projectOut(candidate, trivial)
		projectOut(candidate, basis)

		norm = vectorNorm(candidate)

		if norm <= options.Tolerance {
			continue
		}

		scaleVector(candidate, 1/norm)
		basis = append(basis, candidate)

		if len(basis) == dimension {
			break
		}
	}

	if len(basis) != dimension {
		return SpectrumResult{}, fmt.Errorf(
			"failed to construct complete nontrivial basis: got %d, want %d",
			len(basis),
			dimension,
		)
	}

	// Construct the symmetric adjacency operator restricted
	// to the complete nontrivial spectral subspace.
	matrix := make([][]float64, dimension)

	images := make([][]float64, dimension)

	for j := 0; j < dimension; j++ {
		images[j] = adjacencyMultiply(g.Adjacency, basis[j])
	}

	for i := 0; i < dimension; i++ {
		matrix[i] = make([]float64, dimension)

		for j := i; j < dimension; j++ {
			value := dotProduct(basis[i], images[j])

			matrix[i][j] = value
			matrix[j][i] = value
		}
	}

	eigenvalues, eigenvectors, iterations, converged, err :=
		symmetricEigen(
			matrix,
			options.MaxIterations,
			options.Tolerance,
		)

	if err != nil {
		return SpectrumResult{}, err
	}

	residuals := make([]float64, dimension)
	maxAbs := 0.0

	// Lift every eigenvector into the original vertex space
	// and calculate its actual adjacency residual.
	for column := 0; column < dimension; column++ {
		lifted := make([]float64, n)

		for j := 0; j < dimension; j++ {
			addScaled(
				lifted,
				basis[j],
				eigenvectors[j][column],
			)
		}

		applied := adjacencyMultiply(g.Adjacency, lifted)

		addScaled(
			applied,
			lifted,
			-eigenvalues[column],
		)

		residuals[column] = vectorNorm(applied)

		maxAbs = math.Max(
			maxAbs,
			math.Abs(eigenvalues[column]),
		)
	}

	bound := 2 * math.Sqrt(float64(g.Degree-1))

	result := SpectrumResult{
		Eigenvalues:       eigenvalues,
		Residuals:         residuals,
		Iterations:        iterations,
		Converged:         converged,
		Complete:          true,
		Bipartite:         bipartite,
		RamanujanBound:    bound,
		MaxNontrivialAbs:  maxAbs,
	}

	result.TrivialEigenvalues = append(
		result.TrivialEigenvalues,
		float64(g.Degree),
	)

	if bipartite {
		result.TrivialEigenvalues = append(
			result.TrivialEigenvalues,
			-float64(g.Degree),
		)
	}

	residualsAcceptable := true

	for _, residual := range residuals {
		if residual > options.Tolerance {
			residualsAcceptable = false
			break
		}
	}

	result.RamanujanBoundSatisfied =
		result.Complete &&
			result.Converged &&
			residualsAcceptable &&
			maxAbs <= bound+options.Tolerance

	return result, nil
}

// validateSpectrumGraph validates the adjacency representation,
// connectivity, regularity and bipartiteness.
func validateSpectrumGraph(
	g CayleyGraph,
) ([]int8, bool, error) {
	n := len(g.Vertices)

	if n == 0 {
		return nil, false, fmt.Errorf(
			"graph contains no vertices",
		)
	}

	if len(g.Adjacency) != n {
		return nil, false, fmt.Errorf(
			"adjacency size does not match vertex count",
		)
	}

	if g.Degree < 2 {
		return nil, false, fmt.Errorf(
			"spectral analysis requires degree at least two",
		)
	}

	neighborSets := make([]map[uint64]struct{}, n)

	for i, neighbors := range g.Adjacency {
		if uint64(len(neighbors)) != g.Degree {
			return nil, false, fmt.Errorf(
				"vertex %d has incorrect degree",
				i,
			)
		}

		set := make(
			map[uint64]struct{},
			len(neighbors),
		)

		for _, neighbor := range neighbors {
			if neighbor >= uint64(n) {
				return nil, false, fmt.Errorf(
					"vertex %d has out-of-range neighbor %d",
					i,
					neighbor,
				)
			}

			if neighbor == uint64(i) {
				return nil, false, fmt.Errorf(
					"self-loop at vertex %d",
					i,
				)
			}

			if _, exists := set[neighbor]; exists {
				return nil, false, fmt.Errorf(
					"duplicate neighbor at vertex %d",
					i,
				)
			}

			set[neighbor] = struct{}{}
		}

		neighborSets[i] = set
	}

	for from, neighbors := range neighborSets {
		for to := range neighbors {
			if _, exists := neighborSets[to][uint64(from)]; !exists {
				return nil, false, fmt.Errorf(
					"asymmetric adjacency: %d -> %d",
					from,
					to,
				)
			}
		}
	}

	colors := make([]int8, n)

	for i := range colors {
		colors[i] = -1
	}

	queue := make([]uint64, 1, n)
	queue[0] = 0
	colors[0] = 0

	bipartite := true

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		for neighbor := range neighborSets[current] {
			if colors[neighbor] == -1 {
				colors[neighbor] = 1 - colors[current]
				queue = append(queue, neighbor)
				continue
			}

			if colors[neighbor] == colors[current] {
				bipartite = false
			}
		}
	}

	if len(queue) != n {
		return nil, false, fmt.Errorf(
			"graph is disconnected",
		)
	}

	return colors, bipartite, nil
}

func adjacencyMultiply(
	adjacency [][]uint64,
	vector []float64,
) []float64 {
	result := make([]float64, len(adjacency))

	for vertex, neighbors := range adjacency {
		sum := 0.0

		for _, neighbor := range neighbors {
			sum += vector[neighbor]
		}

		result[vertex] = sum
	}

	return result
}

func projectOut(
	vector []float64,
	basis [][]float64,
) {
	for _, direction := range basis {
		coefficient := dotProduct(direction, vector)
		addScaled(vector, direction, -coefficient)
	}
}

func dotProduct(a, b []float64) float64 {
	sum := 0.0

	for i := range a {
		sum += a[i] * b[i]
	}

	return sum
}

func vectorNorm(vector []float64) float64 {
	return math.Sqrt(dotProduct(vector, vector))
}

func scaleVector(
	vector []float64,
	scale float64,
) {
	for i := range vector {
		vector[i] *= scale
	}
}

func addScaled(
	target []float64,
	source []float64,
	scale float64,
) {
	for i := range target {
		target[i] += scale * source[i]
	}
}

// symmetricEigen diagonalizes a real symmetric matrix using
// cyclic Jacobi rotations.
//
// Eigenvectors are returned as columns.
// MaxIterations specifies the maximum number of full sweeps.
func symmetricEigen(
	input [][]float64,
	maxSweeps int,
	tolerance float64,
) ([]float64, [][]float64, int, bool, error) {
	n := len(input)

	if n == 0 || maxSweeps <= 0 {
		return nil, nil, 0, false, fmt.Errorf(
			"invalid symmetric matrix dimensions or iteration limit",
		)
	}

	matrix := make([][]float64, n)
	vectors := make([][]float64, n)

	for i := 0; i < n; i++ {
		if len(input[i]) != n {
			return nil, nil, 0, false, fmt.Errorf(
				"matrix must be square",
			)
		}

		matrix[i] = append([]float64(nil), input[i]...)
		vectors[i] = make([]float64, n)
		vectors[i][i] = 1

		for j := 0; j < n; j++ {
			if math.Abs(input[i][j]-input[j][i]) > tolerance {
				return nil, nil, 0, false, fmt.Errorf(
					"matrix is not symmetric",
				)
			}
		}
	}

	converged := false
	iterations := 0

	for sweep := 0; sweep < maxSweeps; sweep++ {
		iterations = sweep + 1
		maxOffDiagonal := 0.0

		for p := 0; p < n; p++ {
			for q := p + 1; q < n; q++ {
				maxOffDiagonal = math.Max(
					maxOffDiagonal,
					math.Abs(matrix[p][q]),
				)
			}
		}

		if maxOffDiagonal <= tolerance {
			converged = true
			break
		}

		for p := 0; p < n; p++ {
			for q := p + 1; q < n; q++ {
				apq := matrix[p][q]

				if math.Abs(apq) <= tolerance {
					continue
				}

				tau := (matrix[q][q] - matrix[p][p]) /
					(2 * apq)

				t := 1.0

				if tau >= 0 {
					t = 1 / (tau + math.Sqrt(1+tau*tau))
				} else {
					t = -1 / (-tau + math.Sqrt(1+tau*tau))
				}

				c := 1 / math.Sqrt(1+t*t)
				s := t * c

				app := matrix[p][p]
				aqq := matrix[q][q]

				matrix[p][p] = app - t*apq
				matrix[q][q] = aqq + t*apq

				matrix[p][q] = 0
				matrix[q][p] = 0

				for k := 0; k < n; k++ {
					if k == p || k == q {
						continue
					}

					akp := matrix[k][p]
					akq := matrix[k][q]

					matrix[k][p] = c*akp - s*akq
					matrix[p][k] = matrix[k][p]

					matrix[k][q] = s*akp + c*akq
					matrix[q][k] = matrix[k][q]
				}

				for k := 0; k < n; k++ {
					vkp := vectors[k][p]
					vkq := vectors[k][q]

					vectors[k][p] = c*vkp - s*vkq
					vectors[k][q] = s*vkp + c*vkq
				}
			}
		}
	}

	if !converged {
		maxOffDiagonal := 0.0

		for p := 0; p < n; p++ {
			for q := p + 1; q < n; q++ {
				maxOffDiagonal = math.Max(
					maxOffDiagonal,
					math.Abs(matrix[p][q]),
				)
			}
		}

		converged = maxOffDiagonal <= tolerance
	}

	if !converged {
		return nil, nil, iterations, false, fmt.Errorf(
			"symmetric eigensolver failed to converge",
		)
	}

	order := make([]int, n)

	for i := range order {
		order[i] = i
	}

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if matrix[order[j]][order[j]] <
				matrix[order[i]][order[i]] {
				order[i], order[j] = order[j], order[i]
			}
		}
	}

	eigenvalues := make([]float64, n)
	sortedVectors := make([][]float64, n)

	for i := range sortedVectors {
		sortedVectors[i] = make([]float64, n)
	}

	for column, original := range order {
		eigenvalues[column] = matrix[original][original]

		for row := 0; row < n; row++ {
			sortedVectors[row][column] =
				vectors[row][original]
		}
	}

	return eigenvalues, sortedVectors, iterations, true, nil
}
