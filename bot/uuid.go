package bot

import (
	"crypto/md5"
	"uuid"
)

// offlineUUID is the UUID a server in offline mode gives to a name: the MD5 of
// "OfflinePlayer:" and the name, marked as a version 3 UUID.
func offlineUUID(name string) uuid.UUID {
	sum := md5.Sum([]byte("OfflinePlayer:" + name))

	version := sum[6] & 0x0f
	sum[6] = version | 0x30

	variant := sum[8] & 0x3f
	sum[8] = variant | 0x80

	return sum
}
