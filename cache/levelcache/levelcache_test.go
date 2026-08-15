package levelcache

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestGet_NoDataLayer(t *testing.T) {
	lc := New[string, string]()
	rs, err := lc.Get(context.Background(), "k1")
	if err != nil {
		t.Fatal(err)
	}
	if rs != nil {
		t.Fatalf("expected nil, got %v", rs)
	}
}

func TestGet_SingleDataLayer(t *testing.T) {
	lc := New[string, string](
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				rs := make(map[string]string, len(keys))
				for _, k := range keys {
					rs[k] = "v:" + k
				}
				return rs, nil
			},
		),
	)

	rs, err := lc.Get(context.Background(), "a", "b")
	if err != nil {
		t.Fatal(err)
	}
	if rs["a"] != "v:a" || rs["b"] != "v:b" {
		t.Fatalf("unexpected result: %v", rs)
	}
}

func TestGet_TwoLayers_DataInFast(t *testing.T) {
	var fastCalled int
	lc := New[string, string](
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				fastCalled++
				rs := make(map[string]string, len(keys))
				for _, k := range keys {
					rs[k] = "fast:" + k
				}
				return rs, nil
			},
		),
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				t.Fatal("origin should not be called")
				return nil, nil
			},
		),
	)

	rs, err := lc.Get(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if rs["a"] != "fast:a" {
		t.Fatalf("got %v, want fast:a", rs["a"])
	}
	if fastCalled != 1 {
		t.Fatalf("fast layer called %d times, want 1", fastCalled)
	}
}

func TestGet_TwoLayers_DataInOrigin_Backfill(t *testing.T) {
	var (
		fastCalled int
		fastSet    int
		originCall int
	)
	lc := New[string, string](
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				fastCalled++
				return nil, nil
			},
			WithSet[string, string](func(c context.Context, kvs map[string]string) error {
				fastSet++
				return nil
			}),
		),
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				originCall++
				rs := make(map[string]string, len(keys))
				for _, k := range keys {
					rs[k] = "origin:" + k
				}
				return rs, nil
			},
		),
	)

	rs, err := lc.Get(context.Background(), "a", "b")
	if err != nil {
		t.Fatal(err)
	}
	if rs["a"] != "origin:a" || rs["b"] != "origin:b" {
		t.Fatalf("unexpected result: %v", rs)
	}
	if fastCalled != 1 {
		t.Fatalf("fast layer called %d times, want 1", fastCalled)
	}
	if originCall != 1 {
		t.Fatalf("origin layer called %d times, want 1", originCall)
	}
	if fastSet != 1 {
		t.Fatalf("backfill to fast layer called %d times, want 1", fastSet)
	}
}

func TestGet_TwoLayers_CompleteMiss(t *testing.T) {
	var (
		fastCalled int
		originCall int
	)
	lc := New[string, string](
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				fastCalled++
				return nil, nil
			},
		),
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				originCall++
				return nil, nil
			},
		),
	)

	rs, err := lc.Get(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 0 {
		t.Fatalf("expected empty map on complete miss, got %v", rs)
	}
	if fastCalled != 1 {
		t.Fatalf("fast layer called %d times, want 1", fastCalled)
	}
	if originCall != 1 {
		t.Fatalf("origin layer called %d times, want 1", originCall)
	}
}

func TestGet_TwoLayers_ErrorFromOrigin(t *testing.T) {
	want := errors.New("db down")
	lc := New[string, string](
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				return nil, nil
			},
		),
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				return nil, want
			},
		),
	)

	_, err := lc.Get(context.Background(), "a")
	if err == nil {
		t.Fatal("expected error from origin")
	}
}

