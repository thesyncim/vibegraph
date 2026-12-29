package graphprobe_test

import (
	"encoding/binary"
	"fmt"

	"github.com/thesyncim/vibegraph/graphprobe"
)

func ExamplePage_Finish() {
	buf := make([]byte, 0, 32)
	ids := binary.LittleEndian.AppendUint32(buf, 42)
	ids = binary.LittleEndian.AppendUint32(ids, 99)

	raw := (graphprobe.Page{
		IDs:  ids,
		Next: []byte("edge-002"),
		Skip: 1,
	}).Finish()

	page, err := graphprobe.DecodePage(raw)
	if err != nil {
		panic(err)
	}
	fmt.Printf("ids=%d,%d next=%s skip=%d\n",
		binary.LittleEndian.Uint32(page.IDs[0:4]),
		binary.LittleEndian.Uint32(page.IDs[4:8]),
		page.Next,
		page.Skip,
	)
	// Output:
	// ids=42,99 next=edge-002 skip=1
}

func ExampleProbe_Valid() {
	ids := binary.LittleEndian.AppendUint32(nil, 7)
	p := graphprobe.Probe{
		Relation:   1,
		SchemaHash: graphprobe.AdjacencyFence(51, 3),
		Source:     1,
		Target:     2,
		IDs:        ids,
	}
	fmt.Println(p.Present(), p.Valid())
	// Output:
	// true true
}
