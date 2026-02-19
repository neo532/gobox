package appconfig

type SeedType string

// Content
type Content struct {
	Key  string            `json:"key,omitempty"`
	Map  map[string]*Value `json:"v,omitempty"`
	List []*Item           `json:"list,omitempty"`

	Seed        SeedType `json:"seed,omitempty"`
	WeightTotal uint32   `json:"wTotal,omitempty"`
}

type ContentType string

const (
	ContentTypeInt    ContentType = "i"
	ContentTypeString ContentType = "s"
	ContentTypeFloat  ContentType = "f"
)

type Value struct {
	Type   ContentType `json:"type,omitempty"`
	Int    int64       `json:"i,omitempty"`
	String string      `json:"s,omitempty"`
	Float  float64     `json:"f,omitempty"`
}

type Item struct {
	TimeBegin int64         `json:"tBegin,omitempty"`
	TimeEnd   int64         `json:"tEnd,omitempty"`
	Version   DeviceVersion `json:"ver,omitempty"`
	Weight    uint32        `json:"w,omitempty"`

	Map map[string]*Value `json:"v,omitempty"`
}
