package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const INPUT_FILE = "input.txt"
const TEST_INPUT = `L68
L30
R48
L5
R60
L55
L1
L99
R14
L82`

func solve(input string) int {
	curVal := 50
	input = strings.ReplaceAll(input, "L", "-")
	input = strings.ReplaceAll(input, "R", "")

	sumOfZeroes := 0

	fmt.Println("Starting with value", curVal)
	for _, line := range strings.Split(input, "\n") {
		iVal, err := strconv.Atoi(line)
		if err != nil {
			panic("WE FUCKING ERRORED HERE! EVERYONE PANICS!")
		}

		if iVal > 100 || iVal < 100 {
			iVal = iVal - (int(iVal/100) * 100)
		}

		curVal += iVal
		if curVal > 99 {
			curVal = curVal - 100
		}
		if curVal < 0 {
			curVal = 100 + curVal
		}
		if curVal == 0 {
			sumOfZeroes += 1
		}
	}
	return sumOfZeroes
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func solvePt2(input string) int {
	curVal := 50
	input = strings.ReplaceAll(input, "L", "-")
	input = strings.ReplaceAll(input, "R", "")

	sumOfZeroes := 0

	fmt.Println("Starting with value", curVal)
	for _, line := range strings.Split(input, "\n") {
		iVal, err := strconv.Atoi(line)
		startedZero := false
		if curVal == 0 {
			startedZero = true
		}
		if err != nil {
			panic("WE FUCKING ERRORED HERE! EVERYONE PANICS!")
		}
		if absInt(iVal) > 100 {
			timesOver := absInt(int(iVal / 100))
			sumOfZeroes += timesOver
			iVal = iVal - (int(iVal/100) * 100)
		}
		curVal += iVal
		if curVal > 99 {
			sumOfZeroes += 1
			curVal = curVal - 100
		} else if curVal < 0 {
			if !startedZero {
				sumOfZeroes += 1
			}
			curVal = 100 + curVal
		} else if curVal == 0 {
			sumOfZeroes += 1
		}
	}
	return sumOfZeroes
}

func main() {
	test_answer := solve(TEST_INPUT)
	test_answer2 := solvePt2(TEST_INPUT)
	fmt.Printf("Test answer: %d\n", test_answer)
	fmt.Printf("Test answer part 2: %d\n", test_answer2)
	full_input, err := os.ReadFile(INPUT_FILE)
	if err != nil {
		panic("NOBODY PANIC! EVERYTHING IS FINE!")
	}
	full_input_str := string(full_input)
	answer := solve(full_input_str)
	answerPt2 := solvePt2(full_input_str)
	fmt.Printf("Answer: %d\n", answer)
	fmt.Printf("Answer pt2: %d\n", answerPt2)
}
