package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseNums(tokens []string) []int {
	if len(tokens) == 0 {
		return []int{}
	}
	n, _ := strconv.Atoi(tokens[0])
	return append([]int{n}, parseNums(tokens[1:])...)
}

func counts(x int, nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	if nums[0] == x {
		return 1 + counts(x, nums[1:])
	}
	return counts(x, nums[1:])
}

func exist(x int, nums []int) bool {
	if len(nums) == 0 {
		return false
	}
	if nums[0] == x {
		return true
	}
	return exist(x, nums[1:])
}

func repetidosRec(nums []int, todos []int, acc []int) []int {
	if len(nums) == 0 {
		return acc
	}
	if counts(nums[0], todos) > 1 && !exist(nums[0], acc) {
		return repetidosRec(nums[1:], todos, append(acc, nums[0]))
	}
	return repetidosRec(nums[1:], todos, acc)
}

func format(nums []int) string {
	if len(nums) == 0 {
		return ""
	}
	if len(nums) == 1 {
		return strconv.Itoa(nums[0])
	}
	return strconv.Itoa(nums[0]) + " " + format(nums[1:])
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	nums := parseNums(strings.Fields(scanner.Text()))
	fmt.Println(format(repetidosRec(nums, nums, []int{})))
}
