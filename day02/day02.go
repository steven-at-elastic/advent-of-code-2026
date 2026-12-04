package day02

import (
	"fmt"
	"strings"
)

const waypoints = "roygbv"

func Part1(lines []string) (int, error) {
	route := strings.TrimSpace(strings.Join(lines, ""))

	cur, distance := 0, 0
	for i, char := range route {
		target := strings.IndexRune(waypoints, char)
		if target < 0 {
			return 0, fmt.Errorf("char %d: unknown waypoint %q", i+1, char)
		}
		step := (target - cur + len(waypoints)) % len(waypoints)
		if step == 0 {
			step = len(waypoints)
		}
		distance += step
		cur = target
	}
	return distance, nil
}

func Part2(lines []string) (int, error) {
	route := strings.TrimSpace(strings.Join(lines, ""))
	n := len(waypoints)

	var left [len(waypoints)]int
	for i, char := range route {
		idx := strings.IndexRune(waypoints, char)
		if idx < 0 {
			return 0, fmt.Errorf("char %d: unknown waypoint %q", i+1, char)
		}
		left[idx]++
	}

	cur, distance := 0, 0
	for range route {
		for step := n; step > 0; step-- {
			target := (cur + step) % n
			if left[target] > 0 {
				left[target]--
				distance += step
				cur = target
				break
			}
		}
	}
	return distance, nil
}
