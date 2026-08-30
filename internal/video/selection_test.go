package video

import (
	"reflect"
	"testing"
)

func TestParseSelection(t *testing.T) {
	tests := map[string][]int{
		"all":     {0, 1, 2, 3, 4},
		"":        {0, 1, 2, 3, 4},
		"1,3,5":   {0, 2, 4},
		"2-4":     {1, 2, 3},
		"1,2-4,4": {0, 1, 2, 3},
	}
	for input, expected := range tests {
		if actual, err := ParseSelection(input, 5); err != nil || !reflect.DeepEqual(actual, expected) {
			t.Errorf("ParseSelection(%q) = %v, %v; want %v", input, actual, err, expected)
		}
	}
	for _, input := range []string{"0", "6", "4-2", "1,,2", "abc"} {
		if _, err := ParseSelection(input, 5); err == nil {
			t.Errorf("ParseSelection(%q) unexpectedly succeeded", input)
		}
	}
}
