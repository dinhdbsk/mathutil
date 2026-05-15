package mathutil

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Error("Expected 5, got ", Add(2, 3))
	}
}
