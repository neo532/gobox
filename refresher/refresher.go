package refresher

import (
	"context"
	"runtime/debug"
	"sync"
	"time"

	"github.com/neo532/gobox/types"
	"github.com/neo532/gokit/errorx"
	"github.com/neo532/gokit/logger"
)

type IContent[V any] interface {
	GetByVersion(c context.Context, version types.DataVersion, namespace types.Namespace) (ds map[string]V, maxVersion types.DataVersion, err error)
}

type IObject interface {
	InjectData(data *sync.Map)
}

type Refresher[V any] struct {
	data        *sync.Map
	dataVersion types.DataVersion
	content     IContent[V]

	config *config
}

func New[V any](content IContent[V], object IObject, opts ...Option) (rf *Refresher[V]) {
	rf = &Refresher[V]{
		data:        new(sync.Map),
		dataVersion: 0,
		content:     content,
		config: &config{
			refreshDuration: 10 * time.Second,
			logger:          logger.NewDefaultILogger(),
		},
	}
	for _, o := range opts {
		o(rf.config)
	}
	object.InjectData(rf.data)
	return
}

func (rf *Refresher[V]) refresh(c context.Context) (err error) {

	var ds map[string]V
	if ds, rf.dataVersion, err = rf.content.GetByVersion(c, rf.dataVersion, rf.config.namespace); err != nil {
		err = errorx.Wrapf(err, "namespace:%s,dataVersion:%d", rf.config.namespace, rf.dataVersion)
		return
	}

	for k, v := range ds {
		rf.data.Store(k, v)
	}
	return
}

func (rf *Refresher[V]) RefreshAuto(c context.Context) (err error) {

	if err = rf.refresh(c); err != nil {
		err = errorx.Wrap(err)
		return
	}

	go func() {
		timer := time.NewTicker(rf.config.refreshDuration)
		defer func() {
			if r := recover(); r != nil {
				rf.config.logger.Error(c, "refresher.RefreshAuto panic,[%+v][%s]", r, string(debug.Stack()))
			}
			timer.Stop()
		}()

		for {
			select {
			case <-timer.C:
				if err = rf.refresh(c); err != nil {
					rf.config.logger.Error(c, "refresher.RefreshAuto has err[%v]", err)
					return
				}
			case <-c.Done():
				return
			}
		}

	}()
	return
}
