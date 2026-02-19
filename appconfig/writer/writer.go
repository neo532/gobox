package writer

import (
	"strconv"

	ac "github.com/neo532/gobox/appconfig"
	"github.com/neo532/gokit/errorx"
)

type Writer struct {
	checkContentByStruct map[ac.StructType]func(stu *ac.StructItem, value *ac.Value) (val *ac.Value, err error)
}

func New(opts ...Option) (r *Writer) {
	r = &Writer{
		checkContentByStruct: map[ac.StructType]func(*ac.StructItem, *ac.Value) (*ac.Value, error){
			ac.StructTypeOptions: StructOptions,
		},
	}
	for _, opt := range opts {
		opt(r)
	}
	return
}

func StructOptions(stu *ac.StructItem, value *ac.Value) (val *ac.Value, err error) {
	if stu.Type == ac.StructTypeOptions {
		val = value
		return
	}
	var s string
	switch value.Type {
	case ac.ContentTypeString:
		s = value.String
	case ac.ContentTypeInt:
		s = strconv.FormatInt(value.Int, 10)
	case ac.ContentTypeFloat:
		s = strconv.FormatFloat(value.Float, 'f', -1, 64)
	default:
		err = errorx.New("Wrong value.Type.%s", string(value.Type))
		return
	}
	for _, v := range stu.Options {
		if v.Value == s {
			val = value
			return
		}
	}
	err = errorx.New("Value is not in options, value:%s, options:%v", s, stu.Options)
	return
}
