package handler

import (
	"github.com/vlatan/vidra/internal/config"
	"github.com/vlatan/vidra/internal/domains/page"
	"github.com/vlatan/vidra/internal/drivers/database"
	"github.com/vlatan/vidra/internal/drivers/rdb"
	"github.com/vlatan/vidra/internal/drivers/store"
	"github.com/vlatan/vidra/internal/tmpl"
)

type Service struct {
	cfg     *config.Config
	page    *page.Repository
	rdb     *rdb.Service
	session *store.Service
	tmpl    *tmpl.Service
}

type tmplData struct {
	Title       string
	CurrentPage *page.Page
	tmpl.Base
	Form
}

func New(
	cfg *config.Config,
	db *database.Service,
	rdb *rdb.Service,
	store *store.Service,
	tmpl *tmpl.Service,
) *Service {
	return &Service{
		cfg:     cfg,
		page:    page.NewRepo(db),
		rdb:     rdb,
		session: store,
		tmpl:    tmpl,
	}
}
