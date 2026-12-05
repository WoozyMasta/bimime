// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/bimime

package bimime

import (
	"bytes"
	"encoding/binary"
)

const (
	// bisignMaxKeyName bounds the name before its NUL terminator.
	bisignMaxKeyName = 1024
	// bisignMinKeyBits is the smallest modulus width accepted by the BI key reader.
	bisignMinKeyBits = 512
	// bisignMaxKeyBits is the largest modulus width accepted by the BI key reader.
	bisignMaxKeyBits = 16384

	// bisignKeyHeaderSize covers the block length and five public-key header words.
	bisignKeyHeaderSize = 24
	// bisignSignatureOverhead covers the three block lengths and the version.
	bisignSignatureOverhead = 16
	// bisignMinSize includes the name terminator, modulus and three signature blocks.
	bisignMinSize = 1 + bisignKeyHeaderSize + 4*(bisignMinKeyBits/8) + bisignSignatureOverhead
	// bisignProbePrefixSize includes one byte beyond the largest supported frame
	// so truncating a caller's prefix cannot hide trailing data.
	bisignProbePrefixSize = bisignMaxKeyName + 1 + bisignKeyHeaderSize + 4*(bisignMaxKeyBits/8) + bisignSignatureOverhead + 1
)

// refineSIG adds BISIGN content evidence to the path result when framing matches.
func refineSIG(result *Result, path *registryRecord, prefix []byte) {
	if !matchesBISIGN(prefix) {
		return
	}

	content := builtinRegistry.byID["bi.sign.bisign"]
	result.ByContent = content.typ.ID
	result.ContentSource = ContentSourceStructure
	resolveEvidence(result, path, true, &content, true)
}

// matchesBISIGN checks the BI signature framing without parsing RSA values.
func matchesBISIGN(prefix []byte) bool {
	if len(prefix) < bisignMinSize {
		return false
	}

	nameEnd := bytes.IndexByte(prefix[:min(len(prefix), bisignMaxKeyName+1)], 0)
	if nameEnd < 0 {
		return false
	}

	key := prefix[nameEnd+1:]
	if len(key) < bisignKeyHeaderSize ||
		string(key[4:16]) != "\x06\x02\x00\x00\x00\x24\x00\x00RSA1" {
		return false
	}

	keyBits := binary.LittleEndian.Uint32(key[16:20])
	if keyBits < bisignMinKeyBits ||
		keyBits > bisignMaxKeyBits ||
		keyBits&(keyBits-1) != 0 ||
		int(binary.LittleEndian.Uint32(key[20:24])) <= 1 {
		return false
	}

	keySize := int(keyBits / 8)
	keyEnd := bisignKeyHeaderSize + keySize

	// The little-endian modulus must have the declared bit length.
	if binary.LittleEndian.Uint32(key[:4]) != uint32(keyEnd-4) ||
		len(key) != keyEnd+3*keySize+bisignSignatureOverhead ||
		key[keyEnd-1]&0x80 == 0 {
		return false
	}

	// The version follows the first signature block.
	blockSize := 4 + keySize
	first := key[keyEnd:]
	second := first[blockSize+4:]
	third := second[blockSize:]
	version := binary.LittleEndian.Uint32(first[blockSize:])

	return version >= 1 && version <= 3 &&
		binary.LittleEndian.Uint32(first) == uint32(keySize) &&
		binary.LittleEndian.Uint32(second) == uint32(keySize) &&
		binary.LittleEndian.Uint32(third) == uint32(keySize)
}
