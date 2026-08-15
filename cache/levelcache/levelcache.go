package levelcache

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/neo532/gokit/errorx"
	"github.com/neo532/gokit/sync/singleflight"
)

type LevelCache[K comparable, V any] struct {
	lenData int
	iData   []IData[K, V]
	sf      *singleflight.SingleFlight[map[K]V]
}

func New[K comparable, V any](ds ...IData[K, V]) *LevelCache[K, V] {
	return &LevelCache[K, V]{
		iData:   ds,
		lenData: len(ds),
		sf:      singleflight.New[map[K]V](),
	}
}

func (lc *LevelCache[K, V]) Get(c context.Context, keys ...K) (rs map[K]V, err error) {
	switch lc.lenData {
	case 0:
		return nil, nil
	case 1:
		return lc.iData[0].Get(c, keys...)
	}

	l := len(keys)
	rs = make(map[K]V, l)
	missing := make(map[K]struct{}, l)
	for _, k := range keys {
		missing[k] = struct{}{}
	}

	originIndex := lc.lenData - 1
	for i, d := range lc.iData {
		if len(missing) == 0 {
			break
		}

		if i == originIndex {
			sfKey, missKeys := lc.collectStringKeys(missing)
			sort.Strings(sfKey)
			var ds map[K]V
			ds, err, _ = lc.sf.Do(c, strings.Join(sfKey, ","), func() (ds map[K]V, err error) {
				ds = make(map[K]V, len(missKeys))
				var found map[K]V
				if found, err = d.Get(c, missKeys...); err != nil {
					err = errorx.Wrap(err)
					return
				}
				for k, v := range found {
					ds[k] = v
					delete(missing, k)
				}

				if len(found) > 0 {
					for j := 0; j < i; j++ {
						if err = lc.iData[j].Set(c, found); err != nil {
							err = errorx.Wrap(err)
							return
						}
					}
				}
				return
			})
			if err != nil {
				err = errorx.Wrap(err)
				return
			}
			for k, v := range ds {
				rs[k] = v
			}
			return
		}

		var found map[K]V
		if found, err = d.Get(c, lc.collectKeys(missing)...); err != nil {
			err = errorx.Wrap(err)
			return
		}
		for k, v := range found {
			rs[k] = v
			delete(missing, k)
		}

		if len(found) > 0 {
			for j := 0; j < i; j++ {
				if err = lc.iData[j].Set(c, found); err != nil {
					err = errorx.Wrap(err)
					return
				}
			}
		}
	}

	return
}

func (lc *LevelCache[K, V]) Clean(c context.Context, keys ...K) (err error) {
	l := len(lc.iData)
	if l == 0 {
		return
	}
	j := l - 1
	for i := 0; i < j; i++ {
		if err = lc.iData[i].Clean(c, keys...); err != nil {
			err = errorx.Wrap(err)
			return
		}
	}
	return
}

func (lc *LevelCache[K, V]) collectKeys(m map[K]struct{}) []K {
	ks := make([]K, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

func (lc *LevelCache[K, V]) collectStringKeys(m map[K]struct{}) (ss []string, sk []K) {
	l := len(m)
	ss = make([]string, 0, l)
	sk = make([]K, 0, l)
	for k := range m {
		ss = append(ss, fmt.Sprint(k))
		sk = append(sk, k)
	}
	return ss, sk
}
