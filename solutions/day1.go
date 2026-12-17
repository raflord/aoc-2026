package solutions

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type kv struct {
	Key   int
	Value int
}

func ReadFile1(filepath string) []int {
	file, err := os.Open(filepath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	values := []int{}

	for scanner.Scan() {
		fmt.Println(scanner.Text())
		strconv.Atoi(scanner.Text())
		i, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}
		values = append(values, i)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return values
}

func Day1() {
	values := ReadFile1("files/day1")

	m := map[int]int{}
	var top []kv

	for _, v := range values {
		m[v]++
	}

	for k, v := range m {
		top = append(top, kv{k, v})
	}

	sort.Slice(top, func(i, j int) bool {
		return top[i].Value > top[j].Value
	})

	for _, kv := range top[:3] {
		fmt.Printf("%d, %d\n", kv.Key, kv.Value)
	}

	fmt.Println(top[0].Key * top[1].Key * top[2].Key)
	fmt.Println(top[len(top)-1].Key * top[len(top)-2].Key * top[len(top)-3].Key)
}
