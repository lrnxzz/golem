package errs

import (
	"fmt"
	"strings"
)

const (
	// dumpRow is how many bytes a row shows.
	dumpRow = 16

	// dumpIndent is the columns a row spends before its first byte.
	dumpIndent = len("  0000  ")

	// dumpByte is the columns a byte takes: two digits and a space.
	dumpByte = len("00 ")
)

// dump writes the row of payload that holds the byte at mark and the rows
// next to it, with that byte underlined.
func dump(b *strings.Builder, payload []byte, mark int) {
	mark = max(mark, 0)
	mark = min(mark, len(payload))

	marked := mark / dumpRow
	column := mark % dumpRow

	before := marked - 1
	after := marked + 1

	for row := before; row <= after; row++ {
		data := rowBytes(payload, row)
		if len(data) == 0 && row != marked {
			continue
		}

		address := row * dumpRow
		fmt.Fprintf(b, "  %04x  % x\n", address, data)

		if row == marked {
			underline(b, column)
		}
	}
}

// rowBytes is the bytes of payload on a row, and nil for a row outside of it.
func rowBytes(payload []byte, row int) []byte {
	start := row * dumpRow
	if start < 0 || start >= len(payload) {
		return nil
	}

	end := start + dumpRow
	end = min(end, len(payload))

	return payload[start:end]
}

// underline marks the byte in a column of the row written just before.
func underline(b *strings.Builder, column int) {
	offset := dumpByte * column
	width := dumpIndent + offset
	indent := strings.Repeat(" ", width)

	b.WriteString(indent)
	b.WriteString("^^\n")
}
