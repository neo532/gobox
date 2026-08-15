package levelcache

import (
	"context"

	"github.com/neo532/gokit/errorx"
)

type IData[K comparable, V any] interface {
	Get(c context.Context, keys ...K) (rs map[K]V, err error)
	Set(c context.Context, kvs map[K]V) (err error)
	Clean(c context.Context, keys ...K) (err error)
}

type Option[K comparable, V any] func(*PackageData[K, V])

func WithSet[K comparable, V any](set func(context.Context, map[K]V) error) Option[K, V] {
	return func(pkg *PackageData[K, V]) {
		pkg.set = set
	}
}
func WithClean[K comparable, V any](clean func(context.Context, ...K) error) Option[K, V] {
	return func(pkg *PackageData[K, V]) {
		pkg.clean = clean
	}
}

type PackageData[K comparable, V any] struct {
	get   func(context.Context, ...K) (map[K]V, error)
	set   func(context.Context, map[K]V) error
	clean func(context.Context, ...K) error
}

func NewPackageData[K comparable, V any](
	get func(context.Context, ...K) (map[K]V, error),
	opts ...Option[K, V],
) (pkg *PackageData[K, V]) {
	pkg = &PackageData[K, V]{
		get: get,
	}
	for _, o := range opts {
		o(pkg)
	}
	return
}

func (pd *PackageData[K, V]) Get(c context.Context, keys ...K) (rs map[K]V, err error) {
	if pd.get == nil {
		err = errorx.New("get function not configured")
		return
	}
	return pd.get(c, keys...)
}

func (pd *PackageData[K, V]) Set(c context.Context, kvs map[K]V) (err error) {
	if pd.set == nil {
		return
	}
	return pd.set(c, kvs)
}

func (pd *PackageData[K, V]) Clean(c context.Context, keys ...K) (err error) {
	if pd.clean == nil {
		return
	}
	return pd.clean(c, keys...)
}
