package main

import (
	"net/http"

	"ukiran.com/assurelab/ui/pages"
)

func (app *application) homePageHandler(
	w http.ResponseWriter, r *http.Request,
) {
	data := app.NewTemplateData(r)

	if err := pages.HomePage(data).Render(r.Context(), w); err != nil {
		app.serverError(w, r, err)
	}
}
