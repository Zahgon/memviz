package memviz // import "github.com/bradleyjkemp/memviz"

import (
	"io"
	"reflect"
	"strings"
)

//var spewer = &spew.ConfigState{
//	Indent:                  "  ",
//	SortKeys:                true, // maps should be spewed in a deterministic order
//	DisablePointerAddresses: true, // don't spew the addresses of pointers
//	DisableCapacities:       true, // don't spew capacities of collections
//	SpewKeys:                true, // if unable to sort map keys then spew keys to strings and sort those
//	MaxDepth:                1,
//}

type nodeKey string
type nodeID int

var nilKey nodeKey = "nil0"

type mapper struct {
	writer              io.Writer
	nodeIDs             map[nodeKey]nodeID
	nodeSummaries       map[nodeKey]string
	inlineableItemLimit int
}

// Map prints the given datastructure using the default config
func Map(w io.Writer, is ...interface{}) { _ = "STUB: not implemented"; return }

// Map prints out a Graphviz digraph of the given datastructure to the given io.Writer
func (c *Config) Map(w io.Writer, is ...interface{}) { _ = "STUB: not implemented"; return }

// for values that aren't addressable keep an incrementing counter instead
var keyCounter int

func getNodeKey(val reflect.Value) nodeKey { _ = "STUB: not implemented"; return *new(nodeKey) }

// reverse order of type and "address" to prevent (incredibly unlikely) collisions

func (m *mapper) getNodeID(iVal reflect.Value) nodeID {
	_ = "STUB: not implemented"
	// have to key on kind and address because a struct and its first element have the same UnsafeAddr()
	return *new(nodeID)
}

func (m *mapper) newBasicNode(iVal reflect.Value, text string) nodeID {
	_ = "STUB: not implemented"
	return *new(nodeID)
}

func (m *mapper) mapValue(iVal reflect.Value, parentID nodeID, inlineable bool) (nodeID, string) {
	_ = "STUB: not implemented"
	return *

	// zero value => probably result of nil pointer
	new(nodeID), ""
}

// already seen this address so no need to map again

// Indirections

// Collections

// Simple types

// If we've missed anything then just fmt.Sprint it

var escaper = strings.NewReplacer(
	"{", "\\{",
	"}", "\\}",
	"\"", "\\\"",
)

func escapeString(s string) string { _ = "STUB: not implemented"; return "" }
