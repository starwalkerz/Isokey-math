package algebra

func IsPrime(n uint64) bool {
	if n < 2 {
		return false
	}

	smallPrimes := [...]uint64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37}
	for _, p := range smallPrimes {
		if n == p {
			return true
		}
		if n%p == 0 {
			return false
		}
	}

	// Write n-1 = d * 2^s, with d odd.
	d := n - 1
	s := 0
	for d&1 == 0 {
		d >>= 1
		s++
	}

	f := Field{modulus: n}
	bases := [...]uint64{
		2,
		325,
		9375,
		28178,
		450775,
		9780504,
		1795265022,
	}

	for _, base := range bases {
		a := base % n
		if a == 0 {
			continue
		}

		x := f.Pow(a, d)
		if x == 1 || x == n-1 {
			continue
		}

		composite := true
		for r := 1; r < s; r++ {
			x = f.Mul(x, x)
			if x == n-1 {
				composite = false
				break
			}
		}

		if composite {
			return false
		}
	}

	return true
}