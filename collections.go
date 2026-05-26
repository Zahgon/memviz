package memviz

import (
	"reflect"
)

func (m *mapper) mapStruct(structVal reflect.Value) (nodeID, string) {
	_ = "STUB: not implemented"
	return *new(nodeID), ""
}

// TODO: when does this happen? Can we work around it?

// if field was inlined (id == 0) then print summary, else just the name and a link to the actual

func (m *mapper) mapSlice(sliceVal reflect.Value, parentID nodeID, inlineable bool) (nodeID, string) {
	_ = "STUB: not implemented"
	return *new(nodeID), ""
}

// sourceID is the nodeID that links will start from
// if inlined then these come from the parent
// if not inlined then these come from this node

// need pointer to value

// field was inlined so print summary

// inline slice
// remove stored summary so this gets regenerated every time
// we need to do this so that we get a chance to print out the new links

// have to remove invalid leading |

// else create a new node

func (m *mapper) mapMap(mapVal reflect.Value, parentID nodeID, inlineable bool) (nodeID, string) {
	_ = "STUB: not implemented"
	// create a string type while escaping graphviz special characters
	return *new(nodeID), ""
}

// inline map
// remove stored summary so this gets regenerated every time
// we need to do this so that we get a chance to print out the new links

// have to remove invalid leading |

// else create a new node
