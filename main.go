package main

import (
	year2024 "aoc/2024"
	year2025 "aoc/2025"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"time"
)

type Solver interface {
	Solve([]string) string
}

type Date struct {
	year int
	day  int
	part int
}

func (dateLeft Date) compareDates(dateRight Date, desc bool) int {
	sortSign := 1
	if desc == true {
		sortSign = -1
	}
	if compareResult := cmp.Compare(dateLeft.year, dateRight.year); compareResult != 0 {
		return compareResult * sortSign
	}
	if compareResult := cmp.Compare(dateLeft.day, dateRight.day); compareResult != 0 {
		return compareResult * sortSign
	}
	return cmp.Compare(dateLeft.part, dateRight.part) * sortSign
}

func getDate(args []string) (Date, error) {
	if len(args) == 0 {
		return Date{}, nil
	}
	argYear, err := strconv.Atoi(args[0])
	if err != nil {
		return Date{}, fmt.Errorf("invalid year %q: %w\n", args[0], err)
	}
	if len(args) > 1 {
		argDay, err := strconv.Atoi(args[1])
		if err != nil {
			return Date{}, fmt.Errorf("invalid day %q: %w\n", args[1], err)
		}
		if len(args) > 2 {
			argPart, err := strconv.Atoi(args[2])
			if err != nil {
				return Date{}, fmt.Errorf("invalid part %q: %w\n", args[1], err)
			}
			return Date{year: argYear, day: argDay, part: argPart}, nil
		}
		return Date{year: argYear, day: argDay}, nil
	}
	return Date{year: argYear}, nil
}

func getCurrentTasks(tasks map[Date]Solver, args []string) (map[Date]Solver, error) {
	date, err := getDate(args)
	if err != nil {
		return map[Date]Solver{}, fmt.Errorf("%s", err.Error())
	}
	if date.part != 0 {
		if tasks[date] == nil {
			return map[Date]Solver{}, fmt.Errorf("Solution for {Year: %d, Day: %d, Part %d} does not exist\n", date.year, date.day, date.part)
		}
		return map[Date]Solver{
			date: tasks[date],
		}, nil
	}
	if date.day != 0 {
		dayTasks := make(map[Date]Solver)
		for dateTask, solverTask := range tasks {
			if date.year == dateTask.year && date.day == dateTask.day {
				dayTasks[dateTask] = solverTask
			}
		}
		return dayTasks, nil
	}
	if date.year != 0 {
		yearTasks := make(map[Date]Solver)
		for yearTask, solverTask := range tasks {
			if date.year == yearTask.year {
				yearTasks[yearTask] = solverTask
			}
		}
		return yearTasks, nil
	}
	return tasks, nil

}

func main() {

	var tasks = map[Date]Solver{
		{year: 2024, day: 1, part: 1}: year2024.Day1Part1{},
		{year: 2024, day: 1, part: 2}: year2024.Day1Part2{},
		{year: 2024, day: 2, part: 1}: year2024.Day2Part1{},
		{year: 2024, day: 2, part: 2}: year2024.Day2Part2{},
		{year: 2025, day: 1, part: 1}: year2025.Day1Part1{},
		{year: 2025, day: 1, part: 2}: year2025.Day1Part2{},
		{year: 2025, day: 2, part: 1}: year2025.Day2Part1{},
		{year: 2025, day: 2, part: 2}: year2025.Day2Part2{},
		{year: 2025, day: 3, part: 1}: year2025.Day3Part1{},
		{year: 2025, day: 3, part: 2}: year2025.Day3Part2{},
	}

	var result string

	args := os.Args[1:] // expects args in format "2026 12 2"

	currTasks, err := getCurrentTasks(tasks, args)
	if err != nil {
		panic(err)
	}

	inputsFolderPath, err := getInputsFolderPath()
	if err != nil {
		panic(err)
	}

	currTasksDates := slices.Collect(maps.Keys(currTasks))
	slices.SortFunc(currTasksDates, func(a, b Date) int { return a.compareDates(b, true) })

	for _, date := range currTasksDates {
		filePaths := getInputFilePaths(date, inputsFolderPath)

		for _, filepath := range filePaths {
			input := getDataFromFile(filepath)
			start := time.Now()
			result = currTasks[date].Solve(input)
			end := time.Now()
			fmt.Printf("Year %v Day %v Part %v\n", date.year, date.day, date.part)
			fmt.Printf("\tFile: %v\n", filepath)
			fmt.Printf("\tResult: %s\n", result)
			fmt.Printf("\tTook: %v\n", end.Sub(start))
		}
	}
}
