package fx

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFx006SourceContract(t *testing.T) {
    source, err := os.ReadFile("extract.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "targets[i-1].Set(result.Field(i))") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "targets[i+ 1].Set(result.Field(i))") {
        t.Fatalf("mutated source contract is still present")
    }
}
