
package bruhat_tits

import (
	"errors"
	"fmt"
	"math/big"

	"isokey-math/internal/algebra"
	"isokey-math/internal/lps"
)

var (
	ErrInvalidCorrespondence = errors.New("invalid LPS correspondence")
	ErrGeneratorCardinality  = errors.New("LPS generator cardinality mismatch")
	ErrDuplicateReduction    = errors.New("duplicate projective reduction")
	ErrDuplicateNeighbor     = errors.New("duplicate Bruhat-Tits neighbor")
	ErrInvalidLocalAction    = errors.New("invalid local lattice action")
	ErrNormMismatch          = errors.New("quaternion norm mismatch")
)

// LPSCorrespondence connects:
//
//   - Hamilton quaternion generators;
//   - the local quaternion embedding at p;
//   - the Bruhat-Tits tree at p;
//   - finite-field reduction modulo q.
//
// The correspondence is an arithmetic construction.
// It does not claim that the finite Cayley graph is the
// Bruhat-Tits tree itself.
type LPSCorrespondence struct {
	TreePrime     uint64
	ReductionPrime uint64
	Precision     uint64

	Generators []algebra.Quaternion

	Embedding  Embedding
	Reduction  lps.Reduction

	Tree *Tree

	LocalGenerators  []LocalMatrix2
	FiniteGenerators []lps.Matrix2
}

// NewLPSCorrespondence constructs and verifies the first
// arithmetic connection between the LPS generators and
// the Bruhat-Tits tree.
//
// Requirements:
//
//   - p and q are distinct primes;
//   - p = q = 1 mod 4;
//   - generators have norm p;
//   - local embedding preserves quaternion norm;
//   - finite reductions preserve quaternion norm;
//   - the p+1 local generators define distinct tree neighbors;
//   - finite projective reductions are distinct.
func NewLPSCorrespondence(
	p, q, precision uint64,
) (*LPSCorrespondence, error) {
	if p == q {
		return nil, fmt.Errorf(
			"%w: tree and reduction primes must differ",
			ErrInvalidCorrespondence,
		)
	}

	if !algebra.IsPrime(p) || p%4 != 1 {
		return nil, fmt.Errorf(
			"%w: invalid tree prime",
			ErrInvalidCorrespondence,
		)
	}

	if !algebra.IsPrime(q) || q%4 != 1 {
		return nil, fmt.Errorf(
			"%w: invalid reduction prime",
			ErrInvalidCorrespondence,
		)
	}

	if precision < 2 {
		return nil, fmt.Errorf(
			"%w: precision must be at least two",
			ErrInvalidCorrespondence,
		)
	}

	generators, err := lps.LPSGenerators(p)
	if err != nil {
		return nil, err
	}

	if uint64(len(generators)) != p+1 {
		return nil, ErrGeneratorCardinality
	}

	embedding, err := NewEmbedding(p, precision)
	if err != nil {
		return nil, err
	}

	reduction, err := lps.NewReduction(q)
	if err != nil {
		return nil, err
	}

	correspondence := &LPSCorrespondence{
		TreePrime:      p,
		ReductionPrime: q,
		Precision:     precision,

		Generators: generators,

		Embedding: embedding,
		Reduction: reduction,
	}

	if err := correspondence.buildLocalGenerators(); err != nil {
		return nil, err
	}

	if err := correspondence.buildFiniteGenerators(); err != nil {
		return nil, err
	}

	if err := correspondence.buildFirstShell(); err != nil {
		return nil, err
	}

	if err := correspondence.Verify(); err != nil {
		return nil, err
	}

	return correspondence, nil
}

// buildLocalGenerators constructs the local matrix
// representation of every quaternionic generator.
func (c *LPSCorrespondence) buildLocalGenerators() error {
	c.LocalGenerators = make(
		[]LocalMatrix2,
		0,
		len(c.Generators),
	)

	for i, generator := range c.Generators {
		if generator.Norm().Cmp(
			new(big.Int).SetUint64(c.TreePrime),
		) != 0 {
			return fmt.Errorf(
				"%w: generator %d",
				ErrNormMismatch,
				i,
			)
		}

		matrix, err := c.Embedding.Embed(generator)
		if err != nil {
			return err
		}

		if !c.Embedding.VerifyNorm(generator) {
			return fmt.Errorf(
				"%w: local embedding generator %d",
				ErrNormMismatch,
				i,
			)
		}

		if matrix.Determinant(c.Embedding.Modulus) !=
			c.TreePrime%c.Embedding.Modulus {
			return fmt.Errorf(
				"%w: local determinant generator %d",
				ErrNormMismatch,
				i,
			)
		}

		c.LocalGenerators = append(
			c.LocalGenerators,
			matrix,
		)
	}

	return nil
}

