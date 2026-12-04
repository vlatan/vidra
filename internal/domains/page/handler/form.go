package handler

import "github.com/vlatan/vidra/internal/tmpl"

const pageForm = "page_form.html"

type Form struct {
	Legend  string
	Title   *tmpl.Group
	Content *tmpl.Group
	Error   string
}
