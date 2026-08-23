package writer

import (
	"context"
	"regexp"
	"strconv"

	ac "github.com/neo532/gobox/appconfig"
	"github.com/neo532/gokit/errorx"
)

func (w *Writer) CheckAndFilterContent(c context.Context, stu *ac.Struct, content *ac.Content) (cnt *ac.Content, err error) {
	if stu == nil {
		err = errorx.New("Nil Sturct")
		return
	}
	if content == nil {
		err = errorx.New("Nil Content")
		return
	}

	cnt = &ac.Content{
		Map:  make(map[string]*ac.Value, len(stu.Map)),
		List: make([]*ac.Item, 0, len(stu.List)),
		Seed: stu.Seed,
	}
	var val *ac.Value
	var ok bool

	// map
	for _, item := range stu.Map {

		if content.Map == nil {
			continue
		}
		if val, ok = content.Map[item.Field]; !ok {
			continue
		}

		if val, _, err = w.checkContentMap(item.Field, item.StructItem, val); err != nil {
			err = errorx.Wrap(err)
			return
		}
		cnt.Map[item.Field] = val
	}

	stutMap := make(map[string]*ac.StructItem, len(stu.List))
	lContent := len(content.List)
	valueUniqueMap := make(map[string]map[string]struct{}, len(stu.List))
	for _, v := range stu.List {
		stutMap[v.Field] = v.StructItem
		if v.Unique {
			valueUniqueMap[v.Field] = make(map[string]struct{}, lContent)
		}
	}

	// list
	var vs string
	if lContent != 0 {
		cnt.List = make([]*ac.Item, 0, lContent)
	}
	for _, row := range content.List {

		if stu.Seed != "" {
			if row.Weight == 0 {
				err = errorx.New("Empty weight")
				return
			}
		}

		for field, item := range row.Map {

			// get content's stuct condition
			stutItem, ok := stutMap[field]
			if !ok {
				err = errorx.New("Has no defined struct, field:%s", field)
				return
			}

			// check content by struct
			if item, vs, err = w.checkContentMap(field, stutItem, item); err != nil {
				err = errorx.Wrap(err)
				return
			}

			// unique
			if um, ok := valueUniqueMap[field]; ok {
				if _, ok := um[vs]; ok {
					err = errorx.New("Not unique value, value:%s", vs)
					return
				}
				valueUniqueMap[field][vs] = struct{}{}
			}
			row.Map[field] = item
		}
		cnt.List = append(cnt.List, row)
	}

	return
}

func (w *Writer) checkContentMap(field string, stu *ac.StructItem, value *ac.Value) (val *ac.Value, vs string, err error) {
	if stu.Value == nil || value == nil {
		return
	}

	switch stu.Value.Type {
	case ac.ContentTypeString:
		vs = value.String
	case ac.ContentTypeInt:
		vs = strconv.FormatInt(value.Int, 10)
	case ac.ContentTypeFloat:
		vs = strconv.FormatFloat(value.Float, 'f', -1, 64)
	default:
		err = errorx.New("Wrong struct.value.type [%s]", stu.Value.Type)
		return
	}

	if stu.Rule != "" {
		if regexp.MustCompile(stu.Rule).MatchString(vs) == false {
			err = errorx.New("Not match rule [rule:%s, value:%s]", stu.Rule, vs)
			return
		}
	}

	if fn, ok := w.checkContentByStruct[stu.Type]; ok {
		if val, err = fn(stu, value); err != nil {
			err = errorx.Wrap(err)
			return
		}
	}
	val = value
	return
}
