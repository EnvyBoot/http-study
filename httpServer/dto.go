package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
)

type CompletedBookDTO struct {
	Completed bool
}

type BookDTO struct {
	Title  string
	Author string
	Pages  int
}

func (b *BookDTO) ValidateForCreate() error {
	if b.Title == "" {
		return errors.New("title is empty")
	}

	if b.Author == "" {
		return errors.New("author if empty")
	}

	if b.Pages <= 0 {
		return errors.New("pages is required")
	}

	return nil
}

type ErrorDTO struct {
	Message string
	Time    time.Time
}

func (e *ErrorDTO) ToString() string {
	b, err := json.MarshalIndent(e, "", "    ")
	if err != nil {
		panic(err)
	}

	return string(b)
}

type FilterDTO struct {
	Author    string
	Completed *bool
}

func (f *FilterDTO) parseFilterDto(r *http.Request) FilterDTO {
	query := r.URL.Query()
	filters := FilterDTO{}

	filters.Author = query.Get("author")
	if completedStr := query.Get("completed"); completedStr != "" {
		completed, err := strconv.ParseBool(completedStr)
		if err == nil {
			filters.Completed = &completed
		}
	}

	return filters
}
