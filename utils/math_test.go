package utils

import "testing"

func TestMin(t *testing.T) {
	if Min(1, 2) != 1 {
		t.Errorf("The first arg is smaller")
	}
	if Min(2, 1) != 1 {
		t.Errorf("The second arg is smaller")
	}
}
