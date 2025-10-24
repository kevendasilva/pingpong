package main

import (
	"fmt"
	"time"
)

func ping(c chan string) {
	for {
		c <- "Ping"
		time.Sleep(1000)
	}
}

func pong(c chan string) {
	for {
		c <- "Pong"
		time.Sleep(2000)
	}
}

func main() {
	c := make(chan string)
	go ping(c)
	go pong(c)

	for {
		fmt.Println(<-c)
		time.Sleep(1000)
	}
}
