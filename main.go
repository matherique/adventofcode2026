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

	i := 0
	j := 0
	for {
		if input[j] == colors[i % 6] {
			fmt.Println(i, j, input[j], colors[i % 6])
			j+=1
		}

		if j == len(input) {
			break 
		}

		i+= 1
	}

	fmt.Println(i)

}

