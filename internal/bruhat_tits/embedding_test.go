
package bruhat_tits

import (
	"testing"

	"isokey-math/internal/algebra"
)

func requireMatrixEqual(
	t *testing.T,
	got LocalMatrix2,
	want LocalMatrix2,
) {
	t.Helper()

	if got != want {
		t.Fatalf("matrix mismatch: got %+v, want %+v", got, want)
	}
}

func TestNewEmbeddingMultiplePrecisions(t *testing.T) {
	precisions := []uint64{1, 2, 3, 4, 5}

	for _, precision := range precisions {
		t.Run(
			string(rune('0'+precision)),
			func(t *testing.T) {
				embedding, err := NewEmbedding(5, precision)
				if err != nil {
					t.Fatalf("NewEmbedding: %v", err)
				}

				if !embedding.Verify() {
					t.Fatal("constructed embedding failed verification")
				}

				if embedding.Precision != precision {
					t.Fatalf(
						"precision mismatch: got %d, want %d",
						embedding.Precision,
						precision,
					)
				}
			},
		)
	}
}

func TestNewEmbeddingRejectsInvalidParameters(t *testing.T) {
	tests := []struct {
		name      string
		prime     uint64
		precision uint64
	}{
		{
			name:      "prime congruent to three modulo four",
			prime:     3,
			precision: 2,
		},
		{
			name:      "prime two",
			prime:     2,
			precision: 2,
		},
		{
			name:      "composite",
			prime:     9,
			precision: 2,
		},
		{
			name:      "zero precision",
			prime:     5,
			precision: 0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewEmbedding(
				test.prime,
				test.precision,
			)

			if err == nil {
				t.Fatal("expected invalid parameters to be rejected")
			}
		})
	}
}

func TestEmbeddingBothSquareRoots(t *testing.T) {
	embedding, err := NewEmbedding(5, 4)
	if err != nil {
		t.Fatalf("NewEmbedding: %v", err)
	}

	other := embedding
	other.Epsilon = embedding.Modulus - embedding.Epsilon

	if other.Epsilon == embedding.Epsilon {
		t.Fatal("expected two distinct square roots")
	}

	if !other.Verify() {
		t.Fatal("second square root failed verification")
	}

	if !embedding.Verify() {
		t.Fatal("first square root failed verification")
	}

	quaternion := algebra.Quaternion{
		A: 2,
		B: 3,
		C: 1,
		D: 4,
	}

	first, err := embedding.Embed(quaternion)
	if err != nil {
		t.Fatalf("first Embed: %v", err)
	}

	second, err := other.Embed(quaternion)
	if err != nil {
		t.Fatalf("second Embed: %v", err)
	}

	if first == second {
		t.Fatal("the two embeddings unexpectedly produced identical matrices")
	}

	if !embedding.VerifyNorm(quaternion) {
		t.Fatal("first embedding failed norm verification")
	}

	if !other.VerifyNorm(quaternion) {
		t.Fatal("second embedding failed norm verification")
	}
}

func TestEmbeddingPreservesQuaternionNorm(t *testing.T) {
	embedding, err := NewEmbedding(5, 5)
	if err != nil {
		t.Fatalf("NewEmbedding: %v", err)
	}

	quaternions := []algebra.Quaternion{
		{},
		{A: 1},
		{B: 1},
		{C: 1},
		{D: 1},
		{A: 1, B: 1, C: 1, D: 1},
		{A: 3, B: -2, C: 5, D: -7},
		{A: -11, B: 4, C: -6, D: 2},
	}

	for i, quaternion := range quaternions {
		if !embedding.VerifyNorm(quaternion) {
			t.Errorf(
				"quaternion %d failed norm verification: %+v",
				i,
				quaternion,
			)
		}
	}
}

func TestEmbeddingPreservesQuaternionMultiplication(t *testing.T) {
	embedding, err := NewEmbedding(5, 5)
	if err != nil {
		t.Fatalf("NewEmbedding: %v", err)
	}

	tests := []struct {
		name string
		q    algebra.Quaternion
		r    algebra.Quaternion
	}{
		{
			name: "identity",
			q:    algebra.Quaternion{A: 1},
			r:    algebra.Quaternion{A: 2, B: 3},
		},
		{
			name: "i times j",
			q:    algebra.Quaternion{B: 1},
			r:    algebra.Quaternion{C: 1},
		},
		{
			name: "j times i",
			q:    algebra.Quaternion{C: 1},
			r:    algebra.Quaternion{B: 1},
		},
		{
			name: "general product",
			q:    algebra.Quaternion{A: 2, B: 3, C: -1, D: 4},
			r:    algebra.Quaternion{A: -3, B: 2, C: 5, D: 1},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			product, err := test.q.Mul(test.r)
			if err != nil {
				t.Fatalf("Quaternion.Mul: %v", err)
			}

			embeddedProduct, err := embedding.Embed(product)
			if err != nil {
				t.Fatalf("Embed(product): %v", err)
			}

			embeddedQ, err := embedding.Embed(test.q)
			if err != nil {
				t.Fatalf("Embed(q): %v", err)
			}

			embeddedR, err := embedding.Embed(test.r)
			if err != nil {
				t.Fatalf("Embed(r): %v", err)
			}

			matrixProduct := embeddedQ.Mul(
				embeddedR,
				embedding.Modulus,
			)

			requireMatrixEqual(
				t,
				embeddedProduct,
				matrixProduct,
			)
		})
	}
}

func TestEmbeddingVerifyRejectsInvalidState(t *testing.T) {
	embedding, err := NewEmbedding(5, 3)
	if err != nil {
		t.Fatalf("NewEmbedding: %v", err)
	}

	tests := []struct {
		name      string
		mutate    func(*Embedding)
	}{
		{
			name: "wrong modulus",
			mutate: func(e *Embedding) {
				e.Modulus++
			},
		},
		{
			name: "epsilon outside modulus",
			mutate: func(e *Embedding) {
				e.Epsilon = e.Modulus
			},
		},
		{
			name: "invalid epsilon",
			mutate: func(e *Embedding) {
				e.Epsilon = 0
			},
		},
		{
			name: "invalid prime",
			mutate: func(e *Embedding) {
				e.Prime = 3
			},
		},
		{
			name: "zero precision",
			mutate: func(e *Embedding) {
				e.Precision = 0
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mutated := embedding
			test.mutate(&mutated)

			if mutated.Verify() {
				t.Fatal("invalid embedding state passed verification")
			}
		})
	}
}

func TestEmbeddingRejectsInvalidGeneratorSet(t *testing.T) {
	embedding, err := NewEmbedding(5, 3)
	if err != nil {
		t.Fatalf("NewEmbedding: %v", err)
	}

	if err := embedding.VerifyGenerators(
		[]algebra.Quaternion{
			{A: 1},
			{A: 2, B: 1},
		},
	); err != nil {
		t.Fatalf("VerifyGenerators: %v", err)
	}

	invalid := embedding
	invalid.Epsilon = 0

	if err := invalid.VerifyGenerators(
		[]algebra.Quaternion{{A: 1}},
	); err == nil {
		t.Fatal("expected invalid embedding to be rejected")
	}
}
