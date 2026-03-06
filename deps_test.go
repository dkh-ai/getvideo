package main

import "testing"

func TestCheckDep_found(t *testing.T) {
	err := checkDep("echo")
	if err != nil {
		t.Fatalf("expected echo to be found, got: %v", err)
	}
}

func TestCheckDep_notFound(t *testing.T) {
	err := checkDep("nonexistent_binary_xyz_123")
	if err == nil {
		t.Fatal("expected error for missing binary")
	}
}

func TestCheckAllDeps_required(t *testing.T) {
	results := checkAllDeps()
	if len(results) == 0 {
		t.Fatal("expected at least one dependency check")
	}
	for _, r := range results {
		if r.name == "" {
			t.Fatal("dependency name should not be empty")
		}
	}
}
