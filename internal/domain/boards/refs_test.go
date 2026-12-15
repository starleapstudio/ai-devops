package boards

import (
	"reflect"
	"testing"
)

func TestParseHashIDs(t *testing.T) {
	got := ParseHashIDs("fix #1 and #2, also (#3). Skip #0 and x#5. Dup #1")
	want := []int64{1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
	if ParseHashIDs("") != nil && len(ParseHashIDs("")) != 0 {
		t.Fatal("empty")
	}
}
