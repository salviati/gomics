// Copyright (c) 2013-2025 Utkan Güngördü <utkan@freeconsole.org>
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

package archive

import (
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

// writeHostileZip builds a minimal, structurally valid CBZ whose single .jpg
// entry declares UncompressedSize64 = 2^64-1 in its zip64 extra field while
// carrying 4 real bytes. NewZip and Load must survive it.
func writeHostileZip(t *testing.T, path string) {
	t.Helper()
	var b []byte
	var le16 = func(v uint16) { b = append(b, byte(v), byte(v>>8)) }
	var le32 = func(v uint32) { b = append(b, byte(v), byte(v>>8), byte(v>>16), byte(v>>24)) }
	var le64 = func(v uint64) {
		for i := 0; i < 8; i++ {
			b = append(b, byte(v>>(8*uint(i))))
		}
	}
	name := "page000.jpg"
	content := []byte{0xFF, 0xD8, 0xFF, 0xD9}
	crc := crc32.ChecksumIEEE(content)

	le32(0x04034b50) // local file header
	le16(45)
	le16(0)
	le16(0) // stored
	le16(0)
	le16(0x21)
	le32(crc)
	le32(0xFFFFFFFF)
	le32(0xFFFFFFFF)
	le16(uint16(len(name)))
	le16(20)
	b = append(b, name...)
	le16(0x0001)
	le16(16)
	le64(uint64(len(content)))
	le64(uint64(len(content)))
	b = append(b, content...)

	cdOffset := uint32(len(b))
	le32(0x02014b50) // central directory header
	le16(45)
	le16(45)
	le16(0)
	le16(0)
	le16(0)
	le16(0x21)
	le32(crc)
	le32(0xFFFFFFFF)
	le32(0xFFFFFFFF)
	le16(uint16(len(name)))
	le16(20)
	le16(0)
	le16(0)
	le16(0)
	le32(0)
	le32(cdOffset)
	b = append(b, name...)
	le16(0x0001)
	le16(16)
	le64(^uint64(0)) // the lie: uncompressed = 2^64-1
	le64(uint64(len(content)))

	le32(0x06054b50) // end of central directory
	le16(0)
	le16(0)
	le16(1)
	le16(1)
	le32(uint32(len(b)) - cdOffset)
	le32(cdOffset)
	le16(0)

	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// A hostile header must produce an error, never a panic. Before the size cap
// this crashed in make(): the entry claims 2^64-1 uncompressed bytes.
func TestZipLoadHostileDeclaredSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hostile.cbz")
	writeHostileZip(t, path)
	ar, err := NewZip(path)
	if err != nil {
		t.Fatalf("NewZip: %v", err)
	}
	defer ar.Close()
	if _, err := ar.Load(0, false); err != nil {
		t.Logf("bounded error as expected: %v", err)
	}
}
