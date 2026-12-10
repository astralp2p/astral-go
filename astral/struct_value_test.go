package astral

import (
	"bytes"
	"io"
	"slices"
	"testing"
)

type testStruct struct {
	SomeNumber int64
	SomeList   []string
}

func TestStruct(t *testing.T) {
	var err error
	var src, dst testStruct

	src.SomeNumber = 123
	src.SomeList = []string{"hello", "world"}

	srcObject := Objectify(&src)

	var buf = &bytes.Buffer{}
	_, err = srcObject.WriteTo(buf)
	if err != nil {
		t.Fatal(err)
	}

	dstObject := Objectify(&dst)
	_, err = dstObject.ReadFrom(buf)
	if err != nil {
		t.Fatal(err)
	}

	switch {
	case src.SomeNumber != dst.SomeNumber:
		t.Fatal("numbers not equal")
	case slices.Compare(src.SomeList, dst.SomeList) != 0:
		t.Fatal("lists not equal")
	}

	dst = testStruct{}
	jdata, err := srcObject.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}

	dstObject = Objectify(&dst)
	err = dstObject.UnmarshalJSON(jdata)
	if err != nil {
		t.Fatal(err)
	}

	switch {
	case src.SomeNumber != dst.SomeNumber:
		t.Fatal("numbers not equal")
	case slices.Compare(src.SomeList, dst.SomeList) != 0:
		t.Fatal("lists not equal")
	}
}

// The zero structValue holds no struct. It writes and reads nothing instead of
// panicking on its invalid reflect.Value.
func TestStructValueZeroWritesAndReadsNothing(t *testing.T) {
	var zero structValue

	if n, err := zero.WriteTo(io.Discard); n != 0 || err != nil {
		t.Fatalf("WriteTo = %v, %v; want 0, nil", n, err)
	}
	if n, err := zero.ReadFrom(bytes.NewReader([]byte{1})); n != 0 || err != nil {
		t.Fatalf("ReadFrom = %v, %v; want 0, nil", n, err)
	}
}
