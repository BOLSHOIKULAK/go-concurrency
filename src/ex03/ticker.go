package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type InvalidArgument struct{}

var _ error = InvalidArgument{}

func main() {
	k := flag.Uint("k", 0, "ticker step in seconds")

	flag.Parse()
	if *k == 0 || uint64(*k) > uint64(math.MaxInt64/int64(time.Second)) {
		fmt.Println(InvalidArgument{})
		return
	}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)

	ticker(*k)

	<-signals
	fmt.Println("Termination")
}

func ticker(k uint) {
	var i int = 0
	var timer uint = 0

	go func() {
		for true {
			time.Sleep(time.Duration(k) * time.Second)
			i++
			timer += k
			fmt.Println("Tick", i, "since", timer)
		}
	}()
}

func (error InvalidArgument) Error() string {
	return ("Invalid argument k")
}
