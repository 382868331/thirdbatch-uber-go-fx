package fx

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFx019SourceContract(t *testing.T) {
    source, err := os.ReadFile("populate.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "tag = reflect.StructTag(t.ParamTags[0])") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "tag = reflect.StructTag(t.ParamTags[1])") {
        t.Fatalf("mutated source contract is still present")
    }
}
