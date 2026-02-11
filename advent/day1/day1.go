package main

import (
	"advent/generic"
	"fmt"
	"log"
	"strconv"
)

func main() {
	input, err := generic.ReadFile("day1input")
	if err != nil {
		log.Fatal(err)
	}
	solution, err2 := solve1(input)
	if err2 != nil {
		log.Fatal(err2)
	}
	fmt.Println("First solution")
	fmt.Println(solution)
	solution2, err3 := solve2(input)
	if err3 != nil {
		log.Fatal(err3)
	}
	fmt.Println("Second solution")
	fmt.Println(solution2)
}

func solve2(input []string) (int, error) {
	dial := 50
	zeroCount := 0
	for _, line := range input {
		direction := line[0]
		number, err := strconv.Atoi(line[1:])
		if err != nil {
			return 0, err
		}
		if direction == 'R' {
			for number > 0 {
				// fmt.Println("RIGHT number")
				// fmt.Println(number)
				if dial+number > 99 {
					zeroCount++
					number -= 100 - dial
					dial = 0
				} else {
					dial = dial + number
					number = 0
				}

				// fmt.Println("dial")
				// fmt.Println(dial)
				// fmt.Println("count")
				// fmt.Println(zeroCount)
			}
		}
		if direction == 'L' {
			for number > 0 {
				// fmt.Println("LEFT number")
				// fmt.Println(number)
				if dial-number == 0 {
					zeroCount++
					number -= dial
					dial = 0
				} else if dial-number < 0 {
					if dial != 0 {
						zeroCount++
					}
					number -= dial + 1
					dial = 99
				} else {
					dial = dial - number
					number = 0
				}
				// fmt.Println("dial")
				// fmt.Println(dial)
				// fmt.Println("count")
				// fmt.Println(zeroCount)
			}
		}
	}
	return zeroCount, nil
}

func solve1(input []string) (int, error) {
	dial := 50
	zeroCount := 0
	for _, line := range input {
		direction := line[0]
		number, err := strconv.Atoi(line[1:])
		if err != nil {
			return 0, err
		}
		if direction == 'R' {
			dial += number
			dial = dial % 100
		}
		if direction == 'L' {
			dial -= number % 100
			if dial < 0 {
				dial += 100
			}
		}
		if dial == 0 {
			zeroCount++
		}
	}
	return zeroCount, nil
}
