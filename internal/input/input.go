package input

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Path(day int) string {
	return fmt.Sprintf("inputs/day%02d.txt", day)
}

func Lines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimRight(string(data), "\n"), "\n"), nil
}

func Ints(lines []string) ([]int, error) {
	nums := make([]int, 0, len(lines))
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		nums = append(nums, n)
	}
	return nums, nil
}

// single string from input file
func String(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}


