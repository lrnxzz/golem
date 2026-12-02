// Package layout has a field whose type the protocol cannot carry.
package layout

//golem:packet play clientbound 0x01
type Scores struct {
	ByName map[string]int32
}
