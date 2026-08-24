package fx

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisFx008SourceContract(t *testing.T) {
    source, err := os.ReadFile("annotated.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := 1; i < paramType.NumField(); i++ {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := 1; i <= paramType.NumField(); i++ {") {
        t.Fatalf("mutated source contract is still present")
    }
}
