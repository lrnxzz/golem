package v765

import "uuid"

// LoginStart asks to log in under a name.
//
//golem:packet login serverbound 0x00
type LoginStart struct {
	Name string
	UUID uuid.UUID
}

// LoginDisconnect refuses the login. Reason is a chat component in JSON.
//
//golem:packet login clientbound 0x00
type LoginDisconnect struct {
	Reason string
}

// LoginSuccess accepts the login, with the profile the server gave the player.
//
//golem:packet login clientbound 0x02
type LoginSuccess struct {
	UUID uuid.UUID
	Name string

	Properties []Property
}

// Property is one entry of a profile, like the skin of the player.
//
//golem:codec
type Property struct {
	Name  string
	Value string

	Signature *string
}

// SetCompression turns compression on for every frame after it.
//
//golem:packet login clientbound 0x03
type SetCompression struct {
	Threshold int32 `golem:"var"`
}

// LoginAcknowledged answers LoginSuccess and moves both sides to
// configuration.
//
//golem:packet login serverbound 0x03
type LoginAcknowledged struct{}
