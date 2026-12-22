package main

import (
	"fmt"

	"example.com/assignment1/catalog"
)

// describe returns one line about a book. It uses only the Finder interface.
func describe(f catalog.Finder, id int) string {
	book, found := f.Lookup(id)
	if !found {
		return fmt.Sprintf("%d MISSING", id)
	}
	if book.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", book.ID, book.Title)
	}
	return fmt.Sprintf("%d %s LOAN %d", book.ID, book.Title, book.LoanDays)
}

// printSummary counts the books by status and prints the totals.
func printSummary(c *catalog.Catalog) {
	books := c.Books()
	available := 0
	onLoan := 0

	for _, book := range books {
		if book.LoanDays == 0 {
			available++
		} else {
			onLoan++
		}
	}

	fmt.Println("TOTAL", len(books), "AVAILABLE", available, "ON_LOAN", onLoan)
}

// add adds a book and prints the result.
func add(c *catalog.Catalog, id int, title string) {
	ok := c.Add(id, title)
	fmt.Println("ADD", id, ok)
}

func main() {
	var c catalog.Catalog

	// Deferred calls run in reverse order:
	// printSummary runs first, CLOSED is printed last.
	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	add(&c, 42, "Dune")
	add(&c, 7, "Solaris")
	add(&c, 42, "Other")
	add(&c, 0, "Dune")

	requests := []struct {
		id   int
		days int
	}{
		{42, 14},
		{42, 7},
		{7, 0},
		{99, 10},
		{7, 30},
	}

	for _, r := range requests {
		result := c.Borrow(r.id, r.days)
		fmt.Println("BORROW", r.id, r.days, result)
	}

	fmt.Println("RETURN", 42, c.Return(42))

	for _, book := range c.Books() {
		fmt.Println(describe(&c, book.ID))
	}
	fmt.Println(describe(&c, 99))
}
