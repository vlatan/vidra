package handler

import (
	"github.com/vlatan/vidra/internal/avatar"
	"github.com/vlatan/vidra/internal/config"
	"github.com/vlatan/vidra/internal/domains/post"
	"github.com/vlatan/vidra/internal/drivers/rdb"
	"github.com/vlatan/vidra/internal/drivers/store"
	"github.com/vlatan/vidra/internal/integrations/gemini"
	"github.com/vlatan/vidra/internal/integrations/youtube"
	"github.com/vlatan/vidra/internal/tmpl"
)

type Service struct {
	cfg     *config.Config
	post    *post.Repository
	rdb     *rdb.Service
	session *store.Service
	avatar  *avatar.Service
	tmpl    *tmpl.Service
	yt      *youtube.Service
	gemini  *gemini.Service
}

type tmplData struct {
	Title       string
	CurrentPost *post.Post
	post.Posts
	tmpl.Base
	Form
}

func New(
	cfg *config.Config,
	post *post.Repository,
	rdb *rdb.Service,
	store *store.Service,
	avatar *avatar.Service,
	tmpl *tmpl.Service,
	yt *youtube.Service,
	gemini *gemini.Service,
) *Service {
	return &Service{
		cfg:     cfg,
		post:    post,
		rdb:     rdb,
		session: store,
		avatar:  avatar,
		tmpl:    tmpl,
		yt:      yt,
		gemini:  gemini,
	}
}
