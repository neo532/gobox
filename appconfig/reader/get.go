package reader

import (
	"context"
	"hash/fnv"

	ac "github.com/neo532/gobox/appconfig"
	"github.com/neo532/gokit/errorx"
)

func (r *Reader) Get(c context.Context, key string) (content *ac.Content, err error) {
	content = &ac.Content{
		Map:  make(map[string]*ac.Value, 1),
		List: make([]*ac.Item, 0, 2),
	}

	var ok bool

	var sr any
	if sr, ok = r.data.Load(key); !ok {
		return
	}

	var cnt *ac.Content
	if cnt, ok = sr.(*ac.Content); !ok {
		return
	}

	// map
	for k, v := range cnt.Map {
		content.Map[k] = r.copyValue(c, v)
	}

	// list
	var point uint32
	if fn, ok := r.seeds[cnt.Seed]; ok {
		if cnt.WeightTotal > 0 {
			seed := fn(c)
			h := fnv.New32a()
			_, _ = h.Write([]byte(seed))
			point = h.Sum32() % cnt.WeightTotal
		}
	}

	now := r.getTime(c)
	var curWeight uint32
	for _, v := range cnt.List {
		curWeight += v.Weight

		// time
		if now < v.TimeBegin || (v.TimeEnd > 0 && v.TimeEnd < now) {
			continue
		}

		// version
		if dev, ver := r.getDeviceVersion(c); ver != "" && dev != "" {
			if ok, er := v.Version.IsValid(dev, ver); er != nil || !ok {
				err = errorx.WrapError(err, er)
				continue
			}
		}

		// weight
		if point != 0 && (point >= curWeight || v.Weight == 0) {
			continue
		}

		// value
		value := make(map[string]*ac.Value, len(v.Map))
		for k, v := range v.Map {
			value[k] = r.copyValue(c, v)
		}

		content.List = append(content.List, &ac.Item{Map: value})
	}
	return
}

func (r *Reader) copyValue(c context.Context, v *ac.Value) (val *ac.Value) {
	if v == nil {
		return
	}
	val = &ac.Value{
		Type: v.Type,
	}

	switch v.Type {
	case ac.ContentTypeInt:
		val.Int = v.Int
	case ac.ContentTypeString:
		val.String = v.String
	case ac.ContentTypeFloat:
		val.Float = v.Float
	default:
		if fn, ok := r.transforms[v.Type]; ok {
			val = fn(c, v)
		}
	}
	return
}
