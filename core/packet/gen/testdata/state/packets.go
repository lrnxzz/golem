// Package state names a state the protocol does not have.
package state

//golem:packet nowhere clientbound 0x01
type Lost struct {
	Value int32
}
