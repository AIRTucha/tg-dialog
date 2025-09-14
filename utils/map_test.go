package utils

import (
	"testing"
)

func TestMapKeysStrings(t *testing.T) {
	testMap := map[string]int32{"a": 1, "b": 2, "c": 3}

	keys := Keys(testMap)

	if len(keys) != 3 {
		t.Errorf("Incorrect keys %v", keys)
	}
}
