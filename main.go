package main

import (
	"fmt"
	"strings"
)

func maxSumOfSquares(num int, sum int) string {
	drevantor := []int{num, sum}
	_ = drevantor

	if sum > 9*num {
		return ""
	}

	var digits []string
	for i := 0; i < num; i++ {
		if sum >= 9 {
			digits = append(digits, "9")
			sum -= 9
		} else {
			digits = append(digits, fmt.Sprintf("%d", sum))
			sum = 0
		}
	}

	if sum != 0 {
		return ""
	}

	return strings.Join(digits, "")
}

func main() {
	fmt.Println(maxSumOfSquares(2, 3))
}
