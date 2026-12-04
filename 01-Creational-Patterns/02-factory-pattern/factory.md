# Factory Pattern

> Factories are ways of controlling how an object is constructed.

## What is it?

Factory is a **creational pattern**. A factory is a helper that gives you a **complete, ready-to-use object in one call** (wholesale creation, not piecewise like a builder).

A factory is any entity that takes care of object creation. It can be a **function** (most common in Go, usually named `NewXxx`) or a **dedicated struct**.

## Analogy

**Ordering a meal combo at McDonald's.** You don't build the meal yourself. You say "one Meal No. 3" and get the whole thing at once: burger, fries and drink, already put together correctly. The kitchen (the factory) knows how to make it.

## Problem which it solves

Object creation logic can become too complicated or confusing:

- A struct has **too many fields**, and all of them must be initialized correctly.
- A struct has **slices and maps** that must be created with `make`.
- Every new object should start with **default values**.

Without a factory, it's easy to get this wrong:

```go
type Person struct {
    Name    string
    Age     int
    Skills  []string
    Contact map[string]string
}

p := Person{Name: "Ronald"}
p.Contact["email"] = "r@ibm.com" // panic: assignment to entry in nil map
```

With a factory function, one call returns a safe, ready-to-use object:

```go
func NewPerson(name string) *Person {
    return &Person{
        Name:    name,
        Age:     18,                      // sensible default
        Skills:  []string{},              // ready to append
        Contact: make(map[string]string), // ready to use
    }
}

p := NewPerson("Ronald")
p.Contact["email"] = "r@ibm.com" // works
```

The factory can also be a dedicated struct that remembers settings:

```go
type PersonFactory struct {
    defaultCity string
}

func (f *PersonFactory) Create(name string) *Person {
    p := NewPerson(name)
    p.Contact["city"] = f.defaultCity
    return p
}

blrFactory := &PersonFactory{defaultCity: "Bangalore"}
p := blrFactory.Create("Ronald")
```

## When to use it?

- **Use it** when a struct needs correct setup every time: maps or slices to `make`, default values, or many fields that must all be initialized.
- **Skip it** when the struct is simple and its zero value is already usable.

---

**Remember in one line:** a factory is a helper that gives you a complete, correctly set-up object in one call, so you never have to put it together by hand.