package main

import (
	"fmt"
	"net/http"
	"runtime/debug"
)

func (app *application) logError(r *http.Request, err error) {
	app.logger.Error(
		err.Error(),
		"method",
		r.Method,
		"uri",
		r.URL.RequestURI(),
	)
}

func (app *application) serverError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
	)

	if app.debugMode {
		trace := string(debug.Stack())
		app.logger.Error(
			err.Error(),
			"method", method,
			"uri", uri,
			"trace", trace,
		)
		http.Error(
			w,
			fmt.Sprintf("Error: %v\n\n%s", err, trace),
			http.StatusInternalServerError,
		)
		return
	}

	app.logger.Error(err.Error(), "method", method, "uri", uri)
	http.Error(
		w,
		http.StatusText(http.StatusInternalServerError),
		http.StatusInternalServerError,
	)
}