// buildFiniteGenerators constructs the existing LPS finite-field
// matrix representation modulo q.
func (c *LPSCorrespondence) buildFiniteGenerators() error {
	c.FiniteGenerators = make(
		[]lps.Matrix2,
		0,
		len(c.Generators),
	)

	for i, generator := range c.Generators {
		if !c.Reduction.VerifyNorm(generator) {
			return fmt.Errorf(
				"%w: finite reduction generator %d",
				ErrNormMismatch,
				i,
			)
		}

		matrix := c.Reduction.Map(generator)

		expected := c.TreePrime % c.ReductionPrime

		if matrix.Det(c.ReductionField()) != expected {
			return fmt.Errorf(
				"%w: finite determinant generator %d",
				ErrNormMismatch,
				i,
			)
		}

		c.FiniteGenerators = append(
			c.FiniteGenerators,
			matrix,
		)
	}

	return nil
}

// ReductionField returns the finite field associated with
// the existing Reduction object.
//
// The field is reconstructed from the known reduction prime
// to avoid exposing internal Reduction state.
func (c *LPSCorrespondence) ReductionField() algebra.Field {
	field, _ := algebra.NewField(c.ReductionPrime)
	return field
}

// buildFirstShell constructs the root and its p+1 neighboring
// lattice classes using the local quaternionic generators.
//
// Each local generator has determinant p. Its image modulo p
// therefore has rank one, defining a line in F_p^2.
//
// Distinct image lines define distinct index-p sublattices
// of the root lattice.
func (c *LPSCorrespondence) buildFirstShell() error {
	root, err := IdentityLattice(
		c.TreePrime,
		c.Precision,
	)
	if err != nil {
		return err
	}

	tree, err := NewTree(root)
	if err != nil {
		return err
	}

	seen := make(map[string]struct{})

	for i, matrix := range c.LocalGenerators {
		line, err := localImageLine(
			matrix,
			c.TreePrime,
		)
		if err != nil {
			return fmt.Errorf(
				"generator %d: %w",
				i,
				err,
			)
		}

		if _, exists := seen[line]; exists {
			return fmt.Errorf(
				"%w: generator %d",
				ErrDuplicateNeighbor,
				i,
			)
		}

		seen[line] = struct{}{}

		child, err := applyLocalMatrix(
			root,
			matrix,
		)
		if err != nil {
			return fmt.Errorf(
				"generator %d: %w",
				i,
				err,
			)
		}

		_, err = tree.AddChild(
			tree.Root,
			uint64(i),
			child,
		)
		if err != nil {
			return err
		}
	}

	if uint64(len(seen)) != c.TreePrime+1 {
		return ErrDuplicateNeighbor
	}

	if uint64(len(tree.vertices[tree.Root].Children)) !=
		c.TreePrime+1 {
		return ErrGeneratorCardinality
	}

	if err := tree.Validate(); err != nil {
		return err
	}

	c.Tree = tree

	return nil
}

// Verify checks the arithmetic consistency of the correspondence.
//
// It verifies:
//
//   - generator cardinality;
//   - quaternion norm;
//   - local embedding norm;
//   - finite reduction norm;
//   - distinct local neighboring directions;
//   - distinct projective finite reductions;
//   - first-shell tree structure.
func (c *LPSCorrespondence) Verify() error {
	if c == nil {
		return ErrInvalidCorrespondence
	}

	if c.TreePrime == c.ReductionPrime ||
		c.Precision < 2 {
		return ErrInvalidCorrespondence
	}

	expectedCount := c.TreePrime + 1

	if uint64(len(c.Generators)) != expectedCount ||
		uint64(len(c.LocalGenerators)) != expectedCount ||
		uint64(len(c.FiniteGenerators)) != expectedCount {
		return ErrGeneratorCardinality
	}

	if !c.Embedding.Verify() {
		return ErrInvalidEmbedding
	}

	if c.Embedding.Prime != c.TreePrime {
		return ErrInvalidEmbedding
	}

	if c.Reduction.Modulus() != c.ReductionPrime {
		return ErrInvalidCorrespondence
	}

	for i, generator := range c.Generators {
		expectedNorm := new(big.Int).SetUint64(c.TreePrime)

		if generator.Norm().Cmp(expectedNorm) != 0 {
			return fmt.Errorf(
				"%w: generator %d",
				ErrNormMismatch,
				i,
			)
		}

		if !c.Embedding.VerifyNorm(generator) {
			return fmt.Errorf(
				"%w: local generator %d",
				ErrNormMismatch,
				i,
			)
		}

		if !c.Reduction.VerifyNorm(generator) {
			return fmt.Errorf(
				"%w: finite generator %d",
				ErrNormMismatch,
				i,
			)
		}
	}

	if err := verifyProjectiveDistinctness(
		c.FiniteGenerators,
		c.ReductionField(),
	); err != nil {
		return err
	}

	if c.Tree == nil {
		return ErrInvalidCorrespondence
	}

	if err := c.Tree.Validate(); err != nil {
		return err
	}

	root, err := c.Tree.Vertex(c.Tree.Root)
	if err != nil {
		return err
	}

	if uint64(len(root.Children)) != expectedCount {
		return ErrGeneratorCardinality
	}

	return nil
}

