package httpserver

import (
	"errors"
	"net/http"
	"study/libary"
	"time"
)

func errHTTPDecodeAndValidate(err error, w http.ResponseWriter) {
	errDTO := ErrorDTO{
		Message: err.Error(),
		Time:    time.Now(),
	}

	http.Error(w, errDTO.ToString(), http.StatusBadRequest)
}

func errHTTPConflict(err error, w http.ResponseWriter) {
	errDTO := ErrorDTO{
		Message: err.Error(),
		Time:    time.Now(),
	}
	if errors.Is(err, libary.ErrBookAlreadyExists) {
		http.Error(w, errDTO.ToString(), http.StatusConflict)
	} else {
		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
	}
}

func errHTTPNotFound(err error, w http.ResponseWriter) {
	errDTO := ErrorDTO{
		Message: err.Error(),
		Time:    time.Now(),
	}
	if errors.Is(err, libary.ErrBookNotFound) {
		http.Error(w, errDTO.ToString(), http.StatusNotFound)
	} else {
		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
	}
}
