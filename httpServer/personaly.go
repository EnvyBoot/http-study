package httpserver

import (
	"fmt"
	"net/http"
)

func HTTPWriter(w http.ResponseWriter, r *http.Request, statusCode int, b []byte) error {
	w.WriteHeader(statusCode)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response", err)
		return err
	}

	return nil
}
