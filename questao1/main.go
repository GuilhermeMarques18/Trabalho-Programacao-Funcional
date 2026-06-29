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

func somaParesRec(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	if nums[0]%2 == 0 {
		return nums[0] + somaParesRec(nums[1:])
	}
	return somaParesRec(nums[1:])
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	fmt.Println(somaParesRec(parseNums(strings.Fields(scanner.Text()))))
}
