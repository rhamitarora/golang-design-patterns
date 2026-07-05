# Go Design Patterns

A collection of classic **software design patterns** implemented in Go, with runnable
examples and documentation for each pattern.

Design patterns are reusable solutions to common problems in software design. They
are grouped into three categories:

| Category | Purpose |
| --- | --- |
| **Creational** | How objects are created and instantiated |
| **Structural** | How objects and classes are composed into larger structures |
| **Behavioral** | How objects communicate and share responsibility |

---

## Categories

### [Creational Design Patterns](Creational%20Design%20Patterns)

Patterns that deal with object creation mechanisms.

| Pattern | Description |
| --- | --- |
| [Singleton](Creational%20Design%20Patterns/Singleton) | Ensures a type has only one instance, shared across the whole process |

> Structural and Behavioral pattern categories will be added over time.

---

## Repository layout

```
golang-design-patterns/
└── Creational Design Patterns/
    └── Singleton/
        ├── single.go   # implementation
        ├── main.go     # client / demo
        ├── go.mod      # module definition
        └── README.md   # pattern documentation
```

---

## Running an example

Each pattern folder is a self-contained Go module. To run one:

```bash
cd "Creational Design Patterns/Singleton"
go run .
```

Add the race detector to verify concurrency safety where relevant:

```bash
go run -race .
```
