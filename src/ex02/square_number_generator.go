package main

import (
	"flag"
	"fmt"
	"math"
)

type TooLargeNumber struct{}

var _ error = TooLargeNumber{}

func main() {
	k := flag.Int("k", 0, "start of the number range")
	n := flag.Int("n", 0, "end of the number range")

	flag.Parse()

	if (*n > 0 && *n > math.MaxInt / *n) || (*n < 0 && *n < math.MaxInt / *n) || (*k > 0 && *k > math.MaxInt / *k) || (*k < 0 && *k < math.MaxInt / *k) {
		fmt.Println(TooLargeNumber{})
		return
	}

	sq := squaring(generator(*k, *n))

	for i := range sq {
		fmt.Print(i, "\n")
	}

}

func generator(k, n int) <-chan int {
	numbers := make(chan int)

	go func() {
		defer close(numbers)

		for k <= n {
			numbers <- k

			if k == n {
				break
			}
			k++
		}

	}()

	return numbers
}

func squaring(numbers <-chan int) <-chan int {
	squar := make(chan int)

	go func() {
		defer close(squar)

		for number := range numbers {
			squar <- number * number
		}
	}()

	return squar
}

func (error TooLargeNumber) Error() string {
	return "Too large a number"
}
