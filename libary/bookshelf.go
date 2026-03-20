package libary

import (
	"sync"
)

type Bookshelf struct {
	books map[string]Book
	mtx   sync.RWMutex
}

func NewBookshelf() *Bookshelf {
	return &Bookshelf{
		books: make(map[string]Book),
	}
}

func (b *Bookshelf) AddBook(book Book) error {
	b.mtx.Lock()
	defer b.mtx.Unlock()
	if _, ok := b.books[book.Title]; ok {
		return ErrBookAlreadyExists
	}

	b.books[book.Title] = book

	return nil
}

func (b *Bookshelf) GetBook(title string) (Book, error) {
	b.mtx.RLock()
	defer b.mtx.RUnlock()

	book, ok := b.books[title]
	if !ok {
		return Book{}, ErrBookNotFound
	}

	return book, nil
}

func (b *Bookshelf) GetAllBooks() map[string]Book {
	b.mtx.RLock()
	defer b.mtx.RUnlock()

	tmp := make(map[string]Book, len(b.books))

	for k, v := range b.books {
		tmp[k] = v
	}

	return tmp
}

func (b *Bookshelf) GetAllBooksFilters(author string, completed *bool) map[string]Book {
	result := make(map[string]Book)

	for k, v := range b.books {
		if author != "" && v.Author != author {
			continue
		}

		if completed != nil && v.IsComplited != *completed {
			continue
		}

		result[k] = v
	}

	return result
}

func (b *Bookshelf) ComplitedBook(title string) error {
	b.mtx.Lock()
	defer b.mtx.Unlock()

	book, ok := b.books[title]
	if !ok {
		return ErrBookNotFound
	}

	book.Complited()

	b.books[title] = book

	return nil
}

func (b *Bookshelf) DeleteBook(title string) error {
	b.mtx.Lock()
	defer b.mtx.Unlock()

	if _, ok := b.books[title]; !ok {
		return ErrBookNotFound
	}

	delete(b.books, title)

	return nil
}
