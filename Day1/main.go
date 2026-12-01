package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type Entry struct {
	Number int
	Count  int
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	counts := make(map[int]int)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			continue
		}
		counts[n]++
	}

	var entries []Entry

	for num, count := range counts {
		entries = append(entries, Entry{
			Number: num,
			Count:  count,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Count > entries[j].Count
	})

	top := top3(entries)
	least := least3(entries)

	fmt.Printf("\n")
	fmt.Println("Top 3:")
	printEntries(top)
	product := multiplyEntries(top)
	fmt.Printf("Product of top 3 numbers: %d\n", product)
	fmt.Printf("\n")

	fmt.Println("Least 3:")
	printEntries(least)

	product = multiplyEntries(least)
	fmt.Printf("Product of least 3 numbers: %d\n", product)
}

func top3(entries []Entry) []Entry {
	end := 3
	if len(entries) < end {
		end = len(entries)
	}
	return entries[:end]
}

func least3(entries []Entry) []Entry {
	var least []Entry
	for i := len(entries) - 1; i >= 0 && i >= len(entries)-3; i-- {
		least = append(least, entries[i])
	}
	return least
}

func printEntries(entries []Entry) {
	for _, entry := range entries {
		fmt.Printf("%d -> %d occurrences\n",
			entry.Number,
			entry.Count)
	}
}

func multiplyEntries(entries []Entry) int {
	product := 1

	for _, entry := range entries {
		product *= entry.Number
	}

	return product
}
