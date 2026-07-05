package main

import (
	"fmt"
	"sync"
)

// single is the type we want to have exactly one instance of.
type single struct {
	name string
}

var (
	// singleInstance holds the one and only instance.
	singleInstance *single

	// once guarantees the initialization runs exactly one time,
	// even when many goroutines call getInstance concurrently.
	once sync.Once
)

// getInstance returns the shared *single instance.
//
// sync.Once is the idiomatic Go way to build a singleton:
//   - the instance is created lazily (only on first use)
//   - initialization happens exactly once
//   - it is safe under concurrent access without manual locking
//
// This is preferred over a naive `if singleInstance == nil` check,
// which is a data race, and over double-checked locking, whose outer
// unsynchronized read is also a data race.
func getInstance() *single {
	once.Do(func() {
		fmt.Println("Creating single instance now.")
		singleInstance = &single{name: "my-singleton"}
	})
	return singleInstance
}
