## Basics first
 
- **Constructor:** a special function or method that is called automatically when a new object (instance) of a class is created. It sets the object's initial state and prepares it for use.
- **Object:** a self-contained unit of code that bundles data and behaviour together.
 
In Go there are no classes or built-in constructors, so we write plain functions (usually named `NewXxx`) to do the constructor's job. Those functions are factories.