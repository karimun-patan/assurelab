package models

// TemplateData will be the data used while rendering the template
type TemplateData struct {
	CurrentYear     int
	User            User
	Form            any
	Flash           string
	IsAuthenticated bool
}
