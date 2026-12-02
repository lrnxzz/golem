// Package tag asks for a varint on a type that is not a number.
package tag

//golem:packet play clientbound 0x01
type Label struct {
	Name string `golem:"var"`
}
