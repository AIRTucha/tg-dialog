package utils

import (
	"testing"
)

func TestPick(t *testing.T) {
	t.Run("Fallback is called for empty variants", func(t *testing.T) {
		isCalled := false

		testString := "test string"
		pick := NewPick(func(s string) {
			isCalled = true

			if s != testString {
				t.Fatalf("Incorrect argument %s %s", s, testString)
			}
		})

		pick.Evaluate(testString)

		if !isCalled {
			t.Fatalf("Fallback is not called")
		}
	})

	t.Run(
		"Fallback is called if all variants are not correct",
		func(t *testing.T) {
			isFallbackCalled := false

			testString := "test string"
			pick := NewPick(func(s string) {
				isFallbackCalled = true
			})

			pick.AddVariant(
				func(s string) bool {
					return false
				},
				func(s string) {
				},
			)

			pick.Evaluate(testString)

			if !isFallbackCalled {
				t.Fatalf("Fallback is not called")
			}
		},
	)

	t.Run("Select right option only", func(t *testing.T) {
		isCorrectCalled := false
		isOtherOptionCalled := false
		isFallbackCalled := false

		testString := "test string"
		pick := NewPick(func(s string) {
			isFallbackCalled = true
		})

		pick.AddVariant(
			func(s string) bool {
				if s != testString {
					t.Fatalf("Incorrect argument %s %s", s, testString)
				}
				return false
			},
			func(s string) {
				if s != testString {
					t.Fatalf("Incorrect argument %s %s", s, testString)
				}
				isOtherOptionCalled = true
			},
		)

		pick.AddVariant(
			func(s string) bool {
				if s != testString {
					t.Fatalf("Incorrect argument %s %s", s, testString)
				}
				return true
			},
			func(s string) {
				if s != testString {
					t.Fatalf("Incorrect argument %s %s", s, testString)
				}
				isCorrectCalled = true
			},
		)

		pick.Evaluate(testString)

		if !isCorrectCalled {
			t.Fatalf("Correct variant is not called")
		}

		if isOtherOptionCalled {
			t.Fatalf("Unexpected variant is called")
		}
		if isFallbackCalled {
			t.Fatalf("Fallback is called")
		}
	})

	t.Run("Select first right option only", func(t *testing.T) {
		isFirstCorrectCalled := false
		isSecondCorrectCalled := false
		isFallbackCalled := false

		testString := "test string"
		pick := NewPick(func(s string) {
			isFallbackCalled = true
		})

		pick.AddVariant(
			func(s string) bool {
				if s != testString {
					t.Fatalf("Incorrect argument %s %s", s, testString)
				}
				return true
			},
			func(s string) {
				if s != testString {
					t.Fatalf("Incorrect argument %s %s", s, testString)
				}
				isFirstCorrectCalled = true
			},
		)

		pick.AddVariant(
			func(s string) bool {
				if s != testString {
					t.Fatalf("Incorrect argument %s %s", s, testString)
				}
				return true
			},
			func(s string) {
				if s != testString {
					t.Fatalf("Incorrect argument %s %s", s, testString)
				}
				isSecondCorrectCalled = true
			},
		)

		pick.Evaluate(testString)

		if !isFirstCorrectCalled {
			t.Fatalf("First correct variant is not called")
		}

		if isSecondCorrectCalled {
			t.Fatalf("Second right variant is called")
		}
		if isFallbackCalled {
			t.Fatalf("Fallback is called")
		}
	})
}
