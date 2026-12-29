package graph_test

import (
	"fmt"

	"github.com/thesyncim/vibegraph/graph"
)

func Example() {
	b := graph.NewVGraphBuilder(1)
	n0, err := b.AddNode(graph.NodeMeta{KeyHash: 100})
	if err != nil {
		panic(err)
	}
	n1, err := b.AddNode(graph.NodeMeta{KeyHash: 200})
	if err != nil {
		panic(err)
	}
	n2, err := b.AddNode(graph.NodeMeta{KeyHash: 300})
	if err != nil {
		panic(err)
	}
	if err := b.AddEdge(n0, graph.Edge{Target: n1, Span: graph.InvalidSpanID, Type: 1}); err != nil {
		panic(err)
	}
	if err := b.AddEdge(n1, graph.Edge{Target: n2, Span: graph.InvalidSpanID, Type: 1}); err != nil {
		panic(err)
	}
	raw, err := b.SealBytes()
	if err != nil {
		panic(err)
	}
	r, err := graph.OpenVGraphBytes(raw)
	if err != nil {
		panic(err)
	}
	defer func() { _ = r.Close() }()

	var sp graph.ShortestPathScratch
	path, cost, ok := r.ShortestPathInto(n0, n2, graph.DirOut, graph.EdgeFilter{}, nil, &sp, nil)
	fmt.Printf("nodes=%d path=%v cost=%d ok=%v\n", r.NodeCount(), path, cost, ok)
	// Output:
	// nodes=3 path=[0 1 2] cost=2 ok=true
}
