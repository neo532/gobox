package appconfig

// StructItem is the original struct for JSON unmarshaling
type Struct struct {
	Map  []*StructMapItem  `json:"map"`
	List []*StructListItem `json:"list"`
}

type StructType string

const (
	StructTypeOptions StructType = "options"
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

	Seed string `json:"seed,omitempty"`
}

type StructListItem struct {
	*StructItem

	Unique bool `json:"unique"`
}
