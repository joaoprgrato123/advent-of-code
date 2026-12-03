package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	nums, err := readInts("day1.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println(day1(nums))
}

// read file with the values
func readInts(path string) ([]int, error) {
	// read the file into bytes
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// converts the bytes to strings and parses the values
	fields := strings.Fields(string(data))
	// create a slice of ints with the size of the values in the file
	nums := make([]int, 0, len(fields))
	// for each field, convert it to a number and add it to the number slice
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q: %w", f, err)
		}
		nums = append(nums, n)
	}
	return nums, nil
}

func day1(unsortedList []int) (result int) {

	// create a key pair slice and count how many times each value appears
	counts := make(map[int]int)
	for _, n := range unsortedList {
		counts[n]++
	}

	// get the keys from counts slice ( it's not possible to sort a map)
	keys := slices.Collect(maps.Keys(counts))

	// compare logic -> check the counts b > a (descending order)
	// if c is positive then then b is higher, if c is negative then a is higher, if is 0 then the counts are the same then compare the key itself which is higher
	slices.SortFunc(keys, func(a, b int) int {
		if c := cmp.Compare(counts[b], counts[a]); c != 0 {
			return c
		}
		return cmp.Compare(b, a)
	})

	// get only the top 3 highest counts if exists
	top := keys[:min(3, len(keys))]

	// multiply the values
	result = 1
	for _, v := range top {
		result = result * v
	}
	return
}
