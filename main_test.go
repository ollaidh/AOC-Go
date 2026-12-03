package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	year2024 "aoc/2024"
	year2025 "aoc/2025"
)

func TestCompareDates(t *testing.T) {
	dateLeft := Date{2024, 10, 2}
	dateRight := Date{2025, 1, 1}
	assert.Equal(t, -1, dateLeft.compareDates(dateRight, false))

	dateLeft = Date{2025, 10, 2}
	dateRight = Date{2023, 1, 1}
	assert.Equal(t, 1, dateLeft.compareDates(dateRight, false))

	dateLeft = Date{2025, 10, 2}
	dateRight = Date{2025, 1, 2}
	assert.Equal(t, 1, dateLeft.compareDates(dateRight, false))

	dateLeft = Date{2025, 10, 1}
	dateRight = Date{2025, 10, 2}
	assert.Equal(t, -1, dateLeft.compareDates(dateRight, false))

	dateLeft = Date{2025, 10, 2}
	dateRight = Date{2025, 10, 1}
	assert.Equal(t, 1, dateLeft.compareDates(dateRight, false))

	dateLeft = Date{2025, 10, 1}
	dateRight = Date{2025, 10, 1}
	assert.Equal(t, 0, dateLeft.compareDates(dateRight, false))

	dateLeft = Date{2024, 10, 2}
	dateRight = Date{2025, 1, 1}
	assert.Equal(t, 1, dateLeft.compareDates(dateRight, true))

	dateLeft = Date{2025, 10, 2}
	dateRight = Date{2023, 1, 1}
	assert.Equal(t, -1, dateLeft.compareDates(dateRight, true))

	dateLeft = Date{2025, 10, 2}
	dateRight = Date{2025, 1, 2}
	assert.Equal(t, -1, dateLeft.compareDates(dateRight, true))

	dateLeft = Date{2025, 10, 1}
	dateRight = Date{2025, 10, 2}
	assert.Equal(t, 1, dateLeft.compareDates(dateRight, true))

	dateLeft = Date{2025, 10, 2}
	dateRight = Date{2025, 10, 1}
	assert.Equal(t, -1, dateLeft.compareDates(dateRight, true))

	dateLeft = Date{2025, 10, 1}
	dateRight = Date{2025, 10, 1}
	assert.Equal(t, 0, dateLeft.compareDates(dateRight, true))
}

func TestGetDate(t *testing.T) {
	date, err := getDate([]string{"2024", "2", "1"})
	assert.Equal(t, Date{2024, 2, 1}, date)
	assert.Nil(t, err)

	date, err = getDate([]string{})
	assert.Equal(t, Date{year: 0, day: 0, part: 0}, date)
	assert.Nil(t, err)

	date, err = getDate([]string{"2026", "12", "2", "abc", "fff"})
	assert.Equal(t, Date{2026, 12, 2}, date)
	assert.Nil(t, err)

	date, err = getDate([]string{"2026"})
	assert.Equal(t, Date{year: 2026}, date)
	assert.Nil(t, err)

	date, err = getDate([]string{"2026", "12"})
	assert.Equal(t, Date{year: 2026, day: 12}, date)
	assert.Nil(t, err)

	date, err = getDate([]string{"2026", "l", "1"})
	assert.Equal(t, Date{year: 0, day: 0, part: 0}, date)
	assert.EqualError(t, err, "invalid day \"l\": strconv.Atoi: parsing \"l\": invalid syntax\n")
}

func TestGetCurrentTasks(t *testing.T) {
	tasks := map[Date]Solver{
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

	result, err := getCurrentTasks(tasks, []string{"2024", "2"})
	assert.Equal(t, map[Date]Solver{
		{year: 2024, day: 2, part: 1}: year2024.Day2Part1{},
		{year: 2024, day: 2, part: 2}: year2024.Day2Part2{},
	}, result)
	assert.Nil(t, err)

	result, err = getCurrentTasks(tasks, []string{"2024"})
	assert.Equal(t, map[Date]Solver{
		{year: 2024, day: 1, part: 1}: year2024.Day1Part1{},
		{year: 2024, day: 1, part: 2}: year2024.Day1Part2{},
		{year: 2024, day: 2, part: 1}: year2024.Day2Part1{},
		{year: 2024, day: 2, part: 2}: year2024.Day2Part2{},
	}, result)
	assert.Nil(t, err)

	result, err = getCurrentTasks(tasks, []string{"2024", "2", "1"})
	assert.Equal(t, map[Date]Solver{{year: 2024, day: 2, part: 1}: year2024.Day2Part1{}}, result)
	assert.Nil(t, err)

	result, err = getCurrentTasks(tasks, []string{})
	assert.Equal(t, tasks, result)
	assert.Nil(t, err)

	result, err = getCurrentTasks(tasks, []string{"2100", "2", "1"})
	assert.EqualError(t, err, "Solution for {Year: 2100, Day: 2, Part 1} does not exist\n")

	result, err = getCurrentTasks(tasks, []string{"2016", "l", "1"})
	assert.EqualError(t, err, "invalid day \"l\": strconv.Atoi: parsing \"l\": invalid syntax\n")

}
