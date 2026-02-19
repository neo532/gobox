package writer

import (
	"context"
	"strings"
	"testing"

	ac "github.com/neo532/gobox/appconfig"
)

func TestStructOptions_ValidAndInvalidOptions(t *testing.T) {
	stu := &ac.StructItem{
		Type: "",
		Options: []struct {
			Value string `json:"value"`
			Show  string `json:"show"`
		}{
			{Value: "42", Show: "answer"},
		},
	}

	// valid int in options
	v := &ac.Value{
		Type: ac.ContentTypeInt,
		Int:  42,
	}
	if got, err := StructOptions(stu, v); err != nil {
		t.Fatalf("StructOptions() unexpected error: %v", err)
	} else if got != v {
		t.Fatalf("StructOptions() should return original value on success")
	}

	// value not in options should error
	v2 := &ac.Value{
		Type: ac.ContentTypeInt,
		Int:  100,
	}
	if _, err := StructOptions(stu, v2); err == nil {
		t.Fatalf("expected error when value is not in options")
	}
}

func TestStructOptions_UnsupportedType(t *testing.T) {
	stu := &ac.StructItem{
		Type: "",
	}
	v := &ac.Value{
		Type: "x",
	}

	if _, err := StructOptions(stu, v); err == nil {
		t.Fatalf("expected error for unsupported value.Type")
	}
}

func TestCheckAndFilterContent_NilInputs(t *testing.T) {
	w := New()
	ctx := context.Background()

	if _, err := w.CheckAndFilterContent(ctx, nil, &ac.Content{}); err == nil {
		t.Fatalf("expected error when struct is nil")
	}
	if _, err := w.CheckAndFilterContent(ctx, &ac.Struct{}, nil); err == nil {
		t.Fatalf("expected error when content is nil")
	}
}

func TestCheckAndFilterContent_MapAndListSuccess(t *testing.T) {
	w := New()
	ctx := context.Background()

	stu := &ac.Struct{
		Map: []*ac.StructMapItem{
			{
				StructItem: &ac.StructItem{
					Type:  ac.StructTypeOptions,
					Field: "color",
					Value: &ac.Value{Type: ac.ContentTypeString},
				},
			},
		},
		List: []*ac.StructListItem{
			{
				StructItem: &ac.StructItem{
					Type:  "",
					Field: "name",
					Value: &ac.Value{Type: ac.ContentTypeString},
				},
				Unique: true,
			},
		},
	}

	content := &ac.Content{
		Map: map[string]*ac.Value{
			"color": {
				Type:   ac.ContentTypeString,
				String: "blue",
			},
		},
		List: []*ac.Item{
			{
				Weight: 1,
				Map: map[string]*ac.Value{
					"name": {
						Type:   ac.ContentTypeString,
						String: "alice",
					},
				},
			},
		},
	}

	cnt, err := w.CheckAndFilterContent(ctx, stu, content)
	if err != nil {
		t.Fatalf("CheckAndFilterContent() unexpected error: %v", err)
	}

	if got := cnt.Map["color"]; got == nil || got.String != "blue" {
		t.Fatalf("expected color=blue, got %#v", got)
	}
	if got := cnt.List[0].Map["name"]; got == nil || got.String != "alice" {
		t.Fatalf("expected name=alice, got %#v", got)
	}
}

func TestCheckAndFilterContent_UniqueConstraint(t *testing.T) {
	w := New()
	ctx := context.Background()

	stu := &ac.Struct{
		List: []*ac.StructListItem{
			{
				StructItem: &ac.StructItem{
					Field: "name",
					Value: &ac.Value{Type: ac.ContentTypeString},
				},
				Unique: true,
			},
		},
	}

	content := &ac.Content{
		List: []*ac.Item{
			{
				Map: map[string]*ac.Value{
					"name": {Type: ac.ContentTypeString, String: "alice"},
				},
			},
			{
				Map: map[string]*ac.Value{
					"name": {Type: ac.ContentTypeString, String: "alice"},
				},
			},
		},
	}

	if _, err := w.CheckAndFilterContent(ctx, stu, content); err == nil || !strings.Contains(err.Error(), "Not unique value") {
		t.Fatalf("expected Not unique value error, got %v", err)
	}
}
