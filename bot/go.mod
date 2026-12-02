module github.com/lrnxzz/golem/bot

go 1.27

require (
	github.com/lrnxzz/golem/core v0.0.0
	github.com/lrnxzz/golem/packets v0.0.0
)

replace (
	github.com/lrnxzz/golem/core => ../core
	github.com/lrnxzz/golem/packets => ../packets
)
