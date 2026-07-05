# Creational Design Patterns

**Creational patterns** deal with **object creation mechanisms** — how objects are
instantiated — while hiding the creation logic and making the system independent of
how its objects are created and composed.

## Patterns in this category

| Pattern | Description | Status |
| --- | --- | --- |
| [Singleton](Singleton) | Ensures a type has only one instance for the whole process, with a global access point | ✅ Available |
| Factory Method | Defines an interface for creating an object, letting subtypes decide which to instantiate | ⬜ Planned |
| Abstract Factory | Creates families of related objects without specifying concrete types | ⬜ Planned |
| Builder | Constructs complex objects step by step | ⬜ Planned |
| Prototype | Creates new objects by cloning an existing instance | ⬜ Planned |

---

## Running an example

Each pattern folder is a self-contained Go module:

```bash
cd Singleton
go run .
```

See each pattern's `README.md` for details and interview notes.
