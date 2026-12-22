
package bruhat_tits

import "errors"

// indexPNeighborDirection returns the canonical P^1(F_p) direction
// of child relative to the stored basis of parent.
//
// Direction labels follow IndexPSubLattice:
//   - 0 through p-1 represent [1:t].
//   - p represents [0:1].
//
// The comparison is made against all p+1 index-p sublattices.
//
// If no candidate matches and at least one comparison could not
// be decided at the available precision, ErrInsufficientPrec
// is returned.
//
// If every candidate is distinguishable and none matches,
// ErrInvalidEdge is returned.
func indexPNeighborDirection(
	parent Lattice,
	child Lattice,
) (uint64, error) {
	if !parent.Verify() || !child.Verify() {
		return 0, ErrInvalidLattice
	}

	if parent.Prime != child.Prime {
		return 0, ErrInvalidPrime
	}

	uncertain := false

	for direction := uint64(0); ; direction++ {
		candidate, err := parent.IndexPSubLattice(direction)

		if err != nil {
			if errors.Is(err, ErrInsufficientPrec) {
				uncertain = true
			} else {
				return 0, err
			}
		} else {
			equivalent, compareErr := candidate.CompareHomothety(child)

			if compareErr != nil {
				if errors.Is(compareErr, ErrInsufficientPrec) {
					uncertain = true
				} else {
					return 0, compareErr
				}
			} else if equivalent {
				return direction, nil
			}
		}

		if direction == parent.Prime {
			break
		}
	}

	if uncertain {
		return 0, ErrInsufficientPrec
	}

	return 0, ErrInvalidEdge
}
