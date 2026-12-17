# Go Learning Q&A Documentation

A concise reference of questions, ambiguities, and core Go concepts covered while learning Go and building projects (`httpserver`, `file_reader`, `task_tracker`, `github-user-activity`).

---

## 1. Packages, Modules & Testing Rules

### Why wasn't `Exampleadder()` run by `go test`?
- `go test` only recognizes example functions where `Example` is followed by an **uppercase letter**, an **underscore** (`_`), or nothing (`Example()`, `ExampleAdder()`, `Example_adder()`).
- Lowercase `Exampleadder` is ignored as a regular helper function. Exported examples (`ExampleAdder`) should reference exported identifiers (`Adder`).

### Why did `go test` say `[no test files]` for `test_sum.go`?
- Go only treats files **ending in `_test.go`** as test files (`sum_test.go`, not `test_sum.go`).

### Why `package tasktracker` instead of `package task_tracker`?
- Go's convention favors short, lowercase, single-word package names with **no underscores or hyphens**.
- Package names don't have to match the folder name (though matching them keeps imports clean).

### How do local package imports work?
- Import path = `<module-name-in-go.mod>/<subfolder>`, e.g. `"example.com/injection"` or `"tasktracker"`.
- A directory cannot mix two package names (e.g. `package main` and `package poker` in the same folder).

### Why does `cmd/<name>/main.go` need `package main`, and how does `go install` name the binary?
- Only `package main` with `func main()` can compile into an executable (`go run`, `go build`, `go install`). Any other package name is treated as a library.
- `go install ./cmd/<folder>` names the binary after the **folder name** (e.g. `cmd/github-activity` → `github-activity.exe`) and places it in `<GOPATH>/bin` so you can run it from anywhere without `./` or `.exe`.

### How does `t.Helper()` work?
- `t.Helper()` tells `go test` to **skip** the helper function's line number and report the **caller's line** in the test when `t.Errorf`/`t.Fatalf` fails.
- It only has an effect when the assertion (`t.Errorf`/`t.Fatalf`) is **inside** the helper function.

### What makes a good Go unit test?
- Isolate state per subtest (`t.Run`) with a fresh store/struct so tests don't depend on order.
- Test both **happy paths** and **error/edge cases** (missing IDs, deleting twice, 404s).
- Use real assertions (`t.Errorf` / `t.Fatalf`) instead of `fmt.Print` so failing tests actually fail.

### `t.Errorf` vs `t.Fatalf`
- **`t.Errorf`:** Marks the test failed, logs the message, and **keeps running** the rest of the test (good for checking multiple fields/values).
- **`t.Fatalf`:** Marks the test failed, logs the message, and **stops the current test immediately** (use when continuing would panic or be meaningless, e.g. `err != nil` or `len(events) != 1` before indexing `events[0]`).

---

## 2. Pointers, Structs, Functions & Interfaces

### Can you declare a named function inside another function?
- No (`func checkArea(...)` inside `TestShape` fails). Assign an anonymous function to a variable instead: `checkArea := func(s Shape) float64 { ... }`.
- Calling a constructor function uses `()`, not `{}`: `NewPlayerServer(&store)`, not `NewPlayerServer{&store}` (`{}` is only for struct/slice/map literals).

