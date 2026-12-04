package handler

import (
	"context"

	"github.com/vlatan/vidra/internal/avatar"
	"github.com/vlatan/vidra/internal/config"
	"github.com/vlatan/vidra/internal/domains/post"
	"github.com/vlatan/vidra/internal/domains/user"
	"github.com/vlatan/vidra/internal/drivers/store"
	"github.com/vlatan/vidra/internal/tmpl"
)

type favoriter interface {
	Favorites(context.Context, int, string) (post.Posts, error)
}

type Service struct {
	cfg     *config.Config
	user    *user.Repository
	post    favoriter
	avatar  *avatar.Service
	session *store.Service
	tmpl    *tmpl.Service
}

type tmplData struct {
	Title string
	tmpl.PaginationInfo
	user.Users
	post.Posts
	tmpl.Base
}

func New(
	cfg *config.Config,
	user *user.Repository,
	post favoriter,
	avatar *avatar.Service,
	store *store.Service,
	tmpl *tmpl.Service,
) *Service {
	return &Service{
		cfg:     cfg,
		user:    user,
		post:    post,
		avatar:  avatar,
		session: store,
		tmpl:    tmpl,
	}
}
