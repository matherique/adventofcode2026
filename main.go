package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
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

	colors := strings.Split("roygbv", "")

	input := strings.Split(string(data[:len(data)-1]), "")

	set := make(map[string]int)
	for _, item := range input {
		set[item] += 1
	}

	t := len(colors)

	i := 0
	var n strings.Builder
	for {
		for x := range t {
			y := t - x

			current := colors[y%6]

			if v := set[current]; v > 0 { 
				n.WriteString(current)
				set[current] -= 1
				break
			}
		}

		if i == len(input) {
			break
		}

		i += 1
	}

	fmt.Println(n.String())

	input = strings.Split(n.String(), "")

	ii := 1
	j := 0
	for {
		if input[j] == colors[ii%6] {
			j += 1
		}

		if j == len(input) {
			break
		}

		ii += 1
	}

	fmt.Println(ii)

}
