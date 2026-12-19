package algebra

import "fmt"

// SqrtModPrime returns a square root of n modulo prime p.
// It returns false when n is not a quadratic residue.
func SqrtModPrime(n, p uint64) (uint64, bool, error) {
	if !IsPrime(p) {
		return 0, false, ErrInvalidModulus
	}
	if p == 2 {
		return n % 2, true, nil
	}

	f, _ := NewField(p)
	n %= p

	if n == 0 {
		return 0, true, nil
	}

	symbol, err := f.LegendreSymbol(n)
	if err != nil {
		return 0, false, err
	}
	if symbol != 1 {
		return 0, false, nil
	}

	if p%4 == 3 {
		return f.Pow(n, (p+1)/4), true, nil
	}

	// p-1 = q * 2^s, with q odd.
	q := p - 1
	s := 0
	for q&1 == 0 {
		q >>= 1
		s++
	}

	// Find a quadratic non-residue z.
	z := uint64(2)
	for {
		symbol, err := f.LegendreSymbol(z)
		if err != nil {
			return 0, false, err
		}
		if symbol == -1 {
			break
		}
		z++
		if z >= p {
			return 0, false, fmt.Errorf("failed to find quadratic non-residue")
		}
	}

	c := f.Pow(z, q)
	x := f.Pow(n, (q+1)/2)
	t := f.Pow(n, q)
	m := s

	for t != 1 {
		i := 1
		t2 := f.Mul(t, t)

		for t2 != 1 && i < m {
			t2 = f.Mul(t2, t2)
			i++
		}

		if i == m {
			return 0, false, fmt.Errorf("Tonelli-Shanks failed")
		}

		exponent := uint64(1) << uint(m-i-1)
		b := f.Pow(c, exponent)

		x = f.Mul(x, b)
		b2 := f.Mul(b, b)
		t = f.Mul(t, b2)
		c = b2
		m = i
	}

	return x, true, nil
}