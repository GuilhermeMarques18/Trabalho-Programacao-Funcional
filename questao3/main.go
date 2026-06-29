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

func oddNumbers(nums []int, todos []int, acc []int) []int {
	if len(nums) == 0 {
		return acc
	}
	if nums[0]%2 != 0 && counts(nums[0], todos) >= 2 && !exist(nums[0], acc) {
		return oddNumbers(nums[1:], todos, append(acc, nums[0]))
	}
	return oddNumbers(nums[1:], todos, acc)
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
	fmt.Println(format(oddNumbers(nums, nums, []int{})))
}
