package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	file, err := os.Open("input.txt")

	if err != nil {
		log.Fatalf("could not open file: %v\n", err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	if err := scanner.Err(); err != nil {
		log.Fatalf("could not scan file: %v", err)
	}

	lines := make([]string, 0)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
		lines = append(lines, scanner.Text())
	}

	sw := len(lines[0])
	sh := len(lines)

	fmt.Println(sw, sh)

	var total int
	for j := range len(lines) {
		for i := range len(lines[j]) {
			for ii := i + 1; ii < len(lines[j]); ii += 1 {
				if lines[j][i] == '#' && lines[j][ii] == '#' {
					diff := ii - i

					if j + diff >= sh {
						continue
					}

					if lines[j+diff][i] == '#' && lines[j+diff][ii] == '#' {
						total += 1
					}
				}
			}
		}
	}

	fmt.Println(total)
}
