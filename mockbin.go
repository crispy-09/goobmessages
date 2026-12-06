package main

import (
	"bytes"
	"encoding/binary"
)

func binaryWrite(b *bytes.Buffer, v any) error { return binary.Write(b, binary.LittleEndian, v) }
