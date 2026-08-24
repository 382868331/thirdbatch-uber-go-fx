package fx

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFx003SourceContract(t *testing.T) {
    source, err := os.ReadFile("app.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if app.osExit != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if app.osExit == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
