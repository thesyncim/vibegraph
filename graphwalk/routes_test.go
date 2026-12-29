package graphwalk

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

type testEdge struct {
	to   uint32
	cost uint64
}
type routeSource struct {
	work  Frontier
	edges [][]testEdge
	pages []byte
}

func (s *routeSource) Endpoints(_ context.Context, a, b uint32) (bool, error) {
	return int(a) < len(s.edges) && int(b) < len(s.edges), nil
}
func (s *routeSource) ExpandRoute(_ context.Context, id uint32) error {
	if s.pages != nil {
		_, err := s.work.RelaxPage(s.pages, false)
		return err
	}
	for _, edge := range s.edges[id] {
		if err := s.work.Relax(edge.to, edge.cost); err != nil {
			return err
		}
	}
	return nil
}

func TestRouteRandom(t *testing.T) {
	// Compare both edge orders with an independent all-pairs oracle.
	const n = 28
	rng := rand.New(rand.NewPCG(123, 456))
	s := routeSource{edges: make([][]testEdge, n)}
	s.work.Limit = -1
	var dist [n][n]uint64
	for i := range n {
		for j := range n {
			dist[i][j] = 1 << 50
			if i == j {
				dist[i][j] = 0
			}
			if rng.IntN(5) == 0 {
				weight := rng.Uint64N(7)
				s.edges[i] = append(s.edges[i], testEdge{uint32(j), weight})
				dist[i][j] = min(dist[i][j], weight)
			}
		}
	}
	for k := range n {
		for i := range n {
			for j := range n {
				dist[i][j] = min(dist[i][j], dist[i][k]+dist[k][j])
			}
		}
	}
	for i := range n {
		for j := range n {
			q := Route{Src: uint32(i), Dst: uint32(j), Weight: "minutes"}
			var first []uint32
			for pass := range 2 {
				s.work.Finish()
				path, cost, ok, err := s.work.Search(t.Context(), &s, q)
				if err != nil || ok != (dist[i][j] < 1<<50) || ok && uint64(cost) != dist[i][j] {
					t.Fatalf("%d -> %d %v %v %v %v want %v", i, j, path, cost, ok, err, dist[i][j])
				}
				if ok {
					if len(path) > n || path[0] != q.Src || path[len(path)-1] != q.Dst {
						t.Fatal(path)
					}
					var sum uint64
					for k, id := range path[1:] {
						parent := path[k]
						idx := slices.IndexFunc(s.edges[parent], func(e testEdge) bool { return e.to == id })
						if idx < 0 {
							t.Fatal("missing edge", path)
						}
						sum += s.edges[parent][idx].cost
					}
					if sum != uint64(cost) {
						t.Fatal(path, cost)
					}
				}
				if pass == 0 {
					first = slices.Clone(path)
				} else if !slices.Equal(first, path) {
					t.Fatal(first, path)
				}
				for _, edges := range s.edges {
					slices.Reverse(edges)
				}
			}
		}
	}
}

func TestRouteLimits(t *testing.T) {
	s := routeSource{edges: [][]testEdge{{{1, math.MaxInt64}}, {{2, 1}}, nil}}
	s.work.Limit = 64
	q := Route{Dst: 2, Weight: "w"}
	if _, _, _, err := s.work.Search(t.Context(), &s, q); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
	s.work.Limit = -1
	if _, _, _, err := s.work.Search(t.Context(), &s, q); !errors.Is(err, ErrCostOverflow) {
		t.Fatalf("got %v, want ErrCostOverflow", err)
	}
	s.edges[0] = append(s.edges[0], testEdge{2, math.MaxInt64})
	if p, c, ok, err := s.work.Search(t.Context(), &s, q); err != nil || !ok || c != math.MaxInt64 || len(p) != 2 {
		t.Fatal(p, c, err)
	}
}

