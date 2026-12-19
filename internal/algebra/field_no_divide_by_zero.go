
package algebra

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidModulus = errors.New("modulus must be prime and greater than 1")
	ErrDivisionByZero = errors.New("division by zero")
)

type Field struct {
	modulus uint64
}

func NewField(modulus uint64) (Field, error) {
	if !IsPrime(modulus) {
		return Field{}, ErrInvalidModulus
	}
	return Field{modulus: modulus}, nil
}

func (f Field) Modulus() uint64 {
	return f.modulus
}

func (f Field) Element(x uint64) uint64 {
	if f.modulus == 0 {
		return 0
	}
	return x % f.modulus
}

func (f Field) Add(a, b uint64) uint64 {
	m := f.modulus
	if m == 0 {
		return 0
	}

	a %= m
	b %= m

	if a >= m-b {
		return a - (m - b)
	}
	return a + b
}

func (f Field) Sub(a, b uint64) uint64 {
	m := f.modulus
	if m == 0 {
		return 0
	}

	a %= m
	b %= m

	if a >= b {
		return a - b
	}
	return m - (b - a)
}

func (f Field) Neg(a uint64) uint64 {
	if f.modulus == 0 {
		return 0
	}

	a %= f.modulus
	if a == 0 {
		return 0
	}
	return f.modulus - a
}

func (f Field) Mul(a, b uint64) uint64 {
	m := f.modulus
	if m == 0 {
		return 0
	}

	a %= m
	b %= m

	var result uint64
	for b > 0 {
		if b&1 == 1 {
			result = f.Add(result, a)
		}
		b >>= 1
		if b > 0 {
			a = f.Add(a, a)
		}
	}
	return result
}

func (f Field) Pow(base, exponent uint64) uint64 {
	if f.modulus == 0 {
		return 0
	}

	result := uint64(1)
	base %= f.modulus

	for exponent > 0 {
		if exponent&1 == 1 {
			result = f.Mul(result, base)
		}
		exponent >>= 1
		if exponent > 0 {
			base = f.Mul(base, base)
		}
	}
	return result
}

func (f Field) Inv(a uint64) (uint64, error) {
	if f.modulus == 0 {
		return 0, ErrInvalidModulus
	}

	a %= f.modulus
	if a == 0 {
		return 0, ErrDivisionByZero
	}

	// Fermat's little theorem: a^(m-2) = a^(-1) mod m.
	return f.Pow(a, f.modulus-2), nil
}

func (f Field) Div(a, b uint64) (uint64, error) {
	if f.modulus == 0 {
		return 0, ErrInvalidModulus
	}

	inv, err := f.Inv(b)
	if err != nil {
		return 0, err
	}
	return f.Mul(a, inv), nil
}

// LegendreSymbol returns:
//
//	 0 if a == 0 mod m
//	 1 if a is a nonzero quadratic residue mod m
//	-1 if a is a quadratic non-residue mod m
//
// The field modulus must be an odd prime.
func (f Field) LegendreSymbol(a uint64) (int, error) {
	if f.modulus == 0 {
		return 0, ErrInvalidModulus
	}

	if f.modulus == 2 {
		return 0, fmt.Errorf("Legendre symbol requires an odd prime modulus")
	}

	a %= f.modulus
	if a == 0 {
		return 0, nil
	}

	value := f.Pow(a, (f.modulus-1)/2)
	if value == 1 {
		return 1, nil
	}
	if value == f.modulus-1 {
		return -1, nil
	}

	return 0, fmt.Errorf("unexpected Euler criterion result")
}
