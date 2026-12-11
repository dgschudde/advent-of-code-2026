package main

import (
	"advent-of-code-2026/common"
	"fmt"
)

type frequencyOrder int

const (
	mostCommon frequencyOrder = iota
	leastCommon
)

func main() {
	var input = common.ReadInput("./input/input.txt")

	result := partOne(*input)
	fmt.Printf("Part One Result: %d\r\n", result)

	result = PartTwo(*input)
	fmt.Printf("Part Two Result: %d\r\n", result)

}

func partOne(input []string) int {
	intInput := common.ConvertToIntArray(input)
	topThree := selectCommonNumbers(intInput, mostCommon)

	result := 1
	for _, v := range topThree {
		result *= v
	}

	return result
}

func PartTwo(input []string) int {
	intInput := common.ConvertToIntArray(input)
	bottomThree := selectCommonNumbers(intInput, leastCommon)

	result := 1
	for _, v := range bottomThree {
		result *= v
	}

	return result
}

func selectCommonNumbers(input []int, order frequencyOrder) []int {
	if order != mostCommon && order != leastCommon {
		panic(fmt.Sprintf("invalid frequency order: %d", order))
	}

	counts := make(map[int]int)
	for _, v := range input {
		counts[v]++
	}

	type kv struct {
		Key   int
		Value int
	}

	var selected [3]kv
	size := 0
	for number, count := range counts {
		pos := 0
		for pos < size {
			if (order == mostCommon && count > selected[pos].Value) ||
				(order == leastCommon && count < selected[pos].Value) {
				break
			}
			pos++
		}
		if pos == len(selected) {
			continue
		}
		if size < len(selected) {
			size++
		}
		for i := size - 1; i > pos; i-- {
			selected[i] = selected[i-1]
		}
		selected[pos] = kv{number, count}
	}

	topThree := []int{}
	for i := 0; i < size; i++ {
		topThree = append(topThree, selected[i].Key)
	}

	return topThree
}
