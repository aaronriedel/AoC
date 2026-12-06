package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

var (
	list1   []int
	result1 int
)

func main() {
	map1 := make(map[int]int)
	fmt.Println("✨ AoC 2026 Day 1 Puzzle 1 ✨")
	file, err := os.Open("data.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	line := bufio.NewScanner(file)
	for line.Scan() {
		data, _ := strconv.Atoi(line.Text())
		list1 = append(list1, data)
	}

	fmt.Printf("%v\n", list1)

	for _, x := range list1 {
		map1[x]++
	}

	keys := make([]int, 0, len(map1))

	for key := range map1 {
		keys = append(keys, key)
	}
	sort.SliceStable(keys, func(i, j int) bool {
		return map1[keys[i]] > map1[keys[j]]
	})
	result1 := keys[0] * keys[1] * keys[2]
	fmt.Printf("Result 1 for Day 1 is %d", result1)

	fmt.Println("✨ AoC 2026 Day 1 Puzzle 2 ✨")
	sort.SliceStable(keys, func(i, j int) bool {
		return map1[keys[i]] < map1[keys[j]]
	})
	result2 := keys[0] * keys[1] * keys[2]
	fmt.Printf("Result 2 for Day 1 is %d", result2)
}
