package solutions

import (
	"bufio"
	"fmt"
	"os"
)

type kvp struct {
	Key   int
	Value int
}

func ReadFile2(filepath string) string {
	file, err := os.Open(filepath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var values string

	for scanner.Scan() {
		values = scanner.Text()
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return values
}

func Day2() {
	values := ReadFile2("files/day2")
	fmt.Println(values)

	// m := map[int]int{}
	// var top []kv
	//
	// for _, v := range values {
	// 	m[v]++
	// }
	//
	// for k, v := range m {
	// 	top = append(top, kv{k, v})
	// }
	//
	// sort.Slice(top, func(i, j int) bool {
	// 	return top[i].Value > top[j].Value
	// })
	//
	// for _, kv := range top[:3] {
	// 	fmt.Printf("%d, %d\n", kv.Key, kv.Value)
	// }
	//
	// fmt.Println(top[0].Key * top[1].Key * top[2].Key)
	// fmt.Println(top[len(top)-1].Key * top[len(top)-2].Key * top[len(top)-3].Key)
}
