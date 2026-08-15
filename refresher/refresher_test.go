package refresher

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/neo532/gobox/types"
)

type mockContent struct {
	counter int
}

func (m *mockContent) GetByVersion(c context.Context, dv types.DataVersion, ns types.Namespace) (r map[string]int, maxDv types.DataVersion, err error) {
	m.counter++
	maxDv = types.DataVersion(m.counter)
	r = map[string]int{
		"key1": m.counter,
	}
	return
}

type mockObject struct {
	injected *sync.Map
}

func (m *mockObject) InjectData(data *sync.Map) {
	m.injected = data
}

func (m *mockObject) Get(key string) int {
	r, _ := m.injected.Load(key)
	return r.(int)
}

func TestRefreshAuto(t *testing.T) {

	mc := &mockContent{}
	mo := &mockObject{}
	opts := []Option{
		// WithNamespace(types.Namespace("test_ns")),
		WithRefreshDuration(1 * time.Second),
	}

	rf := New(mc, mo, opts...)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := rf.RefreshAuto(ctx); err != nil {
		t.Fatalf("unexpected error from RefreshAuto: %v", err)
	}

	go func() {
		for i := 0; i < 10; i++ {
			fmt.Print(mo.Get("key1"))

			p1 := fmt.Sprintf("%p", mo.injected)
			p2 := fmt.Sprintf("%p", rf.data)
			fmt.Println("\t", p1, p2, p1 == p2)
			time.Sleep(time.Millisecond)
		}
	}()

	// Wait enough time for several refresh cycles.
	time.Sleep(3 * time.Second)
	cancel()
}
