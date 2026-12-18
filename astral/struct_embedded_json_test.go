package astral

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// EmbeddedCodec has its own JSON codec, which encoding/json would promote to the struct that embeds it.
type EmbeddedCodec struct{ N Uint8 }

func (e EmbeddedCodec) MarshalJSON() ([]byte, error) { return []byte(`"codec"`), nil }
func (e *EmbeddedCodec) UnmarshalJSON([]byte) error  { return nil }

type embeddingExported struct {
	EmbeddedBaseExported
	Extra Uint8
}

type EmbeddedBaseExported struct {
	Nonce Uint64
	Name  String8
}

type embeddingCodec struct {
	EmbeddedCodec
	Extra Uint8
}

type embeddingClash struct {
	EmbeddedBaseExported
	Nonce Uint64
}

// An embedded struct is written beside its outer struct's fields, as encoding/json writes it, and read back from there.
func TestStructJSONFlattensEmbeddedStructs(t *testing.T) {
	src := embeddingExported{EmbeddedBaseExported{Nonce: 5, Name: "n"}, 7}

	b, err := Objectify(&src).MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}

	std, err := json.Marshal(&src)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonSame(t, b, std) || strings.Contains(string(b), "EmbeddedBaseExported") {
		t.Errorf("got %s; encoding/json writes %s", b, std)
	}

	var dst embeddingExported
	if err := Objectify(&dst).UnmarshalJSON(b); err != nil {
		t.Fatalf("unmarshal %s: %v", b, err)
	}
	if dst != src {
		t.Errorf("got %+v; want %+v", dst, src)
	}
}

func TestStructJSONReadsEmbeddedFieldsCaseInsensitivelyAndRefusesExcess(t *testing.T) {
	var dst embeddingExported
	if err := Objectify(&dst).UnmarshalJSON([]byte(`{"NONCE":3,"name":"x","Extra":1}`)); err != nil {
		t.Fatal(err)
	}
	if dst.Nonce != 3 || dst.Name != "x" || dst.Extra != 1 {
		t.Errorf("got %+v", dst)
	}

	if err := Objectify(&dst).UnmarshalJSON([]byte(`{"Nonce":3,"Bogus":1}`)); err == nil {
		t.Error("excess field accepted")
	}
}

// An embedded type with a JSON codec of its own stays a named field.
func TestStructJSONKeepsEmbeddedCodecNamed(t *testing.T) {
	src := embeddingCodec{Extra: 1}

	b, err := Objectify(&src).MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"EmbeddedCodec":"codec","Extra":1}`; string(b) != want {
		t.Errorf("got %s; want %s", b, want)
	}
}

func TestStructJSONRefusesAFieldWrittenTwice(t *testing.T) {
	if _, err := Objectify(&embeddingClash{}).MarshalJSON(); err == nil {
		t.Error("an embedded field and an own field of one name marshaled")
	}
}

// Flattening is JSON only: the binary form writes the embedded struct in place, as before.
func TestStructBinaryWritesEmbeddedStructsInPlace(t *testing.T) {
	src := embeddingExported{EmbeddedBaseExported{Nonce: 5, Name: "n"}, 7}

	var got bytes.Buffer
	if _, err := Objectify(&src).WriteTo(&got); err != nil {
		t.Fatal(err)
	}

	var want bytes.Buffer
	for _, o := range []Object{&src.Nonce, &src.Name, &src.Extra} {
		if _, err := o.WriteTo(&want); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Errorf("got %x; want %x", got.Bytes(), want.Bytes())
	}

	var dst embeddingExported
	if _, err := Objectify(&dst).ReadFrom(&got); err != nil || dst != src {
		t.Errorf("got %+v, %v; want %+v", dst, err, src)
	}
}

func jsonSame(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y map[string]any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatalf("%s: %v", b, err)
	}
	if len(x) != len(y) {
		return false
	}
	for k, v := range x {
		if y[k] != v {
			return false
		}
	}
	return true
}
