package refresher

import (
	"time"

	"github.com/neo532/gobox/types"
	"github.com/neo532/gokit/logger"
)

type config struct {
	namespace       types.Namespace
	refreshDuration time.Duration
	logger          logger.ILogger
}

type Option func(*config)

func WithNamespace(ns types.Namespace) Option {
	return func(r *config) {
		r.namespace = ns
	}
}
func WithRefreshDuration(d time.Duration) Option {
	return func(r *config) {
		r.refreshDuration = d
	}
}
func WithLogger(l logger.ILogger) Option {
	return func(r *config) {
		r.logger = l
	}
}
