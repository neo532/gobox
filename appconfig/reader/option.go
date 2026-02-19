package reader

import (
	"context"

	ac "github.com/neo532/gobox/appconfig"
)

type Option func(*Reader)

func WithDeviceVersion(fn func(c context.Context) (device ac.Device, ver ac.Version)) Option {
	return func(ac *Reader) {
		ac.getDeviceVersion = fn
	}
}

func WithTime(fn func(c context.Context) (t int64)) Option {
	return func(ac *Reader) {
		ac.getTime = fn
	}
}

func WithTransform(ct ac.ContentType, fn func(context.Context, *ac.Value) *ac.Value) Option {
	return func(ac *Reader) {
		ac.transforms[ct] = fn
	}
}

func WithSeed(st ac.SeedType, fn func(context.Context) string) Option {
	return func(ac *Reader) {
		ac.seeds[st] = fn
	}
}
