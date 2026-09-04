package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"sort"
	"sync"
	"time"
)

func main() {
	n := flag.Int("n", 0, "number of goroutines")
	m := flag.Int("m", 0, "maximum sleep in milliseconds")

	flag.Parse()

	result := make([][]int, *n)

	for i := range result {
		result[i] = make([]int, 2)
	}

	var wg sync.WaitGroup

	wg.Add(*n)

	for i := 0; i < *n; i++ {
		go func(index int) {
			defer wg.Done()

			sleepMilli := rand.IntN(*m + 1)

			time.Sleep(time.Duration(sleepMilli) * time.Millisecond)

			result[index][0] = index + 1
			result[index][1] = sleepMilli

		}(i)
	}

	wg.Wait()

	sort.Slice(result, func(i, j int) bool {
		return result[i][1] > result[j][1]
	})

	for i := range result {
		fmt.Println("Gorutina's number:", result[i][0], "  Sleep time:", result[i][1])
	}
}
