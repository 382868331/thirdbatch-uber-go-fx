package fx

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFx018SourceContract(t *testing.T) {
    source, err := os.ReadFile("app.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "defer cancel()") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "cancel()") {
        t.Fatalf("mutated source contract is still present")
    }
}
