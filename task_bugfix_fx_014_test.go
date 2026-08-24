package fx

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFx014SourceContract(t *testing.T) {
    source, err := os.ReadFile("module.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "ModuleTrace:     append([]string{p.Stack[0].String()}, m.trace...),") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "ModuleTrace:     append([]string{p.Stack[1].String()}, m.trace...),") {
        t.Fatalf("mutated source contract is still present")
    }
}
