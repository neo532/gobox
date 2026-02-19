package reader

import (
	"context"
	"fmt"
	"hash/fnv"
	"strconv"
	"sync"
	"testing"

	ac "github.com/neo532/gobox/appconfig"
)

func TestReaderGet_CopyMapAndList(t *testing.T) {
	r := New()

	data := &sync.Map{}
	r.InjectData(data)

	origin := &ac.Content{
		Map: map[string]*ac.Value{
			"int": {
				Type: ac.ContentTypeInt,
				Int:  42,
			},
			"str": {
				Type:   ac.ContentTypeString,
				String: "hello",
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

	data.Store("key", origin)

	ctx := context.Background()
	content, err := r.Get(ctx, "key")
	if err != nil {
		t.Fatalf("Get() unexpected error: %v", err)
	}

	if content == origin {
		t.Fatalf("Get() should return a copy of content, not the original pointer")
	}

	// map values are copied
	if got, ok := content.Map["int"]; !ok || got.Int != 42 || got == origin.Map["int"] {
		t.Fatalf("Get() map value not copied correctly, got %#v", got)
	}
	if got, ok := content.Map["str"]; !ok || got.String != "hello" || got == origin.Map["str"] {
		t.Fatalf("Get() map value not copied correctly, got %#v", got)
	}

	// list items are copied
	if len(content.List) != 1 {
		t.Fatalf("Get() expected 1 list item, got %d", len(content.List))
	}
	if got := content.List[0].Map["name"]; got == nil || got.String != "alice" || got == origin.List[0].Map["name"] {
		t.Fatalf("Get() list value not copied correctly, got %#v", got)
	}
}

func TestReaderGet_TimeFilter(t *testing.T) {
	// fixed "now" for the reader
	const now = int64(100)
	r := New(WithTime(func(context.Context) int64 {
		return now
	}))

	data := &sync.Map{}
	r.InjectData(data)

	origin := &ac.Content{
		Map: map[string]*ac.Value{},
		List: []*ac.Item{
			// out of time range
			{
				TimeBegin: now + 1,
				TimeEnd:   0,
				Weight:    1,
				Map: map[string]*ac.Value{
					"k1": {Type: ac.ContentTypeString, String: "out_of_range"},
				},
			},
			// within time range
			{
				TimeBegin: 0,
				TimeEnd:   0,
				Weight:    1,
				Map: map[string]*ac.Value{
					"k2": {Type: ac.ContentTypeString, String: "in_range"},
				},
			},
		},
	}

	data.Store("key", origin)

	ctx := context.Background()
	content, err := r.Get(ctx, "key")
	if err != nil {
		t.Fatalf("Get() unexpected error: %v", err)
	}

	if len(content.List) != 1 {
		t.Fatalf("expected 1 item after time filter, got %d", len(content.List))
	}
	if got := content.List[0].Map["k2"]; got == nil || got.String != "in_range" {
		t.Fatalf("expected remaining item to be k2=in_range, got %#v", got)
	}
}

func TestReaderGet_VersionFilter(t *testing.T) {
	const dev ac.Device = "phone"

	tests := []struct {
		name           string
		version        ac.Version
		wantItemExists bool
	}{
		{
			name:           "version outside configured range is filtered out",
			version:        ac.Version("1.0.0"),
			wantItemExists: false,
		},
		{
			name:           "version within configured range is kept",
			version:        ac.Version("1.2.4"),
			wantItemExists: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := New(
				WithDeviceVersion(func(context.Context) (ac.Device, ac.Version) {
					return dev, tt.version
				}),
			)

			data := &sync.Map{}
			r.InjectData(data)

			origin := &ac.Content{
				Map: map[string]*ac.Value{},
				List: []*ac.Item{
					{
						TimeBegin: 0,
						TimeEnd:   0,
						Weight:    1,
						Version: ac.DeviceVersion{
							dev: ac.Version("1.2.3~1.2.5"),
						},
						Map: map[string]*ac.Value{
							"k": {Type: ac.ContentTypeString, String: "v"},
						},
					},
				},
			}

			data.Store("key", origin)

			ctx := context.Background()
			content, err := r.Get(ctx, "key")
			if err != nil {
				t.Fatalf("Get() unexpected error: %v", err)
			}

			if tt.wantItemExists {
				if len(content.List) != 1 {
					t.Fatalf("expected 1 item, got %d", len(content.List))
				}
				if got := content.List[0].Map["k"]; got == nil || got.String != "v" {
					t.Fatalf("expected item k=v, got %#v", got)
				}
			} else {
				if len(content.List) != 0 {
					t.Fatalf("expected no items, got %d", len(content.List))
				}
			}
		})
	}
}

func TestReaderGet_TransformUsedForCustomType(t *testing.T) {
	customType := ac.ContentType("custom")

	r := New(
		WithTransform(customType, func(_ context.Context, v *ac.Value) *ac.Value {
			return &ac.Value{
				Type:   ac.ContentTypeString,
				String: "transformed:" + v.String,
			}
		}),
	)

	data := &sync.Map{}
	r.InjectData(data)

	origin := &ac.Content{
		Map: map[string]*ac.Value{
			"key": {
				Type:   customType,
				String: "origin",
			},
		},
	}

	data.Store("key", origin)

	ctx := context.Background()
	content, err := r.Get(ctx, "key")
	if err != nil {
		t.Fatalf("Get() unexpected error: %v", err)
	}

	got, ok := content.Map["key"]
	if !ok {
		t.Fatalf("expected key in result map")
	}
	if got.String != "transformed:origin" {
		t.Fatalf("expected transformed value, got %q", got.String)
	}
	if got.Type != ac.ContentTypeString {
		t.Fatalf("expected transformed type ContentTypeString, got %q", got.Type)
	}
}

// 验证在总权重为 1:3:6（共 10）时，Get 返回的列表长度在 10 个不同 point 上
// 的分布是 1 次长度为 3、3 次长度为 2、6 次长度为 1，符合 1:3:6。
func TestReaderGet_WeightDistribution_1_3_6(t *testing.T) {
	const (
		w1 uint32 = 1
		w2 uint32 = 3
		w3 uint32 = 6
	)
	total := w1 + w2 + w3 // 10

	seedType := ac.SeedType("test_seed")
	seedStr := ""

	r := New(
		WithSeed(seedType, func(context.Context) string {
			return seedStr
		}),
	)

	data := &sync.Map{}
	r.InjectData(data)

	origin := &ac.Content{
		Seed:        seedType,
		WeightTotal: total,
		List: []*ac.Item{
			{
				Weight: w1,
				Map: map[string]*ac.Value{
					"id": {Type: ac.ContentTypeInt, Int: 1},
				},
			},
			{
				Weight: w2,
				Map: map[string]*ac.Value{
					"id": {Type: ac.ContentTypeInt, Int: 2},
				},
			},
			{
				Weight: w3,
				Map: map[string]*ac.Value{
					"id": {Type: ac.ContentTypeInt, Int: 3},
				},
			},
		},
	}
	data.Store("key", origin)

	// 先为每个 point（0..9）找一个 seed，使得
	// point = fnv32a(seed) % total。
	seedsByPoint := make(map[uint32]string, total)
	for i := 0; len(seedsByPoint) < int(total) && i < 1_000_000; i++ {
		s := "seed-" + strconv.Itoa(i)
		h := fnv.New32a()
		_, _ = h.Write([]byte(s))
		point := h.Sum32() % total
		if _, ok := seedsByPoint[point]; !ok {
			seedsByPoint[point] = s
		}
	}
	if len(seedsByPoint) != int(total) {
		t.Fatalf("failed to find seeds for all points, got %d", len(seedsByPoint))
	}

	ctx := context.Background()
	counts := map[int]int{} // key 为 len(content.List)

	for p := uint32(0); p < total; p++ {
		seedStr = seedsByPoint[p]
		content, err := r.Get(ctx, "key")
		if err != nil {
			t.Fatalf("Get() unexpected error for point=%d: %v", p, err)
		}
		l := len(content.List)
		counts[l]++
	}

	if counts[3] != 1 || counts[2] != 3 || counts[1] != 6 {
		t.Fatalf("unexpected length distribution, want {1:6, 2:3, 3:1}, got %#v", counts)
	}
	fmt.Println(counts)
}
