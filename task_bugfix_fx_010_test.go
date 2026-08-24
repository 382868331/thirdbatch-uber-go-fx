package fx

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFx010SourceContract(t *testing.T) {
    source, err := os.ReadFile("annotated.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if n > 1 || ft.Out(0) != _typeOfError {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if n > 1 || ft.Out(0) == _typeOfError {") {
        t.Fatalf("mutated source contract is still present")
    }
}
