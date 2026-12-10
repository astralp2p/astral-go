package astral

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

// UnmarshalJSON replaces a Bundle's contents with the decoded list, or leaves them as
// they were when the list does not decode. It used to reset the index and append to the
// old objects, so Fetch lost the old objects while Objects still listed them.

// objectIDs returns the Object IDs of objects, in order.
func objectIDs(t *testing.T, objects []Object) []*ObjectID {
	t.Helper()

	ids := make([]*ObjectID, 0, len(objects))
	for _, o := range objects {
		id, err := ResolveObjectID(o)
		if err != nil {
			t.Fatalf("ResolveObjectID: %v", err)
		}
		ids = append(ids, id)
	}
	return ids
}

// requireObjects fails the test unless b lists exactly want, in order, and Fetch finds each.
func requireObjects(t *testing.T, b *Bundle, want []Object) {
	t.Helper()

	got := objectIDs(t, b.Objects())
	wantIDs := objectIDs(t, want)
	if len(got) != len(wantIDs) {
		t.Fatalf("bundle lists %v objects, want %v", len(got), len(wantIDs))
	}
	for i, id := range wantIDs {
		if !got[i].IsEqual(id) {
			t.Fatalf("object %v is %v, want %v", i, got[i], id)
		}
		if b.Fetch(*id) == nil {
			t.Fatalf("Fetch does not find %v", id)
		}
	}
}

func TestBundleUnmarshalJSONReplacesContents(t *testing.T) {
	old := []Object{NewString8("old a"), NewString8("old b")}
	list := []Object{NewString8("new a"), NewString8("new b")}

	b := NewBundle()
	if err := b.Append(old...); err != nil {
		t.Fatalf("Append: %v", err)
	}
	src := NewBundle()
	if err := src.Append(list...); err != nil {
		t.Fatalf("Append: %v", err)
	}
	payload, err := src.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}

	if err := b.UnmarshalJSON(payload); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}

	requireObjects(t, b, list)
	for _, id := range objectIDs(t, old) {
		if b.Fetch(*id) != nil {
			t.Fatalf("Fetch finds the old object %v", id)
		}
	}

	// A list that does not decode leaves the contents of the last good one.
	const duplicate = `[{"Type":"string8","Object":"x"},{"Type":"string8","Object":"x"}]`
	if err := b.UnmarshalJSON([]byte(duplicate)); !errors.Is(err, ErrDuplicateObject) {
		t.Fatalf("want ErrDuplicateObject, got %v", err)
	}
	requireObjects(t, b, list)
}

// TestBundleUnmarshalJSONRacesNothing decodes into a Bundle while other goroutines
// append to it and list it. go test -race reports a decode that touches the Bundle
// without its lock.
func TestBundleUnmarshalJSONRacesNothing(t *testing.T) {
	const rounds = 32
	const payload = `[{"Type":"string8","Object":"json a"},{"Type":"string8","Object":"json b"}]`

	b := NewBundle()

	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		for range rounds {
			if err := b.UnmarshalJSON([]byte(payload)); err != nil {
				t.Error(err)
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := range rounds {
			if err := b.Append(NewString8(fmt.Sprint("append ", i))); err != nil {
				t.Error(err)
			}
		}
	}()
	go func() {
		defer wg.Done()
		for range rounds {
			_ = b.Objects()
		}
	}()
	wg.Wait()
}
