package engine

import (
	"bytes"
	"strings"
)

var patterns = map[string][]byte{
	"reentrancy":     []byte{0x8b, 0x05, 0x44, 0x55}, // call.value pattern
	"selfdestruct":   []byte{0xff},                   // suicide opcode
	"drain_logic":    []byte{0x33, 0xac, 0x55},       // suspicious withdrawal logic
	"fake_liquidity": []byte{0x00, 0xaa, 0xbb},       // non-fair launch signature
}

func CheckBytecode(code []byte) (string, bool) {
	for name, pattern := range patterns {
		if bytes.Contains(code, pattern) {

			return strings.ToUpper(name), true
		}
	}
	return "STABLE", false
}

type Inspector struct {
	Level int // scan intensity
}

func (i *Inspector) Analyze(payload []byte) float64 {
	if len(payload) == 0 {
		return 0.0 // no data no vibe
	}
	// just a simple score for now
	return 0.95
}
