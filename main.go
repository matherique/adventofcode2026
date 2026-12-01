package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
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

	set := make(map[int]int)
	itens := strings.SplitSeq(string(data), "\n")

	var vf, vs, vt int
	var f, s, t int

	for sitem := range itens {
		if len(sitem) == 0 {
			continue
		}
		
		item, _ := strconv.Atoi(sitem)

		set[item] += 1

		i := set[item]

		if item == s || item == f || item == t {
			continue
		}

		if i > vf {
			vt = vs
			vs = vf
			vf = i

			t = s
			s = f
			f = item
		} else {
			if i > vs {
				vt = vs
				vs = i

				t = s
				s = item
			} else {
				if i > vt {
					vt = i

					t = item
				}
			}
		}

	}

	fmt.Println(f * s * t)
}
