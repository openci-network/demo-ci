package x

import "testing"

func TestA(t *testing.T) {
	if A() != 3 {
		t.Fatal("A is not 3")
	}
}
