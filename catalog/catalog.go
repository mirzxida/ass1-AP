package catalog

// Book is one book in the library.
// LoanDays = 0 means the book is available.
type Book struct {
	ID       int
	Title    string
	LoanDays int
}

// Finder is any type that has a Lookup method.
type Finder interface {
	Lookup(id int) (Book, bool)
}

// Catalog stores all books.
type Catalog struct {
	books []Book      // books in arrival order
	index map[int]int // book ID -> position in the books slice
}

// Add adds a new available book.
func (c *Catalog) Add(id int, title string) bool {
	if id < 0 || title == "" {
		return false
	}

	_, exists := c.index[id]
	if exists {
		return false
	}

	// A new Catalog has a nil map, so we create it before writing.
	if c.index == nil {
		c.index = make(map[int]int)
	}

	// The new book will be at position len(c.books).
	c.index[id] = len(c.books)
	c.books = append(c.books, Book{ID: id, Title: title})
	return true
}

// Lookup finds a book by its ID.
func (c *Catalog) Lookup(id int) (Book, bool) {
	position, exists := c.index[id]
	if !exists {
		return Book{}, false
	}
	return c.books[position], true
}

// Books returns a copy of all books.
func (c *Catalog) Books() []Book {
	result := make([]Book, len(c.books))
	copy(result, c.books)
	return result
}

// ValidPeriod checks that the loan period is from 1 to 30 days.
func ValidPeriod(days int) bool {
	return days >= 1 && days <= 30
}

// Borrow records a loan.
func (c *Catalog) Borrow(id, days int) string {
	position, exists := c.index[id]
	if !exists {
		return "MISSING"
	}
	if !ValidPeriod(days) {
		return "INVALID_DAYS"
	}
	if c.books[position].LoanDays != 0 {
		return "ON_LOAN"
	}

	c.books[position].LoanDays = days
	return "OK"
}

// Return makes a borrowed book available again.
func (c *Catalog) Return(id int) string {
	position, exists := c.index[id]
	if !exists {
		return "MISSING"
	}
	if c.books[position].LoanDays == 0 {
		return "AVAILABLE"
	}

	c.books[position].LoanDays = 0
	return "OK"
}
