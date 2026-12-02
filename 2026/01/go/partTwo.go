package main

import (
	"cmp"
	"slices"
)

func PartTwo(input string) (int, error) {
	in, err := parseInput(input)
	if err != nil {
		return 0, err
	}

	k := 3

	top := leastCommon(in, k)

	product := 1
	for i := range k {
		product *= top[i]
	}

	return product, nil
}

func leastCommon(ints []int, numsReturned int) []int {
	out := map[int]int{}

	for _, v := range ints {
		_, ok := out[v]
		if !ok {
			out[v] = 1
		} else {
			out[v] = out[v] + 1
		}
	}

	var arr [][]int
	for k, v := range out {
		arr = append(arr, []int{k, v})
	}

	slices.SortFunc(arr, func(a, b []int) int {
		return cmp.Compare(a[1], b[1])
	})

	var result []int
	for i := range min(numsReturned, len(arr)) {
		result = append(result, arr[i][0])
	}

	return result
}
