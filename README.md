# Assignment 1. Library loans in Go

- Name: Khilolakhon Mirzabekova
- Group: SE-2519
- Repository: https://github.com/mirzxida/ass1-AP

## How to run

Open a terminal in the folder with `go.mod` (Go 1.26 or later):

    go run .
    go test ./...

## Why a slice and a map

The slice `books` keeps the books in the order they were added.
The map `index` stores `book ID -> position in the slice`, so a book is found
by its ID without checking every element. A Go map has no fixed iteration
order, so it cannot be used to list books in arrival order.

## How a missing ID is recognised

`position, exists := c.index[id]`

A missing key gives `position = 0` and `exists = false`. Position 0 is also a
real position (the first book), so the code checks `exists`, not `position`.

## Deferred calls

`main` defers `fmt.Println("CLOSED")` first and `printSummary(&c)` second.
Deferred calls run in last-in, first-out order, so the summary is printed
before `CLOSED`.

The arguments are evaluated when the `defer` line runs. The argument of
`printSummary` is a pointer to the catalog. The function body runs only when
`main` returns, so it reads the final books through that pointer.

## Two additional checks

| # | Starting state | Request | Expected | Actual state afterwards |
|---|----------------|---------|----------|-------------------------|
| 1 | Book 5 "Emma" was borrowed for 10 days and returned once (LoanDays 0) | `Return(5)` | `AVAILABLE` | Returned `AVAILABLE`, LoanDays is still 0 |
| 2 | Book 5 "Emma" is on loan, LoanDays 10 | `Borrow(5, 31)` | `INVALID_DAYS` | Returned `INVALID_DAYS`, LoanDays is still 10 |

## Sources and AI assistance

Sources: the assignment brief and the starter project.

I used generative AI (Claude, by Anthropic). It wrote the whole implementation
in `catalog/catalog.go` and `main.go` and drafted this README, including the two
checks above. The AI verified the result by running `go test ./...`, `go run .`
(compared with `expected.txt`) and the two checks. I have not rewritten the code
myself.
