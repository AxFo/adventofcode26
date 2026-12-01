package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	inputFile := os.Args[1]

	f, err := os.Open(inputFile)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	ids := make(map[int64]int)
	for scanner.Scan() {
		id, err := strconv.ParseInt(scanner.Text(), 10, 64)
		if err != nil {
			panic(err)
		}

		count := ids[id]
		ids[id] = count + 1
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	top := GetKeyOfNLargestValues(ids, 3)
	fmt.Println("top: ", top)

	var result int64
	result = 1
	for _, v := range top {
		result *= v
	}

	fmt.Printf("Result 1: %d\n", result)

	bot := GetKeyOfNSmallestValues(ids, 3)
	fmt.Println("bot: ", bot)

	result = 1
	for _, v := range bot {
		result *= v
	}

	fmt.Printf("Result 2: %d\n", result)

}

func GetKeyOfNLargestValues(m map[int64]int, k int) []int64 {
	type kv struct {
		Key   int64
		Value int
	}

	var ss []kv
	for k, v := range m {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	result := make([]int64, k)
	for i := range k {
		result[i] = ss[i].Key
	}
	return result
}

func GetKeyOfNSmallestValues(m map[int64]int, k int) []int64 {
	type kv struct {
		Key   int64
		Value int
	}

	var ss []kv
	for k, v := range m {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value < ss[j].Value
	})

	result := make([]int64, k)
	for i := range k {
		result[i] = ss[i].Key
	}
	return result
}
