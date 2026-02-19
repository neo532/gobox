package reader

import (
	"context"
	"sync"
	"time"

	ac "github.com/neo532/gobox/appconfig"
	"github.com/neo532/gokit/logger"
)

type Reader struct {
	data *sync.Map

	logger logger.ILogger

	getTime          func(c context.Context) (t int64)
	getDeviceVersion func(c context.Context) (device ac.Device, ver ac.Version)
	transforms       map[ac.ContentType]func(c context.Context, value *ac.Value) (val *ac.Value)
	seeds            map[ac.SeedType]func(c context.Context) (seed string)
}

func New(opts ...Option) (r *Reader) {
	r = &Reader{
		logger: logger.NewDefaultILogger(),

		getTime:          DefaultGetTime,
		getDeviceVersion: DefaultGetDeviceVersion,
		transforms:       map[ac.ContentType]func(context.Context, *ac.Value) *ac.Value{},
		seeds: map[ac.SeedType]func(context.Context) string{
			uuid: DefaultGetSeed,
		},
	}
	for _, opt := range opts {
		opt(r)
	}
	return
}

func (r *Reader) InjectData(data *sync.Map) {
	r.data = data
}

func DefaultGetDeviceVersion(c context.Context) (device ac.Device, ver ac.Version) {
	d, _ := c.Value("device").(string)
	v, _ := c.Value("version").(string)
	return ac.Device(d), ac.Version(v)
}

func DefaultGetTime(c context.Context) (t int64) {
	return time.Now().Unix()
}

var uuid ac.SeedType = "uuid"

func DefaultGetSeed(c context.Context) (seed string) {
	seed, _ = c.Value(uuid).(string)
	return
}
