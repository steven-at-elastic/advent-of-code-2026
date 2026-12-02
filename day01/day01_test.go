package day01

import (
	"strings"
	"testing"
)

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPart1(t *testing.T) {
	got, err := Part1(strings.Split(example, "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if want := 186276; got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
