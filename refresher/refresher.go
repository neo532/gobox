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

type IContent interface {
	GetByVersion(c context.Context, namespace types.Namespace, version types.DataVersion) (ds map[string]any, maxVersion types.DataVersion, err error)
}

type IObject interface {
	InjectData(data *sync.Map)
}

type Refresher struct {
	namespace       types.Namespace
	data            *sync.Map
	dataVersion     types.DataVersion
	refreshDuration time.Duration
	logger          logger.ILogger
	content         IContent
}

func New(namespace types.Namespace, content IContent, object IObject) (rf *Refresher) {
	rf = &Refresher{
		namespace:       namespace,
		data:            new(sync.Map),
		dataVersion:     0,
		refreshDuration: 10 * time.Second,
		logger:          logger.NewDefaultILogger(),
		content:         content,
	}
	object.InjectData(rf.data)
	return
}

func (rf *Refresher) refresh(c context.Context) (err error) {

	var ds map[string]any
	if ds, rf.dataVersion, err = rf.content.GetByVersion(c, rf.namespace, rf.dataVersion); err != nil {
		err = errorx.Wrapf(err, "namespace:%s,dataVersion:%d", rf.namespace, rf.dataVersion)
		return
	}

	for k, v := range ds {
		rf.data.Store(k, v)
	}
	return
}

func (rf *Refresher) RefreshAuto(c context.Context) (err error) {

	if err = rf.refresh(c); err != nil {
		err = errorx.Wrap(err)
		return
	}

	go func() {
		timer := time.NewTicker(rf.refreshDuration)
		defer func() {
			if r := recover(); r != nil {
				rf.logger.Error(c, "refresher.RefreshAuto panic,[%+v][%s]", r, string(debug.Stack()))
			}
			timer.Stop()
		}()

		for {
			select {
			case <-timer.C:
				if err = rf.refresh(c); err != nil {
					rf.logger.Error(c, "refresher.RefreshAuto has err[%v]", err)
					return
				}
			case <-c.Done():
				return
			}
		}

	}()
	return
}
