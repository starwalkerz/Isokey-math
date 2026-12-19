
package lps

import (
	"testing"
)

func TestGenerateGroupPGL2(t *testing.T) {
	parameters, err := NewParameters(5, 13)
	if err != nil {
		t.Fatalf("NewParameters(5, 13): %v", err)
	}

	group, err := GenerateGroup(parameters, 2184)
	if err != nil {
		t.Fatalf("GenerateGroup: %v", err)
	}

	if group.ExpectedGroup != "PGL2" {
		t.Fatalf(
			"expected PGL2 classification, got %q",
			group.ExpectedGroup,
		)
	}

	if group.ExpectedOrder != 2184 {
		t.Fatalf(
			"expected theoretical order 2184, got %d",
			group.ExpectedOrder,
		)
	}

	if group.ActualOrder != 2184 {
		t.Fatalf(
			"expected actual order 2184, got %d",
			group.ActualOrder,
		)
	}

	if !group.Complete {
		t.Fatal("expected exhaustive traversal")
	}

	if !group.Verified {
		t.Fatal("expected group order verification")
	}

	if len(group.Generators) != 6 {
		t.Fatalf(
			"expected 6 distinct projective generators, got %d",
			len(group.Generators),
		)
	}

	if len(group.Elements) != 2184 {
		t.Fatalf(
			"expected 2184 elements, got %d",
			len(group.Elements),
		)
	}
}

func TestGenerateGroupPSL2(t *testing.T) {
	parameters, err := NewParameters(5, 29)
	if err != nil {
		t.Fatalf("NewParameters(5, 29): %v", err)
	}

	group, err := GenerateGroup(parameters, 12180)
	if err != nil {
		t.Fatalf("GenerateGroup: %v", err)
	}

	if group.ExpectedGroup != "PSL2" {
		t.Fatalf(
			"expected PSL2 classification, got %q",
			group.ExpectedGroup,
		)
	}

	if group.ExpectedOrder != 12180 {
		t.Fatalf(
			"expected theoretical order 12180, got %d",
			group.ExpectedOrder,
		)
	}

	if group.ActualOrder != 12180 {
		t.Fatalf(
			"expected actual order 12180, got %d",
			group.ActualOrder,
		)
	}

	if !group.Complete {
		t.Fatal("expected exhaustive traversal")
	}

	if !group.Verified {
		t.Fatal("expected group order verification")
	}

	if len(group.Generators) != 6 {
		t.Fatalf(
			"expected 6 distinct projective generators, got %d",
			len(group.Generators),
		)
	}

	if len(group.Elements) != 12180 {
		t.Fatalf(
			"expected 12180 elements, got %d",
			len(group.Elements),
		)
	}
}

func TestGenerateGroupResourceLimit(t *testing.T) {
	parameters, err := NewParameters(5, 13)
	if err != nil {
		t.Fatalf("NewParameters(5, 13): %v", err)
	}

	const limit uint64 = 10

	group, err := GenerateGroup(parameters, limit)
	if err != nil {
		t.Fatalf("GenerateGroup: %v", err)
	}

	if group.Complete {
		t.Fatal("resource-limited traversal must be incomplete")
	}

	if group.Verified {
		t.Fatal("incomplete traversal must not be verified")
	}

	if group.ActualOrder != limit {
		t.Fatalf(
			"expected %d stored elements, got %d",
			limit,
			group.ActualOrder,
		)
	}

	if uint64(len(group.Elements)) != limit {
		t.Fatalf(
			"expected %d elements, got %d",
			limit,
			len(group.Elements),
		)
	}

	if group.ExpectedOrder != 2184 {
		t.Fatalf(
			"expected theoretical order 2184, got %d",
			group.ExpectedOrder,
		)
	}
}

func TestGenerateGroupRejectsZeroLimit(t *testing.T) {
	parameters, err := NewParameters(5, 13)
	if err != nil {
		t.Fatalf("NewParameters(5, 13): %v", err)
	}

	_, err = GenerateGroup(parameters, 0)
	if err == nil {
		t.Fatal("expected zero resource limit to be rejected")
	}
}
