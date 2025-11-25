# Key features: Go, F#, Clojure, and Kotlin

This document summarizes the key features of four modern programming languages (Go, F#, Clojure, Kotlin). Each language has a short feature list, at least one short code snippet, and a comparison table that also contrasts them with traditional languages (C, Java, Python, JavaScript).

---

## Go (Golang)

Key features
- Statically typed, compiled language with a simple syntax.
- Designed for concurrency: goroutines and channels make concurrent programming lightweight and composable.
- Fast compilation, small runtime, good for network and server code.
- Garbage-collected, with explicit focus on simplicity and predictable performance.
- Batteries-included standard library for networking, HTTP, and tooling (gofmt, go vet).

Example: goroutine + channel (producer/consumer)

```go
package main

import (
    "fmt"
    "time"
)

func producer(ch chan<- int) {
    for i := 1; i <= 5; i++ {
        ch <- i
        time.Sleep(100 * time.Millisecond)
    }
    close(ch)
}

func main() {
    ch := make(chan int)
    go producer(ch)

    for v := range ch {
        fmt.Println("received:", v)
    }
}
```

Notes: Save to `main.go` and run `go run main.go`.

---

## F#

Key features
- Functional-first language on .NET with strong static typing and type inference.
- Immutable data by default, concise expression syntax, pattern matching, and algebraic data types (via discriminated unions).
- Seamless interop with the .NET ecosystem (libraries, runtime).
- Supports imperative and object-oriented styles when needed; good for domain modelling and data transformation.

Example: simple pipeline and discriminated union

```fsharp
// Requires dotnet SDK: save as Program.fs and run with `dotnet fsi Program.fs` or compile

type Shape =
    | Circle of radius: float
    | Rect of width: float * height: float

let area = function
    | Circle r -> System.Math.PI * r * r
    | Rect (w,h) -> w * h

let shapes = [Circle 1.0; Rect (2.0, 3.0)]
let areas = shapes |> List.map area
printfn "Areas: %A" areas
```

Notes: F# shines for concise algorithms, data pipelines, and safe domain logic on the JVM or .NET.

---

## Clojure

Key features
- A dynamic, immutable Lisp dialect that runs on the JVM (and other hosts via variants).
- Emphasizes immutable data structures, REPL-driven development, and code-as-data (macros).
- Concurrency facilities: software transactional memory (STM), agents, core.async (channels similar to CSP).
- Strong Java interop allows using existing JVM libraries.

Example: simple data transformation with immutable collections

```clojure
;; Save as example.clj and run with `clojure example.clj` or use a REPL
(ns example.core)

(def numbers [1 2 3 4 5])

(defn square [x] (* x x))

(->> numbers
     (map square)
     (filter even?)
     (println "even squares:"))
```

Notes: typical use is REPL-driven development and building immutable data pipelines or concurrent systems.

---

## Kotlin

Key features
- Statically typed language targeting the JVM, JavaScript, and native — designed for interoperability with Java.
- Concise syntax, null-safety at the type level, data classes, extension functions, and coroutines for asynchronous programming.
- Officially supported for Android development; also used for server-side and multiplatform projects.

Example: data class, null-safety, and simple coroutine (requires kotlinx-coroutines)

```kotlin
// Kotlin snippet: data class and extension

data class Person(val name: String, val age: Int)

fun Person.isAdult() = this.age >= 18

fun main() {
    val p = Person("Alex", 21)
    println("${p.name} adult? " + p.isAdult())
}
```

Notes: To run a coroutine example you'll usually add kotlinx-coroutines as a dependency and use `runBlocking { }` in small scripts.

---

## Comparison table (compact)

| Feature / Language | Go | F# | Clojure | Kotlin | C | Java | Python | JavaScript |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Typing | static | static (inferred) | dynamic | static (inferred) | static | static | dynamic | dynamic |
| Paradigm | imperative, concurrent, procedural | functional-first | functional (Lisp), dynamic | object-functional | procedural | object-oriented | multi-paradigm (OO/proc) | multi-paradigm (prototype) |
| Concurrency model | goroutines + channels (CSP) | async workflows, tasks | STM, agents, core.async | coroutines (suspend), threads | threads, low-level | threads, executors | threads + async (asyncio) | event loop (Promises, async/await) |
| Memory | GC | GC (.NET) | GC (JVM) | GC (JVM) | manual (stack/heap), minimal runtime | GC (JVM) | GC | GC |
| Interop | C via cgo, native tooling | .NET CLR | JVM | Java/JVM, JS, native | C ABI | JVM ecosystem | C extensions | Web APIs, Node APIs |
| Null-safety | nil for pointers, explicit | option types via libraries | nil (dynamic) | built-in null-safety | none (unsafe) | nullable references | None by type (runtime) | nullable by value/reference |
| Typical use cases | network servers, tools, infra | domain modelling, data processing (on .NET) | data pipelines, REPL-driven apps | Android, server, multiplatform | systems, embedded | enterprise apps | scripting, data science, web | web front-end/back-end |
| Compile / run | compiled (fast) | compiled to IL or script | compiled to JVM bytecode at runtime | compiled to JVM/JS/native | compiled to native | compiled to bytecode | interpreted/compiled (pyc) | JIT in engines |

Notes on table: "Traditional" here means widely-used established languages (C, Java, Python, JavaScript). Each modern language offers a different trade-off: Go emphasizes simplicity and concurrency; F# emphasizes functional modelling on .NET; Clojure emphasizes immutability and REPL-driven development on JVM; Kotlin modernizes Java interop with safety and concision.

---

## Quick tips for trying snippets
- Go: install Go SDK, `go run main.go`.
- F#: install .NET SDK; use `dotnet fsi` for scripts or create a console app with `dotnet new console -lang F#`.
- Clojure: install the `clojure` CLI or use Leiningen; run script with `clojure example.clj`.
- Kotlin: install the Kotlin compiler or use `kotlinc` or `gradle`/`maven` for projects; small scripts can use `kotlin` runner.

---

## Closing
This file provides a compact overview and sample code to get started. If you'd like, I can:
- Add runnable project templates for each language (small `main` with build scripts).
- Expand the table with benchmarks, real-world pros/cons, or ecosystem notes.


*Generated on: 2025-11-10*
