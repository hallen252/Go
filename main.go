package main

import (
	"fmt"
	"math/rand"
)

func main() {
	number := make(chan int)
	square := make(chan int)

	go func() {
		for i := 0; i < 10; i++ {
			num := rand.Intn(101)
			number <- num
		}
		close(number)
	}()
	go func() {
		for num := range number {
			square <- num * num
		}
		close(square)
	}()
	for num := range square {
		fmt.Println(num)
	}

}