func BenchmarkRoutePage(b *testing.B) {
	s := routeSource{edges: make([][]testEdge, 1025)}
	for i := 1; i <= 1024; i++ {
		s.pages = binary.LittleEndian.AppendUint32(s.pages, uint32(i))
	}
	s.work.Limit = 288
	q := Route{Dst: 1024}
	ctx := b.Context()
	b.ReportAllocs()
	for b.Loop() {
		s.work.Finish()
		path, cost, ok, err := s.work.Search(ctx, &s, q)
		if err != nil || !ok || cost != 1 || len(path) != 2 || path[1] != 1024 {
			b.Fatal(path, cost, err)
		}
	}
}

func TestSharedWalkBudget(t *testing.T) {
	s := routeSource{edges: [][]testEdge{{{1, 1}}, nil}}
	s.work.Limit = 288
	for range 2 {
		if err := s.work.Enqueue(5); err != nil {
			t.Fatal(err)
		}
		path, _, ok, err := s.work.Search(t.Context(), &s, Route{Dst: 1})
		if err != nil || !ok || len(path) != 2 || s.work.Bytes() > s.work.Limit {
			t.Fatal(path, err, s.work.Bytes())
		}
		s.work.Reset()
	}
}

func TestProjectionWidth(t *testing.T) {
	for _, tc := range []struct {
		p    Projection
		want int
	}{
		{Projection{}, 4},
		{Projection{Weight: 1}, 12},
		{Projection{Edge: 1}, 12},
		{Projection{Weight: 1, Edge: 1}, 20},
	} {
		if got := tc.p.Width(); got != tc.want {
			t.Fatalf("Width(%+v)=%d want %d", tc.p, got, tc.want)
		}
	}
}

func TestFrontierChargeAndMalformedPage(t *testing.T) {
	errDenied := errors.New("denied")
	w := Frontier{
		Limit:  -1,
		Charge: func(int64) error { return errDenied },
	}
	if err := w.Enqueue(1); !errors.Is(err, errDenied) {
		t.Fatalf("Enqueue charge got %v, want %v", err, errDenied)
	}
	if _, err := w.RelaxPage([]byte{1, 2, 3}, false); !errors.Is(err, ErrPage) {
		t.Fatalf("RelaxPage unit malformed got %v, want ErrPage", err)
	}
	if _, err := w.RelaxPage([]byte{1, 2, 3, 4}, true); !errors.Is(err, ErrPage) {
		t.Fatalf("RelaxPage weighted malformed got %v, want ErrPage", err)
	}
}

type labeledTestEdge struct {
	to   uint32
	cost uint64
	id   int64
}

type edgeRouteSource struct {
	work    Frontier
	edges   [][]labeledTestEdge
	expands int
}

func (s *edgeRouteSource) Endpoints(_ context.Context, a, b uint32) (bool, error) {
	return int(a) < len(s.edges) && int(b) < len(s.edges), nil
}

func (s *edgeRouteSource) ExpandRoute(_ context.Context, id uint32) error {
	s.expands++
	for _, e := range s.edges[id] {
		if err := s.work.RelaxEdge(e.to, e.cost, e.id); err != nil {
			return err
		}
	}
	return nil
}

func TestRouteEdgeTieBreakAndCache(t *testing.T) {
	s := edgeRouteSource{
		work: Frontier{Limit: 1 << 20},
		edges: [][]labeledTestEdge{
			{{1, 5, 99}, {1, 5, 42}, {1, 5, 77}},
			nil,
		},
	}
	q := Route{Src: 0, Dst: 1, Edges: true, Weight: "w"}
	p1, c1, ok1, err := s.work.Search(t.Context(), &s, q)
	if err != nil || !ok1 || c1 != 5 || !slices.Equal(p1, []uint32{0, 1}) {
		t.Fatalf("first search: %v %d %v %v", p1, c1, ok1, err)
	}
	if got := s.work.RouteEdge(1); got != 42 {
		t.Fatalf("RouteEdge(1)=%d want 42 (smallest parallel edge ID)", got)
	}
	expands := s.expands
	p2, c2, ok2, err := s.work.Search(t.Context(), &s, q)
	if err != nil || !ok2 || c2 != 5 || !slices.Equal(p2, p1) || s.expands != expands {
		t.Fatalf("cached search: %v %d %v %v expands %d->%d", p2, c2, ok2, err, expands, s.expands)
	}
}
