
package bruhat_tits

import "errors"

// isIndexPNeighbor reports whether child represents one of the
// p+1 neighboring homothety classes generated from parent.
//
// The comparison is made against the complete set of index-p
// sublattices constructed by IndexPSubLattice.
//
// If finite precision prevents deciding whether any candidate
// matches child, ErrInsufficientPrec is returned unless another
// candidate establishes adjacency.
//
// This verifies adjacency of homothety classes. It does not
// establish that a caller-supplied edge label is the canonical
// projective direction of the matching candidate.
func isIndexPNeighbor(
	parent Lattice,
	child Lattice,
) (bool, error) {
	if !parent.Verify() || !child.Verify() {
		return false, ErrInvalidLattice
	}

	if parent.Prime != child.Prime {
		return false, ErrInvalidPrime
	}

	uncertain := false

	for direction := uint64(0); ; direction++ {
		candidate, err := parent.IndexPSubLattice(direction)

		if err != nil {
			if errors.Is(err, ErrInsufficientPrec) {
				uncertain = true
			} else {
				return false, err
			}
		} else {
			equivalent, compareErr := candidate.CompareHomothety(child)

			if compareErr != nil {
				if errors.Is(compareErr, ErrInsufficientPrec) {
					uncertain = true
				} else {
					return false, compareErr
				}
			} else if equivalent {
				return true, nil
			}
		}

		if direction == parent.Prime {
			break
		}
	}

	if uncertain {
		return false, ErrInsufficientPrec
	}

	return false, nil
}
