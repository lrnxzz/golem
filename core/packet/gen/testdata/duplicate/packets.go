// Package duplicate gives two packets the same place in the protocol.
package duplicate

//golem:packet play clientbound 0x01
type First struct {
	Value int32
}

//golem:packet play clientbound 0x01
type Second struct {
	Value int32
}
