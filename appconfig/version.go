package appconfig

import (
	"strings"
	"unicode"

	"github.com/neo532/gokit/errorx"
	"github.com/neo532/gokit/util"
)

type Device string

// Version
type Version string

var VersionDelimiter = '~'

func (v Version) IsValid() bool {
	if v == "" {
		return false
	}
	for _, c := range v {
		if c != '.' && !unicode.IsDigit(c) {
			return false
		}
	}
	return true
}

func (v Version) String() string {
	return string(v)
}

// DeviceVersion
type DeviceVersion map[Device]Version

func (dv DeviceVersion) IsValid(device Device, ver Version) (b bool, err error) {
	if !ver.IsValid() {
		err = errorx.New("Invalid version,%s", ver)
		return
	}

	if version, ok := dv[device]; ok {
		if version == "" {
			err = errorx.Wrapf(err, "compareVersion,device:%s is empty", device)
			return
		}
		vs := strings.SplitN(version.String(), string(VersionDelimiter), 2)
		if len(vs) != 2 {
			err = errorx.Wrapf(err, "compareVersion,%s is invalid", version)
			return
		}

		var r int
		v := ver.String()
		if r, err = util.CompareVersion(vs[0], v); err != nil {
			err = errorx.Wrapf(err, "compareVersion,front,%s vs %s", vs[0], v)
			return
		}
		if r == util.Larger {
			b = false
			return
		}

		if r, err = util.CompareVersion(v, vs[1]); err != nil {
			err = errorx.Wrapf(err, "compareVersion,end,%s vs %s", v, vs[1])
			return
		}
		if r == util.Larger {
			b = false
			return
		}
	}
	b = true
	return
}
