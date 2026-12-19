
package bruhat_tits

import (
	"errors"
	"fmt"
	"math/big"
)

var (
	ErrInvalidPrime = errors.New(
		"tree parameter must be prime",
	)

	ErrInvalidLattice = errors.New(
		"invalid lattice representation",
	)

	ErrInvalidIndex = errors.New(
		"lattice index must equal the tree prime",
	)
)

// LatticeClass represents a homothety class of rank-two
// Z_p-lattices in Q_p^2.
//
// The basis is represented by a nonsingular rational matrix.
// This is an exact rational representation, not a complete
// p-adic normal form.
type LatticeClass struct {
	A *big.Rat
	B *big.Rat
	C *big.Rat
	D *big.Rat
}

// BruhatTitsTree describes the Bruhat-Tits tree associated
// with PGL(2,Q_p).
type BruhatTitsTree struct {
	Prime uint64
}

// NewBruhatTitsTree constructs a tree parameterized by p.
//
// Prime validation is intentionally delegated to the caller's
// arithmetic layer in a future integration.
func NewBruhatTitsTree(p uint64) (BruhatTitsTree, error) {
	if p < 2 {
		return BruhatTitsTree{}, ErrInvalidPrime
	}

	return BruhatTitsTree{
		Prime: p,
	}, nil
}

// Validate checks that the lattice basis is nonsingular.
func (l LatticeClass) Validate() error {
	if l.A == nil || l.B == nil ||
		l.C == nil || l.D == nil {
		return ErrInvalidLattice
	}

	determinant := new(big.Rat).Sub(
		new(big.Rat).Mul(l.A, l.D),
		new(big.Rat).Mul(l.B, l.C),
	)

	if determinant.Sign() == 0 {
		return ErrInvalidLattice
	}

	return nil
}

// IsAdjacentIndex checks the necessary determinant-index
// condition for neighboring lattice representatives.
//
// This is not a complete Bruhat-Tits adjacency test.
// A complete implementation must additionally establish
// Z_p-lattice inclusion and homothety normalization.
func (t BruhatTitsTree) IsAdjacentIndex(
	index *big.Int,
) bool {
	if index == nil {
		return false
	}

	p := new(big.Int).SetUint64(t.Prime)

	return index.Cmp(p) == 0
}

// TreeDegree returns the regular degree p+1.
func (t BruhatTitsTree) TreeDegree() uint64 {
	return t.Prime + 1
}

// ArithmeticCorrespondence describes the data required
// to establish an arithmetic quotient of the tree.
//
// The fields deliberately remain abstract until the
// quaternion algebra, local embedding, arithmetic subgroup
// and congruence kernel are implemented and verified.
type ArithmeticCorrespondence struct {
	TreePrime      uint64
	ReductionPrime uint64

	QuaternionAlgebra string
	ArithmeticGroup   string
	CongruenceGroup   string
	FiniteGroup       string

	Verified bool
}

// Validate checks the basic parameter consistency.
//
// It does not prove that the arithmetic quotient is
// isomorphic to a particular finite Cayley graph.
func (c ArithmeticCorrespondence) Validate() error {
	if c.TreePrime < 2 {
		return fmt.Errorf(
			"invalid tree prime",
		)
	}

	if c.ReductionPrime < 2 {
		return fmt.Errorf(
			"invalid reduction prime",
		)
	}

	if c.TreePrime == c.ReductionPrime {
		return fmt.Errorf(
			"tree and reduction primes must be distinct",
		)
	}

	if c.QuaternionAlgebra == "" ||
		c.ArithmeticGroup == "" ||
		c.CongruenceGroup == "" ||
		c.FiniteGroup == "" {
		return fmt.Errorf(
			"arithmetic correspondence is incomplete",
		)
	}

	return nil
}

// QuotientDescription returns a symbolic description of
// the intended arithmetic quotient.
//
// This is descriptive metadata, not a constructed quotient.
func (c ArithmeticCorrespondence) QuotientDescription() string {
	return fmt.Sprintf(
		"Gamma(%d) \\ T_%d",
		c.ReductionPrime,
		c.TreePrime,
	)
}
