package appconfig

// StructItem is the original struct for JSON unmarshaling
type Struct struct {
	Map  []*StructMapItem  `json:"map"`
	List []*StructListItem `json:"list"`

	Seed SeedType `json:"seed,omitempty"`

	TimeBegin bool `json:"tBegin,omitempty"`
	TimeEnd   bool `json:"tEnd,omitempty"`
	Version   bool `json:"ver,omitempty"`
}

type StructType string

const (
	StructTypeOptions StructType = "options"
	StructTypeSimple  StructType = "simple"
)

type StructItem struct {
	Type    StructType `json:"type"`
	Field   string     `json:"field"`
	Name    string     `json:"name"`
	Rule    string     `json:"rule"` // javascript or golang,https://github.com/google/re2/blob/main/doc/syntax.txt
	Notice  string     `json:"notice"`
	Value   *Value     `json:"value"`
	Options []struct {
		Value string `json:"value"`
		Show  string `json:"show"`
	} `json:"options,omitempty"`
}

type StructMapItem struct {
	*StructItem
}

type StructListItem struct {
	*StructItem

	Unique bool `json:"unique,omitempty"`
}
