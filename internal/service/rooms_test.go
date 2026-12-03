package service

import "testing"

func TestNormalizeUserName(t *testing.T) {
	name, err := NormalizeUserName("  Alice   Smith ")
	if err != nil {
		t.Fatalf("expected valid name: %v", err)
	}
	if name != "Alice Smith" {
		t.Fatalf("expected collapsed whitespace, got %q", name)
	}
}

func TestNormalizeGroupName(t *testing.T) {
	name, err := NormalizeGroupName("  Project   Alpha ")
	if err != nil {
		t.Fatalf("expected valid group: %v", err)
	}
	if name != "project alpha" {
		t.Fatalf("expected lowercase collapsed whitespace, got %q", name)
	}
}

func TestNormalizeUserNameRequiresValue(t *testing.T) {
	if _, err := NormalizeUserName("   "); err == nil {
		t.Fatal("expected empty user name to fail")
	}
}
