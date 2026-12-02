# advent-of-code-2026
having a go at Go

## Layout

```
main.go            runner: go run . <day>
dayNN/dayNN.go     Part1 and Part2 for that day
dayNN/dayNN_test.go  the puzzle's example as a test
dayNN/puzzle.md    puzzle text (not committed)
inputs/dayNN.txt   your puzzle input (not committed)
internal/input/    helpers for reading input
```

## Run

```
go run . 1          # solve day 1 with inputs/day01.txt
go test ./...       # check every day against its example
```

## Adding a day

1. Copy `day01/` to `dayNN/` and rename the package and files.
2. Save your input as `inputs/dayNN.txt`.
3. Add the day to the `days` map in `main.go`.
