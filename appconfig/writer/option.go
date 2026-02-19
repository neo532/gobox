package writer

import (
	ac "github.com/neo532/gobox/appconfig"
)

type Option func(*Writer)

func WithCheckContentByStruct(cs ac.StructType, fn func(stu *ac.StructItem, value *ac.Value) (val *ac.Value, err error)) Option {
	return func(w *Writer) {
		w.checkContentByStruct[cs] = fn
	}
}
