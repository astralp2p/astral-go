package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"testing"

	"github.com/astralp2p/astral-go/astral"
)

// TestClauseWriteToDoesNotCopyConstraints encodes one Clause from several goroutines while
// another appends to its Constraints. The codec reaches the Bundle through the Clause's
// pointer; a codec that copies the Bundle reads its mutex and objects without the lock,
// which go test -race reports.
func TestClauseWriteToDoesNotCopyConstraints(t *testing.T) {
	const rounds, encoders = 32, 2
	p := &Clause{Type: "mod.objects.read_object_action", Constraints: astral.NewBundle()}

	var wg sync.WaitGroup
	wg.Add(1 + encoders)
	go func() {
		defer wg.Done()
		for i := range rounds {
			if err := p.Constraints.Append(astral.NewString8(fmt.Sprint("constraint ", i))); err != nil {
				t.Error(err)
			}
		}
	}()
	for range encoders {
		go func() {
			defer wg.Done()
			for range rounds {
				if _, err := p.WriteTo(io.Discard); err != nil {
					t.Error(err)
				}
				if _, err := json.Marshal(p); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	wg.Wait()
}
