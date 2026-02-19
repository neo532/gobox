package reader

import (
	"context"

	ac "github.com/neo532/gobox/appconfig"
	"github.com/neo532/gokit/database"
	"github.com/neo532/gokit/errorx"
)

type Readers struct {
	production  *Reader
	shadow      *Reader
	benchmarker database.Benchmarker
}

type ReadersOpt func(*Readers)

func WithBenchmarker(fn database.Benchmarker) ReadersOpt {
	return func(o *Readers) {
		o.benchmarker = fn
	}
}

func WithProduction(ac *Reader) ReadersOpt {
	return func(o *Readers) {
		o.production = ac
	}
}

func WithShadow(ac *Reader) ReadersOpt {
	return func(o *Readers) {
		o.shadow = ac
	}
}

func News(opts ...ReadersOpt) (err error, acs *Readers) {
	acs = &Readers{}
	for _, opt := range opts {
		opt(acs)
	}
	if acs.production == nil {
		err = errorx.New("Empty production")
		return
	}
	return
}

func (acs *Readers) Get(c context.Context, key string) (content *ac.Content, err error) {
	if acs.benchmarker.Judge(c) {
		return acs.shadow.Get(c, key)
	}
	return acs.production.Get(c, key)
}
