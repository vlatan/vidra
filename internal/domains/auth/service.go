package auth

import (
	"context"

	"github.com/vlatan/vidra/internal/avatar"
	"github.com/vlatan/vidra/internal/config"
	"github.com/vlatan/vidra/internal/domains/user"
	"github.com/vlatan/vidra/internal/drivers/store"
	"github.com/vlatan/vidra/internal/tmpl"
)

type upserter interface {
	Upsert(context.Context, *user.User) (int, error)
	Delete(context.Context, int) (int64, error)
}

type Service struct {
	cfg       *config.Config
	user      upserter
	avatar    *avatar.Service
	session   *store.Service
	tmpl      *tmpl.Service
	providers Providers
}

func New(
	cfg *config.Config,
	user upserter,
	avatar *avatar.Service,
	store *store.Service,
	tmpl *tmpl.Service,
) *Service {
	return &Service{
		cfg:       cfg,
		user:      user,
		avatar:    avatar,
		session:   store,
		tmpl:      tmpl,
		providers: NewProviders(cfg),
	}
}
