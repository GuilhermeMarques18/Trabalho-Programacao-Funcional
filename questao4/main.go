package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseFloats(tokens []string) []float64 {
	if len(tokens) == 0 {
		return []float64{}
	}
	n, _ := strconv.ParseFloat(tokens[0], 64)
	return append([]float64{n}, parseFloats(tokens[1:])...)
}

func sumRec(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	return nums[0] + sumRec(nums[1:])
}

func sumInverse(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	return (1.0 / nums[0]) + sumInverse(nums[1:])
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	nums := parseFloats(strings.Fields(scanner.Text()))
	n := float64(len(nums))
	arithmetic := sumRec(nums) / n
	harmonic := n / sumInverse(nums)
	fmt.Printf("(%.2f, %.2f)\n", arithmetic, harmonic)
}
