# Go Assignment — Plain and Simple

## Quick start (PowerShell)

1. Open PowerShell and change to this folder:

```powershell
cd d:\go_assignment
```

2. Run the Hello World example:

```powershell
go run hello_fixed.go
```

3. Run any specific demo (recommended):

```powershell
go run go_variables_demo.go
go run go_control_flow_examples.go
```

Notes
- Avoid `go run .` in this folder because many demos define a `main` function — run single files instead.

---

## Project layout (short)

```
d:\go_assignment
├─ hello.go
├─ task_3.go
├─ task_4.go
├─ task_5.go
├─ task_6.go
├─ task_7.go
├─ task_8.go
├─ mymath\mymath.go
├─ language_features.md
├─ hello.fsx
├─ go.mod
└─ installation.md

```


How to run a single example

1. Open PowerShell and go to this folder, e.g.:

```powershell
cd d:\go_assignment
```

2. Run a single file with `go run <filename>.go`. Example:

```powershell
go run task2.go
```

Note: if you see errors about multiple `main` functions, run a single file by path (as above) instead of `go run .` which builds the whole folder.

What I did
- Each file is documented with brief comments explaining what it shows.
- Added a small custom package (`mymath`) to show how to split code into reusable pieces.

Task 3 - ![alt text](image-2.png)
Task 4 - ![alt text](image-3.png)
Task 5 - ![alt text](image-4.png)
Task 6 - ![alt text](image-5.png)
Task 7 - ![alt text](image-6.png)
Task 8 - ![alt text](image-7.png)