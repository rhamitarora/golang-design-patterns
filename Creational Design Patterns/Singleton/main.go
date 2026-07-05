package main

import (
	"fmt"
	"sync"
)

// main launches many goroutines that all ask for the singleton at the same
// time. A sync.WaitGroup is used to wait for every goroutine to finish
// (this is the correct way to wait, instead of fmt.Scanln).
//
// Every goroutine prints the address of the instance it received. Because
// there is only one instance, all printed addresses are identical, and
// "Creating single instance now." is printed only once.
func main() {
	var wg sync.WaitGroup

	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			instance := getInstance()
			fmt.Printf("goroutine %2d got instance %p\n", id, instance)
		}(i)
	}

	wg.Wait()
}
