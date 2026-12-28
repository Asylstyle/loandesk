package main

import "fmt"

func main() {
	ids := make(chan int)
	go func() {
		ids <- 42
	}()
	fmt.Println(<-ids)

	books := []int{42, 7, 0, 18, 23, 51}
	ch := make(chan int)
	go func() {
		for _, id := range books {
			ch <- id
		}
	}()

	for i := range books {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(<-ch)
	}
	fmt.Println()
}
