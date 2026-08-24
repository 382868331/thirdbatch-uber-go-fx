package test

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisFx004SourceContract(t *testing.T) {
    source, err := os.ReadFile("fake.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "<-done") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "<=-done") {
        t.Fatalf("mutated source contract is still present")
    }
}
