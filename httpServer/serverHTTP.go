package httpserver

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewHTTPServer(httpHandler *HTTPHandlers) HTTPServer {
	return HTTPServer{
		httpHandlers: httpHandler,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()

	router.Path("/books").Methods("POST").HandlerFunc(s.httpHandlers.HandlerAddBook)
	router.Path("/books/{title}").Methods("PATCH").HandlerFunc(s.httpHandlers.HandlerCompletedBook)
	router.Path("/books/{title}").Methods("GET").HandlerFunc(s.httpHandlers.HandlerGetBook)
	router.Path("/books").Methods("GET").HandlerFunc(s.httpHandlers.HandlerGetAllBooks)
	router.Path("/books/{title}").Methods("DELETE").HandlerFunc(s.httpHandlers.HandlerDeleteBook)

	if err := http.ListenAndServe(":9091", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}

	return nil
}
