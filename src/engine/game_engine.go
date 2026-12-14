package engine

import (
	"tap/src/config"
)

type Engine struct {
	actions  chan func()
	base_cfg config.Config
}

func (e *Engine) run() {
	ch := e.actions
	for fn := range ch {
		fn()
	}
}

func NewEngine(cfg config.Config) *Engine {
	e := &Engine{
		actions:  make(chan func(), 64),
		base_cfg: cfg,
	}
	go e.run()
	return e
}
