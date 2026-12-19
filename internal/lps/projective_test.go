
package lps

import "testing"

func TestLPSParameterCases(t *testing.T) {
	tests := []struct {
		name          string
		p             uint64
		q             uint64
		wantLegendre  int
		wantGroup     string
		wantBipartite bool
	}{
		{
			name:          "PGL2 bipartite case",
			p:             5,
			q:             13,
			wantLegendre:  -1,
			wantGroup:     "PGL2",
			wantBipartite: true,
		},
		{
			name:          "PSL2 non-bipartite case",
			p:             5,
			q:             29,
			wantLegendre:  1,
			wantGroup:     "PSL2",
			wantBipartite: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parameters, err := NewParameters(test.p, test.q)
			if err != nil {
				t.Fatal(err)
			}

			if parameters.Legendre != test.wantLegendre {
				t.Fatalf(
					"Legendre symbol: got %d, want %d",
					parameters.Legendre,
					test.wantLegendre,
				)
			}

			if parameters.ProjectiveGroup() != test.wantGroup {
				t.Fatalf(
					"projective group: got %s, want %s",
					parameters.ProjectiveGroup(),
					test.wantGroup,
				)
			}

			if parameters.IsBipartiteCase() != test.wantBipartite {
				t.Fatalf(
					"bipartite classification: got %v, want %v",
					parameters.IsBipartiteCase(),
					test.wantBipartite,
				)
			}
		})
	}
}

func TestRejectInvalidLPSParameters(t *testing.T) {
	tests := [][2]uint64{
		{5, 5},  // equal primes
		{3, 13}, // tree prime not 1 mod 4
		{5, 7},  // reduction prime not 1 mod 4
		{9, 13}, // composite tree parameter
		{5, 21}, // composite reduction parameter
	}

	for _, pair := range tests {
		t.Run("invalid", func(t *testing.T) {
			if _, err := NewParameters(pair[0], pair[1]); err == nil {
				t.Errorf(
					"expected rejection for p=%d, q=%d",
					pair[0],
					pair[1],
				)
			}
		})
	}
}
