// Package packets is where the versions of the game are. Each version of the
// protocol is a package beside this file, and Get finds one by its number.
package packets

import (
	"github.com/lrnxzz/golem/core/packet"
	"github.com/lrnxzz/golem/packets/v765"
)

// versions is every version this module has.
var versions = []*packet.Version{
	v765.Version,
}

// Get finds a version by the number of its protocol.
func Get(number int32) (*packet.Version, bool) {
	for _, version := range versions {
		if version.Number == number {
			return version, true
		}
	}

	return nil, false
}