// applyLocalMatrix applies a local matrix to a lattice basis.
//
// If the matrix is M and the lattice basis is B, the new basis
// is M*B.
//
// Common powers of p are normalized and transferred into Scale.
func applyLocalMatrix(
	lattice Lattice,
	matrix LocalMatrix2,
) (Lattice, error) {
	modulus, err := pAdicModulus(
		lattice.Prime,
		lattice.Precision,
	)
	if err != nil {
		return Lattice{}, err
	}

	result := multiplyMatricesMod(
		[4]uint64{
			matrix.A,
			matrix.B,
			matrix.C,
			matrix.D,
		},
		lattice.Basis(),
		modulus,
	)

	normalized, err := NewLattice(
		lattice.Prime,
		lattice.Precision,
		result[0],
		result[1],
		result[2],
		result[3],
	)
	if err != nil {
		return Lattice{}, fmt.Errorf(
			"%w: %v",
			ErrInvalidLocalAction,
			err,
		)
	}

	// NewLattice records the common p-adic valuation.
	// Preserve the existing lattice scale as well.
	scale := new(big.Int).Add(
		big.NewInt(lattice.Scale),
		big.NewInt(normalized.Scale),
	)

	if !scale.IsInt64() {
		return Lattice{}, ErrLatticeOverflow
	}

	normalized.Scale = scale.Int64()

	return normalized, nil
}

// localImageLine extracts the projective image line of a
// rank-one matrix modulo p.
//
// A determinant divisible by p ensures rank at most one.
// A nonzero matrix ensures rank exactly one.
//
// The returned string is a canonical P^1(F_p) coordinate.
func localImageLine(
	matrix LocalMatrix2,
	prime uint64,
) (string, error) {
	a := matrix.A % prime
	b := matrix.B % prime
	c := matrix.C % prime
	d := matrix.D % prime

	determinant := determinantMod(
		a,
		b,
		c,
		d,
		prime,
	)

	if determinant != 0 {
		return "", ErrInvalidLocalAction
	}

	// Use the first nonzero column.
	var x, y uint64

	if a != 0 || c != 0 {
		x, y = a, c
	} else {
		x, y = b, d
	}

	if x == 0 && y == 0 {
		return "", ErrInvalidLocalAction
	}

	if x == 0 {
		return "infinity", nil
	}

	inverse := new(big.Int).ModInverse(
		new(big.Int).SetUint64(x),
		new(big.Int).SetUint64(prime),
	)

	if inverse == nil {
		return "", ErrInvalidLocalAction
	}

	coordinate := new(big.Int).Mul(
		new(big.Int).SetUint64(y),
		inverse,
	)

	coordinate.Mod(
		coordinate,
		new(big.Int).SetUint64(prime),
	)

	return coordinate.String(), nil
}

// verifyProjectiveDistinctness checks that no two finite matrices
// represent the same element of PGL_2(F_q).
//
// Two nonzero matrices M and N are projectively equivalent
// precisely when N = lambda*M for some nonzero lambda in F_q.
func verifyProjectiveDistinctness(
	matrices []lps.Matrix2,
	field algebra.Field,
) error {
	for i := 0; i < len(matrices); i++ {
		for j := i + 1; j < len(matrices); j++ {
			if projectivelyEqual(
				matrices[i],
				matrices[j],
				field,
			) {
				return fmt.Errorf(
					"%w: generators %d and %d",
					ErrDuplicateReduction,
					i,
					j,
				)
			}
		}
	}

	return nil
}

func projectivelyEqual(
	a, b lps.Matrix2,
	field algebra.Field,
) bool {
	left := [4]uint64{
		a.A, a.B, a.C, a.D,
	}

	right := [4]uint64{
		b.A, b.B, b.C, b.D,
	}

	var pivot int

	for pivot = 0; pivot < 4; pivot++ {
		if left[pivot] != 0 {
			break
		}
	}

	if pivot == 4 {
		return false
	}

	if right[pivot] == 0 {
		return false
	}

	for i := 0; i < 4; i++ {
		if field.Mul(left[i], right[pivot]) !=
			field.Mul(right[i], left[pivot]) {
			return false
		}
	}

	return true
}
