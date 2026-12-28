package vibegraph_test

import (
	"fmt"

	"github.com/thesyncim/vibegraph"
)

func Example() {
	b := vibegraph.NewBuilder(1)
	n0, _ := b.AddNode(vibegraph.NodeMeta{KeyHash: 100})
	n1, _ := b.AddNode(vibegraph.NodeMeta{KeyHash: 200})
	n2, _ := b.AddNode(vibegraph.NodeMeta{KeyHash: 300})
	n3, _ := b.AddNode(vibegraph.NodeMeta{KeyHash: 400})

	_ = b.AddEdge(n0, vibegraph.CSREdge{Target: n1, Span: vibegraph.InvalidSpanID, Type: 1})
	_ = b.AddEdge(n1, vibegraph.CSREdge{Target: n2, Span: vibegraph.InvalidSpanID, Type: 1})
	_ = b.AddEdge(n2, vibegraph.CSREdge{Target: n3, Span: vibegraph.InvalidSpanID, Type: 1})
	_ = b.AddEdge(n0, vibegraph.CSREdge{Target: n3, Span: vibegraph.InvalidSpanID, Type: 2})

	raw, err := b.SealBytes()
	if err != nil {
		panic(err)
	}
	r, err := vibegraph.OpenBytes(raw)
	if err != nil {
		panic(err)
	}
	defer func() { _ = r.Close() }()

	var sp vibegraph.ShortestPathScratch
	path, cost, ok := r.ShortestPathInto(n0, n3, vibegraph.DirOut, vibegraph.EdgeFilter{}, nil, &sp, nil)
	fmt.Printf("nodes=%d edges=%d path=%v cost=%d ok=%v\n", r.NodeCount(), r.EdgeCount(), path, cost, ok)

	var pprScratch vibegraph.PushPPRScratch
	pprScratch.Prepare(64)
	scores := r.PushPPRInto([]uint32{n0}, vibegraph.PushPPRConfig{TopK: 2}, &pprScratch, nil)
	st := pprScratch.LastStats()
	conserved := st.MassP+st.MassR+st.Lost == vibegraph.PPRScale
	fmt.Printf("top=%d conserved=%v\n", scores[0].Node, conserved)
	// Output:
	// nodes=4 edges=4 path=[0 3] cost=1 ok=true
	// top=3 conserved=true
}

func ExampleDeltaOverlay() {
	b := vibegraph.NewBuilder(1)
	n0, _ := b.AddNode(vibegraph.NodeMeta{KeyHash: 1})
	n1, _ := b.AddNode(vibegraph.NodeMeta{KeyHash: 2})
	_ = b.AddEdge(n0, vibegraph.CSREdge{Target: n1, Span: vibegraph.InvalidSpanID, Type: 1})

	raw, err := b.SealBytes()
	if err != nil {
		panic(err)
	}
	base, err := vibegraph.OpenBytes(raw)
	if err != nil {
		panic(err)
	}
	defer func() { _ = base.Close() }()

	db, err := vibegraph.NewDeltaBuilder(base, 2)
	if err != nil {
		panic(err)
	}
	n2, _ := db.AddNode(vibegraph.NodeMeta{KeyHash: 3})
	_ = db.AddEdge(n1, vibegraph.CSREdge{Target: n2, Span: vibegraph.InvalidSpanID, Type: 1})

	ov, err := db.Build()
	if err != nil {
		panic(err)
	}
	defer func() { _ = ov.Close() }()

	var sp vibegraph.ShortestPathScratch
	path, cost, ok := ov.ShortestPathInto(n0, n2, vibegraph.DirOut, vibegraph.EdgeFilter{}, nil, &sp, nil)
	fmt.Printf("overlay nodes=%d edges=%d path=%v cost=%d ok=%v\n", ov.NodeCount(), ov.EdgeCount(), path, cost, ok)
	// Output:
	// overlay nodes=3 edges=2 path=[0 1 2] cost=2 ok=true
}
