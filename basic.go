package memviz

import (
	"reflect"
)

func (m *mapper) mapPtrIface(iVal reflect.Value, inlineable bool) (nodeID, string) {
	_ = "STUB: not implemented"
	return *new(nodeID), ""
}

// inlineable=false so an invalid parentID is fine

func (m *mapper) mapString(stringVal reflect.Value, inlineable bool) (nodeID, string) {
	_ = "STUB: not implemented"
	// We want the output to look like a Go quoted string literal. The first
	// Quote achieves that. The second is to quote it for graphviz itself.
	return *new(nodeID), ""
}

// Lastly, quoting adds quotation-marks around the string, but it is
// inserted into a graphviz string literal, so we have to remove those.

func (m *mapper) mapBool(stringVal reflect.Value, inlineable bool) (nodeID, string) {
	_ = "STUB: not implemented"
	return *new(nodeID), ""
}

func (m *mapper) mapInt(numVal reflect.Value, inlineable bool) (nodeID, string) {
	_ = "STUB: not implemented"
	return *new(nodeID), ""
}

func (m *mapper) mapUint(numVal reflect.Value, inlineable bool) (nodeID, string) {
	_ = "STUB: not implemented"
	return *new(nodeID), ""
}
