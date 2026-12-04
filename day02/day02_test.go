package day02

import "testing"

func TestPart1(t *testing.T) {
	cases := map[string]int{
		"obbvb":  16,
		"roygbv": 11,
		"vbgyor": 30,
		"vvvvvv": 35,
	}
	for route, want := range cases {
		got, err := Part1([]string{route})
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: got %d, want %d", route, got, want)
		}
	}
}

func TestPart2(t *testing.T) {
	cases := map[string]int{
		"rybryb":             32,
		"vrvbvg":             33,
		"groovyyoyo":         55,
		"roygbvroygbvroygbv": 103,
	}
	for route, want := range cases {
		got, err := Part2([]string{route})
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: got %d, want %d", route, got, want)
		}
	}
}
