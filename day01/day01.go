package day01

import (
	"math"

	"aoc/internal/input"
)

func Part1(lines []string) (int, error) {
	ids, err := input.Ints(lines)
	if err != nil {
		return 0, err
	}

	counts := make(map[int]int)
	for _, id := range ids {
		counts[id]++
	}

	ans := 1
	for i := 0; i < 3; i++ {
		ans *= popMostCommon(counts)
	}
	return ans, nil
}

func Part2(lines []string) (int, error) {

	ids, err := input.Ints(lines)
	if err != nil {
		return 0, err
	}

	counts := make(map[int]int)
	for _, id := range ids {
		counts[id]++
	}

	ans := 1
	for i := 0; i < 3; i++ {
		ans *= popLeastCommont(counts)
	}
	return ans, nil
}

// ties go to the smallest id
func popMostCommon(counts map[int]int) int {
	maxKey, maxVal := 0, 0
	for key, val := range counts {
		if val > maxVal || (val == maxVal && key < maxKey) {
			maxKey, maxVal = key, val
		}
	}
	delete(counts, maxKey)
	return maxKey
}


func popLeastCommont(counts map[int]int) int {
	minKey, minVal := 0, math.MaxInt
	for key, val := range counts {
		if val < minVal || (val == minVal && key > minKey) {
			minKey, minVal = key, val
		}
	}
	delete(counts, minKey)
	return minKey
}

