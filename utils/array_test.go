package utils

import (
	"testing"
)

func TestFilterStrings(t *testing.T) {
	strs := []string{"a", "b", "c"}
	EqualStrsSlices(t, Filter(strs, func(str string) bool { return str != "b" }), []string{"a", "c"})
}

func TestIndexOfStrings(t *testing.T) {

	t.Run("Found", func(t *testing.T) {
		strs := []string{"a", "b", "c"}
		index := IndexOf(strs, func(str string) bool { return str == "b" })

		if index == nil {
			t.Errorf("Index is not found")
			return
		}

		if *index != 1 {
			t.Errorf("Index is incorrect %v", *index)
		}
	})

	t.Run("Not found", func(t *testing.T) {
		strs := []string{"a", "b", "c"}
		index := IndexOf(strs, func(str string) bool { return str == "d" })

		if index != nil {
			t.Errorf("Found incorrect index %v", *index)
			return
		}
	})

}
