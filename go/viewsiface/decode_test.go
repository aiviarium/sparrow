package viewsiface

import "testing"

// A view asset is exactly one View (sparrow.views.serving.view_assets.not_a_view).
func TestDecodeRejectsTrailingBytes(t *testing.T) {
	b, err := Encode(&View{Title: "t"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(b); err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(append(append([]byte{}, b...), 0)); err == nil {
		t.Fatal("trailing bytes accepted")
	}
}
