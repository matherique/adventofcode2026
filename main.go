package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")

	if err != nil {
		log.Fatalf("could not open file: %v\n", err)
	}

	data, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("could not read all data from file: %v\n", err)
	}

	var i int
	v := make([]byte, 0)

	numbers := make([]int, 0)
	set := make(map[int]int)
	for {
		if len(data) == i {
			break
		}

		if data[i] != '\n' {
			v = append(v, data[i])
		} else {
			n, _ := strconv.Atoi(string(v))
			numbers = append(numbers, n)
			set[n] += 1
			v = make([]byte, 0)
		}

		i += 1
	}

	keys := make([]int, 0)

	for k := range set {
		keys = append(keys, k)
	}

	n := len(keys)

	for i := 0; i < n-1; i++ {
		swap := false
		for j := 0; j < n-i-1; j++ {
			if set[keys[j]] > set[keys[j+1]] {
				keys[j], keys[j+1] = keys[j+1], keys[j]
				swap = true
			}
		}

		if !swap {
			break
		}
	}

	fmt.Println(keys)

	least := keys[:3]
	most := keys[n-3 : n]

	fmt.Println("most:", most[0] * most[1] * most[2])
	fmt.Println("least: ", least[0] * least[1] * least[2])
}
