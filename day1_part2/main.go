package main

import (
	"log"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"utils"
)

func solve(input string) {
	splited := strings.Split(input, "\n")

	numbers := []int64{}
	for _, s := range splited {
		num, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			log.Fatalf("Cannot parse %s to int64: %s", s, err)
		}
		numbers = append(numbers, num)
	}

	slices.Sort(numbers)

	countMap := map[int64]int{}
	keys := []int64{}
	for _, n := range numbers {
		count, ok := countMap[n]
		if !ok {
			countMap[n] = 0
			keys = append(keys, n)
		}

		count += 1
		countMap[n] = count
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return countMap[keys[i]] < countMap[keys[j]]
	})

	// Comment below to not reverse keys
	// slices.Reverse(keys)

	candidates := keys[:3]

	answer := int64(1)
	for _, key := range candidates {
		answer *= key
	}

	log.Printf("Answer: %d", answer)
}

func main() {
	// Check argument size
	if len(os.Args) != 2 {
		log.Fatal("Usage: go run main.go [data filename]")
	}

	filename := os.Args[1]

	// Read file
	data, err := utils.ReadFile(filename)
	if err != nil {
		log.Fatalf("Cannot read file %s: %s", filename, err)
	}

	// Solve the problem
	solve(data)
}
