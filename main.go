package main

import (
	"fmt"
	httpserver "study/httpServer"
	"study/libary"
)

func main() {

	bookshelf := libary.NewBookshelf()
	httpHandlers := httpserver.NewHTTPHandlers(bookshelf)
	httpServer := httpserver.NewHTTPServer(httpHandlers)

	if err := httpServer.StartServer(); err != nil {
		fmt.Println("failed to start HTTP server!")
	}
}
