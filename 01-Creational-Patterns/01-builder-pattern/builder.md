# Builder Pattern
 
> When construction gets a little bit too complicated.
 
Builder is a **creational pattern**. It builds a complicated object **one step at a time** instead of all at once.
 
## Analogy: ordering a sandwich at Subway
 
You don't shout the whole order in one breath. You pick the bread, then the filling, then the cheese, then the veggies, then the sauce. At the end you say "done" and get the sandwich.
 
Each step is small and clear, and you can skip the ones you don't want.
 
## The problem it solves
 
Some objects are simple and need just one constructor call. But a constructor with 10 arguments becomes unreadable:
 
```go
NewPerson("Ronald", "Bangalore", "Begur", "IBM", "Developer", 30, true, false, "", 0)
```
 
- You can't tell which value is which.
- It's easy to swap two arguments by mistake.
- You must pass values even for fields you don't care about.
 
With a builder, the same object reads like plain English:
 
```go
p := NewPersonBuilder().
        Name("Ronald").
        Lives("Bangalore").
        WorksAt("IBM").
        AsA("Developer").
        Build()
```
 
## When to use it
 
- **Use it** when an object has many fields, many of them optional, or must be set up in several steps.
- **Skip it** when the object has only 2–3 fields; a plain struct literal or constructor is simpler.
 
---
 
**Remember in one line:** when an object has lots of parts, let a helper put it together step by step, then call `Build()` to get the finished object.
 