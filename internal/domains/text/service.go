package text

import (
	"github.com/vlatan/vidra/internal/config"
	"github.com/vlatan/vidra/internal/tmpl"
)

type Service struct {
	textFiles textFiles
	tmpl      *tmpl.Service
}

func New(cfg *config.Config, tmpl *tmpl.Service) *Service {
	return &Service{
		textFiles: loadTextFiles(cfg),
		tmpl:      tmpl,
	}
}