### `*` vs `&` — types vs expressions
- **`*Type`** (in a type/signature): *"pointer to `Type`"* (e.g. `func Greet(w *bytes.Buffer)`).
- **`&x`** (in an expression): *"get a pointer (address) to `x`"* (e.g. `Greet(&buffer)` passes a `*bytes.Buffer`).
- **`*p`** (in an expression): *"dereference pointer `p`"* (get the value it points to; fails if `p` isn't a pointer).
- If a variable is **already** a pointer (like `os.Stdout` or `task` from `GetTaskByID`), pass it directly without `&` or `*`.

### Struct pointer auto-dereferencing
- Accessing a field on a struct pointer (`ts.tasks` or `task.Description`) **automatically dereferences** the pointer (`(*ts).tasks`).
- Writing `*ts.tasks` or `*task.Description` tries to dereference the field itself and will not compile.

### Value receiver vs Pointer receiver
- Receivers are copied by value unless you use `*`.
- Use a **pointer receiver** `(ts *TaskStore)` whenever a method mutates the struct (e.g. `ts.tasks = append(ts.tasks, task)`). Without `*`, only the copy is modified and discarded.

### `for _, v := range slice` copy trap
- `v` in `for _, v := range ts.tasks` is a **copy** of each element—returning `&v` points to the copy, so mutating it won't update `ts.tasks`.
- To modify or return a pointer to the actual element in the slice, loop by index:
  ```go
  for i := range ts.tasks {
      if ts.tasks[i].Id == id {
          return &ts.tasks[i], nil
      }
  }
  ```
- Return `nil` (not `&Task{}`) as the zero value for a `*Task` pointer on error.

### Returning `Task` by value vs `*Task` pointer
- For small data structs stored in `[]Task`, returning `Task` by value from `CreateTask` avoids returning a pointer to a copy separate from the slice, and keeps mutations controlled inside store methods.
- Ignoring a function's return value in Go is valid (`CreateTask(&store, "...")`), unlike declaring an unused variable.

### Interfaces & Implicit Implementation
- Structs can hold interface fields (`store PlayerStore`) for dependency injection (common in OOP, not Go-only).
- Go's difference is **implicit satisfaction**—no `implements` keyword. Any type implementing the interface's methods automatically satisfies it.
- **Pointer receivers matter:** If `GetPlayerScore` has receiver `(s *StubPlayerStore)`, then `*StubPlayerStore` (`&store`) satisfies `PlayerStore`, while a plain value `StubPlayerStore` does not.
- **Never use `*io.Writer`:** Interfaces already hold concrete pointers internally (`&buffer` or `os.Stdout` both fit inside `io.Writer`).

### Struct Embedding vs Named Fields
- **Embedded (no field name):**
  ```go
  type PlayerServer struct {
      store PlayerStore
      http.Handler
  }
  ```
  Promotes `ServeHTTP` onto `PlayerServer` automatically and gives the field the implicit name `Handler` (`p.Handler = router`).
- **Named field (`ht http.Handler`):** Does **not** promote methods, and `p.ht` is an interface value (not the `http` package—`http.NewServeMux()` is a package function, not a method on `http.Handler`).
- **Interface embedding:** `type ReadSeeker interface { Reader; Seeker }` combines methods from both interfaces, so any `io.ReadSeeker` also satisfies `io.Reader` and `io.Seeker`.

---

## 3. Slices, Maps & Error Handling

### Slice literals & printing
- Slice literals always require the type: `num = []int{1, 2}` (bare `{1, 2}` is invalid).
- Use `%v` (not `%q`) to print int slices (`%q` formats ints as Unicode characters). Use `"\n"` (backslash) or `fmt.Println()` for newlines.

### Deleting from a slice (`slices.Delete` / `append`)
- `slices.Delete(ts.tasks, i, i+1)` or `append(ts.tasks[:i], ts.tasks[i+1:]...)` shifts elements **in place** in the same backing array—it does **not** allocate a new full copy. `slices.Delete` also zeros the vacated tail slot for GC.

### Maps: declaration, zero values & `[]Task` vs `map[int]Task`
- Declare with `make(map[K]V)` or literal `map[K]V{}`. A `var m map[K]V` is `nil`—reading is safe, writing **panics**.
- Reading a missing key returns the **zero value** (`0` for `int`). Use `val, ok := m[k]` to check existence.
- **Why `[]Task` beats `map[int]Task` for a JSON CLI task list:**
  1. Marshals directly as a JSON array `[{...}]` instead of an object `{"1": {...}}` with duplicated IDs.
  2. Preserves order for `list` without sorting keys.
  3. Works with zero-value structs and allows direct field edits (`ts.tasks[i].Status = ...`; map values aren't addressable so `m[id].Status = ...` won't compile).

### Lookup return signatures & error handling
- Prefer `(T, error)` when callers need a descriptive error message (`fmt.Errorf("task %d not found", id)`), or `(T, bool)` for simple existence checks.
- **`os.ErrNotExist`:** Sentinel error for missing files. Always check with **`errors.Is(err, os.ErrNotExist)`** (not `==`), because `os.ReadFile` wraps it in `*os.PathError`.
- **Don't mutate state before checking errors:** In `Load()`, only reset `ts.tasks = []Task{}` inside the valid empty/missing-file branches so a failed read or corrupted JSON leaves `ts.tasks` untouched.

---

## 4. Files, I/O & JSON

### What does `tape` do?
- A tiny `io.Writer` wrapper around `*os.File` that calls `Truncate(0)` and `Seek(0, io.SeekStart)` before `Write(p)`, so every write cleanly overwrites the file from the beginning without leaving trailing bytes.

### Why doesn't `Load()` + `Save()` duplicate data?
- `json.Unmarshal(data, &ts.tasks)` **replaces** the slice rather than appending.
- `os.WriteFile(path, data, 0644)` **truncates and overwrites** the file rather than appending.

### `Marshal`/`Unmarshal` vs `NewEncoder`/`NewDecoder`
| Direction | `[]byte` in memory | Stream (`io.Reader` / `io.Writer`) |
|---|---|---|
| **JSON → Go struct** | `json.Unmarshal(data, &v)` | `json.NewDecoder(r).Decode(&v)` |
| **Go struct → JSON** | `json.MarshalIndent(v, "", "  ")` | `json.NewEncoder(w).Encode(v)` |

### Common Go JSON gotchas
- **Unexported (lowercase) struct fields are ignored** by `encoding/json`. Export fields and use `` `json:"camelCase"` `` tags.
- **`nil` slice encodes as `null`**, while `[]Task{}` encodes as `[]`.
- **`json.MarshalIndent(body, ...)` on `[]byte` encodes as Base64!** To pretty-print raw JSON bytes, use `json.Indent(&buf, body, "", "  ")`.
- **Match exact JSON types:** e.g. in GitHub's Events API, top-level `event.id` is a `string`, while `actor.id` and `repo.id` are `int`.

---

## 5. HTTP Servers, Clients, Testing & CLIs

### Server side vs Client side
```text
Client: client.Do(req)       ──(HTTP request)──►   Server: ServeHTTP(w, req)
Client: gets *http.Response  ◄──(HTTP response)──  Server: writes to w
```
- **Server (`http.Handler` / `ServeHTTP`):** Receives `r *http.Request` and **builds/writes** the response into `w http.ResponseWriter`. `http.ListenAndServe(":5000", server)` listens on port 5000 and calls `server.ServeHTTP` for every incoming request.
- **Build routes once:** Construct `http.NewServeMux()` in a constructor (`NewPlayerServer`), not inside `ServeHTTP`, so routes aren't re-registered on every request.
- **Client (`http.Client`):** Only needed when calling an external API (like GitHub). Your data structs (like `Event`) do **not** implement `http.Handler`.

### `http.Get` vs `http.NewRequest` + `http.Client.Do`
- `http.Get(url)` builds and immediately sends a GET using `http.DefaultClient` (no timeout, no custom headers).
- `http.NewRequest(http.MethodGet, url, nil)` only builds `*http.Request` in memory—lets you set headers (`User-Agent`) and send via `&http.Client{Timeout: 10 * time.Second}.Do(req)` (recommended for real apps).
- Always put **`defer resp.Body.Close()`** immediately after `if err != nil` (before any `resp.StatusCode` early returns), and always check `resp.StatusCode` (`http.Get` / `client.Do` do **not** return an error for 404/500).

### Testing HTTP: `httptest.NewServer`, `client.Do(req)`, `ServeHTTP`, Request vs Response

#### 1. Client Flow (`httptest.NewServer` + `client.Do`) — Real Local Port
```text
1. Test starts fake server:    ts := httptest.NewServer(handler)  // listens on ts.URL (e.g. http://127.0.0.1:54321)
                               defer ts.Close()                   // ServeHTTP has NOT run yet

2. Your client builds req:     req, _ := http.NewRequest(http.MethodGet, ts.URL+"/users/Souheil007/events", nil)
3. Your client sends req:      resp, err := client.Do(req)        // sends HTTP request to ts.URL
                                  │
                                  ▼  (httptest.NewServer implicitly calls handler.ServeHTTP(w, r))
4. Server runs ServeHTTP:      func(w http.ResponseWriter, r *http.Request) {
                                   // r = incoming request (r.URL.Path == "/users/Souheil007/events")
                                   w.WriteHeader(http.StatusOK)   // server BUILDS status
                                   fmt.Fprint(w, `[...]`)         // server BUILDS response body
                               }
                                  │
                                  ▼
5. Client reads response:      defer resp.Body.Close()
                               json.NewDecoder(resp.Body).Decode(&events)
```

#### 2. Server Flow (`ServeHTTP` + `httptest.NewRecorder`) — In-Memory, No Port
```text
1. Test builds fake req:       req, _ := http.NewRequest(http.MethodGet, "/players/Pepper", nil)
2. Test creates recorder:      rec := httptest.NewRecorder()      // acts as http.ResponseWriter (w)
3. Test calls ServeHTTP:       server.ServeHTTP(rec, req)         // normal Go call — NO network, NO client.Do
                                  │  (server reads req and writes status + body into rec)
                                  ▼
4. Test asserts on recorder:   rec.Code == http.StatusOK && rec.Body.String() == "20"
```

#### Who Builds What?
| Scenario | Who builds the **Request**? | Who builds the **Response**? | How `ServeHTTP` runs |
|---|---|---|---|
| **Testing a server** (e.g. `PlayerServer`) | Test (`http.NewRequest`) | **Your `ServeHTTP`** (`w.WriteHeader` + `fmt.Fprint(w, ...)`) | Called **explicitly** with `httptest.NewRecorder()` (no port, no `client.Do`) |
| **Testing a client** (e.g. `FetchEvents`) | **Your client** (`http.NewRequest` + `client.Do(req)`) | Real API (GitHub) — or **your fake handler** in `httptest.NewServer` | Called **implicitly** by `httptest.NewServer` when `client.Do` hits `ts.URL` |

### Idiomatic CLI `main()` pattern
```go
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
```
- `os.Args[1:]` drops the program name (`os.Args[0]`).
- Delegating to `run(...) error` keeps error handling clean (since `main()` can't return an `error`), writes errors to `os.Stderr`, and exits with status `1` on failure.
