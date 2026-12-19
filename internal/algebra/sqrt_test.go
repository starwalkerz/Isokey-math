package algebra

import "testing"

func TestSqrtModPrime(t *testing.T) {
	tests := []struct {
		n uint64
		p uint64
	}{
		{12, 13},
		{4, 13},
		{0, 13},
		{9, 17},
		{2, 7},
	}

	for _, test := range tests {
		root, ok, err := SqrtModPrime(test.n, test.p)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("%d should be a square modulo %d", test.n, test.p)
		}

		f, _ := NewField(test.p)
		if f.Mul(root, root) != test.n%test.p {
			t.Errorf("invalid root %d for %d modulo %d", root, test.n, test.p)
		}
	}
}

func TestSqrtModPrimeNonResidue(t *testing.T) {
	_, ok, err := SqrtModPrime(2, 13)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("2 is not a quadratic residue modulo 13")
	}
}