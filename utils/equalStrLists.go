package utils

import "testing"

// EqualStrsSlices verify equality of two string slices
func EqualStrsSlices(t *testing.T, strs1, strs2 []string) {
	if len(strs1) != len(strs2) {
		t.Error("File length does not match")
	}
	for i := range strs1 {
		if strs1[i] != strs2[i] {
			t.Errorf("Line %v doesn't match %v %v", i, strs1[i], strs2[i])
		}
	}
}
