package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type entry struct {
	id    int64
	count int
}

var testData = []int64{
	57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43,
	76, 43, 78, 57, 45, 57, 76, 43, 43, 76,
}

func solve(ids []int64) (int64, int64) {
	counts := make(map[int64]int)
	for _, id := range ids {
		counts[id]++
	}

	entries := make([]entry, 0, len(counts))
	for id, count := range counts {
		entries = append(entries, entry{id: id, count: count})
	}

	// Sort by frequency descending, then by ID ascending for deterministic ordering
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].count != entries[j].count {
			return entries[i].count > entries[j].count
		}
		return entries[i].id < entries[j].id
	})

	n := len(entries)
	if n < 3 {
		log.Fatalf("need at least 3 distinct IDs, got %d", n)
	}

	part1 := entries[0].id * entries[1].id * entries[2].id
	part2 := entries[n-1].id * entries[n-2].id * entries[n-3].id
	return part1, part2
}

func parseFile(path string) ([]int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var ids []int64
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		val, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid integer %q: %w", line, err)
		}
		ids = append(ids, val)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func main() {
	// Verify against the riddle's test data
	testP1, testP2 := solve(testData)
	if testP1 != 186276 {
		log.Fatalf("Test Part 1 failed: expected 186276, got %d", testP1)
	}
	if testP2 != 193050 {
		log.Fatalf("Test Part 2 failed: expected 193050, got %d", testP2)
	}
	fmt.Printf("Test data passed! Part 1: %d, Part 2: %d\n", testP1, testP2)

	// Solve for input.long.txt
	ids, err := parseFile("input.long.txt")
	if err != nil {
		log.Fatalf("failed to read input.long.txt: %v", err)
	}
	p1, p2 := solve(ids)
	fmt.Printf("input.long.txt -> Part 1: %d, Part 2: %d\n", p1, p2)
}
