package lifecycle

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisFx016SourceContract(t *testing.T) {
    source, err := os.ReadFile("lifecycle.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if ctx == nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if false && ctx == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