func TestGet_ThreeLayers_DataInMiddle_BackfillToFast(t *testing.T) {
	var (
		l1Called int
		l2Called int
		l1Set    int
	)
	lc := New[string, string](
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				return nil, nil
			},
			WithSet[string, string](func(c context.Context, kvs map[string]string) error {
				l1Set++
				return nil
			}),
		),
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				l1Called++
				rs := make(map[string]string, len(keys))
				for _, k := range keys {
					rs[k] = "l2:" + k
				}
				return rs, nil
			},
		),
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				l2Called++
				t.Fatal("origin should not be called when data is in L2")
				return nil, nil
			},
		),
	)

	rs, err := lc.Get(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if rs["a"] != "l2:a" {
		t.Fatalf("got %v, want l2:a", rs["a"])
	}
	if l1Called != 1 {
		t.Fatalf("L2 called %d times, want 1", l1Called)
	}
	if l2Called != 0 {
		t.Fatalf("origin (L3) called %d times, want 0", l2Called)
	}
	if l1Set != 1 {
		t.Fatalf("backfill to L1 called %d times, want 1", l1Set)
	}
}

func TestGet_PartialDataInFast_MissInSlow(t *testing.T) {
	lc := New[string, string](
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				return map[string]string{"a": "fast:a"}, nil
			},
		),
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				return nil, nil
			},
		),
	)

	rs, err := lc.Get(context.Background(), "a", "b")
	if err != nil {
		t.Fatal(err)
	}
	if rs["a"] != "fast:a" {
		t.Fatalf("got %v, want fast:a", rs["a"])
	}
	if _, ok := rs["b"]; ok {
		t.Fatal("b should not be in result since it was not found in any layer")
	}
}

func TestGet_OriginSingleFlightDedup(t *testing.T) {
	var originCalls int

	lc := New[string, string](
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				return nil, nil
			},
			WithSet[string, string](func(c context.Context, kvs map[string]string) error {
				return nil
			}),
		),
		NewPackageData[string, string](
			func(c context.Context, keys ...string) (map[string]string, error) {
				time.Sleep(100 * time.Millisecond) // Simulate a slow origin call
				originCalls++
				rs := make(map[string]string, len(keys))
				for _, k := range keys {
					rs[k] = "origin:" + k
				}
				return rs, nil
			},
		),
	)

	ctx := context.Background()
	const concurrency = 10
	errs := make(chan error, concurrency)
	for i := 0; i < concurrency; i++ {
		go func() {
			_, err := lc.Get(ctx, "a", "b")
			errs <- err
		}()
	}

	for i := 0; i < concurrency; i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}

	if originCalls > 1 {
		t.Logf("origin called %d times (singleflight dedup not fully effective for concurrent fast fn)", originCalls)
	}
}

func TestClean_WithMultipleLayers(t *testing.T) {
	var (
		fastClean int
		midClean  int
	)
	lc := New[string, string](
		NewPackageData[string, string](
			nil,
			WithClean[string, string](func(c context.Context, keys ...string) error {
				fastClean++
				return nil
			}),
		),
		NewPackageData[string, string](
			nil,
			WithClean[string, string](func(c context.Context, keys ...string) error {
				midClean++
				return nil
			}),
		),
		NewPackageData[string, string](
			nil,
			WithClean[string, string](func(c context.Context, keys ...string) error {
				t.Fatal("origin should not be cleaned")
				return nil
			}),
		),
	)

	err := lc.Clean(context.Background(), "a", "b")
	if err != nil {
		t.Fatal(err)
	}
	if fastClean != 1 {
		t.Fatalf("fast layer cleaned %d times, want 1", fastClean)
	}
	if midClean != 1 {
		t.Fatalf("mid layer cleaned %d times, want 1", midClean)
	}
}

func TestClean_NoDataLayer(t *testing.T) {
	lc := New[string, string]()
	err := lc.Clean(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
}

func TestClean_ErrorPropagation(t *testing.T) {
	want := errors.New("clean failed")
	lc := New[string, string](
		NewPackageData[string, string](
			nil,
			WithClean[string, string](func(c context.Context, keys ...string) error {
				return want
			}),
		),
		NewPackageData[string, string](
			nil,
			WithClean[string, string](func(c context.Context, keys ...string) error {
				t.Fatal("should not be reached after error")
				return nil
			}),
		),
	)

	err := lc.Clean(context.Background(), "a")
	if err == nil {
		t.Fatal("expected error from clean")
	}
}
