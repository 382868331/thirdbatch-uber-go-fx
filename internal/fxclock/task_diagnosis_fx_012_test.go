package fxclock

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisFx012SourceContract(t *testing.T) {
    source, err := os.ReadFile("clock.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if d < 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if d <= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
