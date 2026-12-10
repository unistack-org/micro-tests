package codec

import (
	"bytes"
	"testing"

	jsoncodec "go.unistack.org/micro-codec-json/v5"
	codecpb "go.unistack.org/micro-proto/v5/codec"
)

// TestFrame checks that the json codec round-trips a raw Frame: the codec
// special-cases *codecpb.Frame so its Data is written/read as raw bytes
// instead of being JSON-encoded.
func TestFrame(t *testing.T) {
	c := jsoncodec.NewCodec()
	data := []byte(`{"first":"second"}`)

	f := &codecpb.Frame{Data: data}
	out, err := c.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, data) {
		t.Fatalf("marshaled = %s, want %s", out, data)
	}

	got := &codecpb.Frame{}
	if err := c.Unmarshal(out, got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.GetData(), data) {
		t.Fatalf("unmarshaled = %s, want %s", got.GetData(), data)
	}
}
