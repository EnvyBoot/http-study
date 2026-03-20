package libary

import "time"

type Book struct {
	Title         string
	Author        string
	Pages         int
	IsComplited   bool
	AddTime       time.Time
	ComplitedTime *time.Time
}

func NewBook(title string, author string, pages int) Book {
	return Book{
		Title:         title,
		Author:        author,
		Pages:         pages,
		IsComplited:   false,
		AddTime:       time.Now(),
		ComplitedTime: nil,
	}
}

func (b *Book) Complited() {
	completedTime := time.Now()

	b.IsComplited = true
	b.ComplitedTime = &completedTime
}
