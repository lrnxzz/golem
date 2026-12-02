package v765

// FinishConfiguration says the server has nothing more to configure.
//
//golem:packet configuration clientbound 0x02
type FinishConfiguration struct{}

// AcknowledgeConfiguration answers FinishConfiguration and moves both sides
// to play.
//
//golem:packet configuration serverbound 0x02
type AcknowledgeConfiguration struct{}

// ConfigurationKeepAlive checks that the client is still there.
//
//golem:packet configuration clientbound 0x03
type ConfigurationKeepAlive struct {
	Token int64
}

// ConfigurationKeepAliveReply answers ConfigurationKeepAlive with its token.
//
//golem:packet configuration serverbound 0x03
type ConfigurationKeepAliveReply struct {
	Token int64
}

// ConfigurationPing asks for a ConfigurationPong.
//
//golem:packet configuration clientbound 0x04
type ConfigurationPing struct {
	Token int32
}

// ConfigurationPong answers ConfigurationPing with its token.
//
//golem:packet configuration serverbound 0x04
type ConfigurationPong struct {
	Token int32
}
