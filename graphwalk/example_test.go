package graphwalk_test

import (
	"context"
	"encoding/binary"
	"fmt"

	"github.com/thesyncim/vibegraph/graphwalk"
)

type adjEdge struct {
	to   uint32
	cost uint64
}

type adjSource struct {
	work  graphwalk.Frontier
	edges [][]adjEdge
}

func (s *adjSource) Endpoints(_ context.Context, src, dst uint32) (bool, error) {
	return int(src) < len(s.edges) && int(dst) < len(s.edges), nil
}

func (s *adjSource) ExpandRoute(_ context.Context, id uint32) error {
	for _, e := range s.edges[id] {
		if err := s.work.Relax(e.to, e.cost); err != nil {
			return err
		}
	}
	return nil
}

func ExampleFrontier_Search() {
	src := &adjSource{
		work: graphwalk.Frontier{Limit: 1 << 20},
		edges: [][]adjEdge{
			{{1, 4}, {2, 1}},
			{{3, 1}},
			{{1, 2}, {3, 5}},
			nil,
		},
	}
	path, cost, found, err := src.work.Search(context.Background(), src, graphwalk.Route{
		Src:    0,
		Dst:    3,
		Weight: "cost",
	})
	fmt.Printf("found=%v path=%v cost=%d err=%v\n", found, path, cost, err)
	src.work.Finish()
	// Output:
	// found=true path=[0 2 1 3] cost=4 err=<nil>
}

func ExampleContains() {
	var page [16]byte
	for i, id := range []uint32{10, 42, 99, 1024} {
		binary.LittleEndian.PutUint32(page[i*4:], id)
	}
	fmt.Println(graphwalk.Contains(page[:], 42), graphwalk.Contains(page[:], 7))
	// Output:
	// true false
}
