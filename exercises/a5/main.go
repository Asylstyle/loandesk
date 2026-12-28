package main

import "fmt"

func produce(done <-chan struct{}) <-chan int {
	numbers := make(chan int)
	go func() {
		defer close(numbers)
		for i := 1; ; i++ {
			select {
			case <-done:
				return
			case numbers <- i:
			}
		}
	}()
	return numbers
}

func main() {
	done := make(chan struct{})
	numbers := produce(done)
	for range 3 {
		fmt.Println(<-numbers)
	}
	close(done)
	for range numbers {
	}
	fmt.Println("producer stopped")
}
