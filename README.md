# Go in 1000 Seconds

Small Go programs, and an HTTP API that keeps flights in SQLite.

You need [Go 1.27.5](https://go.dev/dl/) or newer.

## The programs

| Folder | What it shows |
| --- | --- |
| `hello` | A first program |
| `variables` | Variables, constants and zero values |
| `types` | Integers, floats and strings |
| `functions` | Functions and errors |
| `structs` | Structs, methods and pointers |
| `collections` | Slices, maps and loops |
| `boarding` | `switch` and a test |
| `generics` | A generic function |
| `goroutines` | Goroutines and channels |
| `board` | The HTTP API, with an interface and SQL |

Run any of them by its folder:

```bash
go run ./hello
```

## The API

Start the server:

```bash
go run ./board
```

Save a flight from a second terminal:

```bash
curl -X PUT localhost:8027/flights/GO127 -d '{"from":"Lagos","to":"Frankfurt","seats":186}'
```

Read it back:

```bash
curl localhost:8027/flights/GO127
```

The flights are kept in `flights.db`, so they survive a restart.

The API has no login.
Keep it on your own machine, or add one before you put it on a network.

## Tests

```bash
go test ./...
```
