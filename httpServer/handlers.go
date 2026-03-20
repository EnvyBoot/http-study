package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"
	"study/libary"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	bookshelf *libary.Bookshelf
}

func NewHTTPHandlers(bookshelf *libary.Bookshelf) *HTTPHandlers {
	return &HTTPHandlers{
		bookshelf: bookshelf,
	}
}

/*
pattern: /books
method: Post
info: JSON in HTTP request body

succeed:
	- status code : 	201 Created
	- response body:	JSON represent created task

failed:
	- status code :		400, 409, 500 ...
	- response body:	JSON with error + time
*/

func (h *HTTPHandlers) HandlerAddBook(w http.ResponseWriter, r *http.Request) {
	var bookDTO BookDTO
	if err := json.NewDecoder(r.Body).Decode(&bookDTO); err != nil {
		errHTTPDecodeAndValidate(err, w)
		return
	}

	if err := bookDTO.ValidateForCreate(); err != nil {
		errHTTPDecodeAndValidate(err, w)
		return
	}

	book := libary.NewBook(bookDTO.Title, bookDTO.Author, bookDTO.Pages)

	if err := h.bookshelf.AddBook(book); err != nil {
		errHTTPConflict(err, w)
		return
	}

	b, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		panic(err)
	}

	if err := HTTPWriter(w, r, http.StatusCreated, b); err != nil {
		return
	}
}

/*
pattern: /books
method: PATCH
info: pattern + JSON in request body

succeed:
	- status code:		200 OK
	- response body:	JSON represented found task
failed:
	- statys code: 		400,500...
	- response body:	JSON with error + time
*/

func (h *HTTPHandlers) HandlerCompletedBook(w http.ResponseWriter, r *http.Request) {
	var completedBookDTO CompletedBookDTO
	if err := json.NewDecoder(r.Body).Decode(&completedBookDTO); err != nil {
		errHTTPDecodeAndValidate(err, w)
		return
	}

	title := mux.Vars(r)["title"]

	if completedBookDTO.Completed {
		if err := h.bookshelf.ComplitedBook(title); err != nil {
			errHTTPNotFound(err, w)
			return
		}
	}
}

/*
pattern: /books/{title}
method: GET
info: pattern

succeed:
	- status code:		200 OK
	- response body:	JSON represented found task
failed:
	- status code: 		400, 404, 500...const
	- response body:	JSON with error + time
*/

func (h *HTTPHandlers) HandlerGetBook(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]
	book, err := h.bookshelf.GetBook(title)
	if err != nil {
		errHTTPNotFound(err, w)
		return
	}

	b, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		panic(err)
	}

	if err := HTTPWriter(w, r, http.StatusOK, b); err != nil {
		return
	}
}

/*
pattern: /books
method: GET
info:	?Query params?

succeed:
	- status code:		200 OK
	- response body:	JSON represented found tasks
failed:
	- status code:		400,500...
	- response body:	JSON with error + time
*/

func (h *HTTPHandlers) HandlerGetAllBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filters := FilterDTO{}

	filters.Author = query.Get("author")
	if completedStr := query.Get("completed"); completedStr != "" {
		completed, err := strconv.ParseBool(completedStr)
		if err == nil {
			filters.Completed = &completed
		}
	}

	books := make(map[string]libary.Book)

	if filters.Author != "" || filters.Completed != nil {
		books = h.bookshelf.GetAllBooksFilters(filters.Author, filters.Completed)
	} else {
		books = h.bookshelf.GetAllBooks()
	}

	b, err := json.MarshalIndent(books, "", "    ")
	if err != nil {
		panic(err)
	}

	if err := HTTPWriter(w, r, http.StatusOK, b); err != nil {
		return
	}

}

/*
pattern: /tasks/{title}
method: DELETE
info:	pattern

succeed:
	- status code:		204 No content
	- response body:	-
failed:
	- status code:		400,404,500...
	- response body:	JSON with error + time
*/

func (h *HTTPHandlers) HandlerDeleteBook(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]
	if err := h.bookshelf.DeleteBook(title); err != nil {
		errHTTPNotFound(err, w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
