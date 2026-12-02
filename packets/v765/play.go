package v765

// KeepAlive checks that the client is still there. A client that does not
// answer for thirty seconds is disconnected.
//
//golem:packet play clientbound 0x24
type KeepAlive struct {
	Token int64
}

// KeepAliveReply answers KeepAlive with its token.
//
//golem:packet play serverbound 0x15
type KeepAliveReply struct {
	Token int64
}

// SyncPosition puts the player somewhere. Flags says which of the five values
// are relative to where the player is.
//
//golem:packet play clientbound 0x3e
type SyncPosition struct {
	X float64
	Y float64
	Z float64

	Yaw   float32
	Pitch float32

	Flags    int8
	Teleport int32 `golem:"var"`
}

// ConfirmTeleport answers SyncPosition with its teleport.
//
//golem:packet play serverbound 0x00
type ConfirmTeleport struct {
	Teleport int32 `golem:"var"`
}
