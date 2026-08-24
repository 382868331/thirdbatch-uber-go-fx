package fx

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixFx002SourceContract(t *testing.T) {
    source, err := os.ReadFile("signal.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "func (recv *signalReceivers) Wait() <-chan ShutdownSignal {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "func (recv *signalReceivers) Wait() <=-chan ShutdownSignal {") {
        t.Fatalf("mutated source contract is still present")
    }
}
