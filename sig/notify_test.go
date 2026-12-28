package sig

import "testing"

func TestNotifyKeepsOnePendingWake(t *testing.T) {
	ch := New()

	Notify(ch)
	Notify(ch) // must not block

	select {
	case <-ch:
	default:
		t.Fatal("no wake is pending after Notify")
	}

	select {
	case <-ch:
		t.Fatal("two calls left two wakes, want one")
	default:
	}
}
