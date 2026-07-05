# Singleton Pattern in Go

The **Singleton** pattern ensures that **only one instance of a type exists for the
whole process**, and everyone shares that same instance.

Go has no classes, so a singleton is built from:

- a **package-level variable** that holds the instance
- a **getter function** that returns it
- **`sync.Once`** to make initialization one-time and thread-safe

---

## 1. When to use it

Use a singleton when you want **one shared object** for the entire application:

- DB connection manager
- config loader
- logger
- cache manager
- metrics client

---

## 2. The idiomatic Go way: `sync.Once`

See [single.go](single.go) and [main.go](main.go) in this folder.

```go
package main

import (
	"fmt"
	"sync"
)

type single struct {
	name string
}

var (
	singleInstance *single
	once           sync.Once
)

func getInstance() *single {
	once.Do(func() {
		fmt.Println("Creating single instance now.")
		singleInstance = &single{name: "my-singleton"}
	})
	return singleInstance
}
```

`once.Do` guarantees:

- initialization runs **only once**
- it is **thread-safe**
- many goroutines can call `getInstance()` safely

---

## 3. Run this example

```bash
cd "Creational Design Patterns/Singleton"
go run .
```

### Expected output

`Creating single instance now.` is printed **exactly once**, and every goroutine
receives the **same address**:

```
Creating single instance now.
goroutine  0 got instance 0xc000012345
goroutine  1 got instance 0xc000012345
goroutine  2 got instance 0xc000012345
...
```

Run with the race detector to confirm it is race-free:

```bash
go run -race .
```

---

## 4. Naive singleton (NOT safe)

```go
func getInstance() *single {
	if singleInstance == nil {
		singleInstance = &single{} // two goroutines can both enter here
	}
	return singleInstance
}
```

If two goroutines both see `singleInstance == nil`, they both create an object and
the singleton breaks. **Not safe** in concurrent programs.

---

## 5. Double-checked locking (NOT idiomatic in Go)

```go
var lock = &sync.Mutex{}
var singleInstance *single

func getInstance() *single {
	if singleInstance == nil { // <-- unsynchronized read = DATA RACE
		lock.Lock()
		defer lock.Unlock()
		if singleInstance == nil {
			singleInstance = &single{}
		}
	}
	return singleInstance
}
```

### Why it is a problem in Go

The **outer** `if singleInstance == nil` is a **read without a lock**, while another
goroutine may be **writing** `singleInstance = &single{}` inside the lock.

A concurrent, unsynchronized read + write of the same variable is a **data race** in
Go — even though the *write* is protected by the mutex, the *outer read* is not.

Timeline of the race:

1. `G1` passes the outer `if` and takes the lock.
2. `G1` starts writing `singleInstance = &single{}`.
3. At the same moment `G2` executes the outer `if singleInstance == nil` (read).
4. `G1` is writing while `G2` is reading → **data race**.

You can see it with:

```bash
go run -race .
```

```
WARNING: DATA RACE
Read at 0x...   main.getInstance()
Previous write at 0x...   main.getInstance()
```

---

## 6. Safe mutex version (both read and write locked)

If you want to use a mutex, **both** the read and the write must be under the lock:

```go
var lock sync.Mutex
var singleInstance *single

func getInstance() *single {
	lock.Lock()
	defer lock.Unlock()
	if singleInstance == nil {
		singleInstance = &single{}
	}
	return singleInstance
}
```

Correct, but **every** call pays the lock cost — even after the instance exists.
That is why `sync.Once` is preferred.

---

## 7. Real-world example: Logger singleton

```go
package logger

import (
	"log"
	"os"
	"sync"
)

var (
	instance *log.Logger
	once     sync.Once
)

func GetLogger() *log.Logger {
	once.Do(func() {
		instance = log.New(os.Stdout, "APP: ", log.Ldate|log.Ltime|log.Lshortfile)
	})
	return instance
}
```

---

## 8. Waiting for goroutines: use `WaitGroup`, not `fmt.Scanln`

`fmt.Scanln()` only keeps the program alive; it is not a synchronization tool. Use a
`sync.WaitGroup` to actually wait for goroutines to finish (as done in
[main.go](main.go)).

---

## 9. Interview notes

**How do you implement Singleton in Go?**

> In Go, a singleton is a package-level instance variable plus a getter protected by
> `sync.Once`. `sync.Once` ensures the instance is initialized only once, even when
> many goroutines call the getter concurrently. It is preferred over a naive
> `if instance == nil` check, which is a data race, and over double-checked locking,
> whose outer unsynchronized read is also a data race.

**Why is the outer nil check unsafe?**

> That first `if singleInstance == nil` is a read outside synchronization. Another
> goroutine may simultaneously run `singleInstance = &single{}` in the critical
> section. A concurrent unsynchronized read and write of the same variable is a data
> race in Go, even if the write itself is protected by a mutex.

**Common follow-ups**

- *Why not use a global variable directly?* — Singleton gives controlled/lazy
  initialization, encapsulation, and easier future changes.
- *Is singleton always good?* — No. It introduces hidden global state, makes testing
  and mocking harder, and increases coupling. Dependency injection is often preferred
  in Go for testability.
- *Is `init()` the same as a singleton?* — No. `init()` runs eagerly at package load;
  a singleton is created lazily on first use.

---

## Files

| File | Purpose |
| --- | --- |
| [single.go](single.go) | Singleton implementation using `sync.Once` |
| [main.go](main.go) | Client code: 30 concurrent goroutines share one instance |
| [go.mod](go.mod) | Go module definition |
