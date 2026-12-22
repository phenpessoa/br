package br

import (
	"encoding/binary"
	"errors"
	"math/bits"
	"math/rand/v2"
	"unsafe"
)

// CNH represents a Brazilian driver's license number.
type CNH string

// NewCNH creates a new CNH instance from a string representation.
//
// It verifies the CNH's validity using checksum digits.
func NewCNH(s string) (CNH, error) {
	cnh := CNH(s)
	if !cnh.IsValid() {
		return "", ErrInvalidCNH
	}
	return cnh, nil
}

// cnhRandState holds the state for wyrand used by GenerateCNH.
var cnhRandState = rand.Uint64()

// GenerateCNH generates a pseudo-random valid CNH.
//
// GenerateCNH is optimized for single-goroutine usage and is not safe for
// concurrent calls; use GenerateCNHConcurrent when generating CNHs from
// multiple goroutines.
func GenerateCNH() CNH {
	// Allocate output buffer upfront so no live values spill across malloc.
	buf := new([11]byte)

	const (
		mask21 = (1 << 21) - 1
		thresh = (1 << 21) % 1000
	)

	var g0, g1, g2 uint64
	for {
		cnhRandState += 0xa0761d6478bd642f
		hi, lo := bits.Mul64(cnhRandState, cnhRandState^0xe7037ed1a0b428db)
		r := hi ^ lo

		p0 := (r & mask21) * 1000
		p1 := ((r >> 21) & mask21) * 1000
		p2 := ((r >> 42) & mask21) * 1000
		if (((p0&mask21)-thresh)|((p1&mask21)-thresh)|((p2&mask21)-thresh))>>63 != 0 {
			continue
		}
		g0, g1, g2 = p0>>21, p1>>21, p2>>21
		break
	}

	e0 := cpfGroup3[g0&1023]
	e1 := cpfGroup3[g1&1023]
	e2 := cpfGroup3[g2&1023]

	// Each 4-byte store overwrites the trailing '.' of the previous group.
	binary.LittleEndian.PutUint32(buf[0:4], uint32(e0))
	binary.LittleEndian.PutUint32(buf[3:7], uint32(e1))
	binary.LittleEndian.PutUint32(buf[6:10], uint32(e2))

	// cpfGroup3 packs ds = a+b+c (bits 32..39) and ws = 4*a+3*b+2*c (bits 40..47).
	// For CNH weights [2,3,4], [5,6,7], [8,9,10]:
	//   2*a+3*b+4*c = 6*ds - ws, so sum1 = 6*ds0 + 9*ds1 + 12*ds2 - (ws0+ws1+ws2)
	//                                    = 6*ds + 3*(ds1 + 2*ds2) - ws.
	s := (e0 >> 32) + (e1 >> 32) + (e2 >> 32)
	ds := s & 0xFF
	ws := s >> 8
	ds1 := (e1 >> 32) & 0xFF
	ds2 := (e2 >> 32) & 0xFF

	sum1 := 6*ds + 3*(ds1+2*ds2) - ws
	c1 := uint64(cpfCheckDigit[sum1&1023])
	sum2 := sum1 + ds + 2*c1
	c2 := uint64(cpfCheckDigit[sum2&1023])

	buf[9] = byte(c1) + '0'
	buf[10] = byte(c2) + '0'
	return CNH(unsafe.String(&buf[0], 11))
}

// GenerateCNHConcurrent generates a pseudo-random valid CNH and is safe for
// concurrent use from multiple goroutines.
func GenerateCNHConcurrent() CNH {
	buf := new([11]byte)

	const (
		mask21 = (1 << 21) - 1
		thresh = (1 << 21) % 1000
	)

	var g0, g1, g2 uint64
	for {
		r := rand.Uint64()

		p0 := (r & mask21) * 1000
		p1 := ((r >> 21) & mask21) * 1000
		p2 := ((r >> 42) & mask21) * 1000
		if (((p0&mask21)-thresh)|((p1&mask21)-thresh)|((p2&mask21)-thresh))>>63 != 0 {
			continue
		}
		g0, g1, g2 = p0>>21, p1>>21, p2>>21
		break
	}

	e0 := cpfGroup3[g0&1023]
	e1 := cpfGroup3[g1&1023]
	e2 := cpfGroup3[g2&1023]

	binary.LittleEndian.PutUint32(buf[0:4], uint32(e0))
	binary.LittleEndian.PutUint32(buf[3:7], uint32(e1))
	binary.LittleEndian.PutUint32(buf[6:10], uint32(e2))

	s := (e0 >> 32) + (e1 >> 32) + (e2 >> 32)
	ds := s & 0xFF
	ws := s >> 8
	ds1 := (e1 >> 32) & 0xFF
	ds2 := (e2 >> 32) & 0xFF

	sum1 := 6*ds + 3*(ds1+2*ds2) - ws
	c1 := uint64(cpfCheckDigit[sum1&1023])
	sum2 := sum1 + ds + 2*c1
	c2 := uint64(cpfCheckDigit[sum2&1023])

	buf[9] = byte(c1) + '0'
	buf[10] = byte(c2) + '0'
	return CNH(unsafe.String(&buf[0], 11))
}

// ErrInvalidCNH is an error returned when an invalid CNH is encountered.
var ErrInvalidCNH = errors.New("br: invalid cnh")

// IsValid checks whether the provided CNH is valid based on its checksum digits.
func (cnh CNH) IsValid() bool {
	if len(cnh) != 11 {
		return false
	}

	s := string(cnh)
	lo := load64(s)
	hi := load32(s[7:])

	v := lo ^ 0x3030303030303030
	h := hi ^ 0x30303030
	if (v|(v+0x0606060606060606)|uint64(h|(h+0x06060606)))&0xF0F0F0F0F0F0F0F0 != 0 {
		return false
	}

	// Byte 7 of v * 0x0001020304050607 is d1 + 2*d2 + 3*d3 + 4*d4 + 5*d5 + 6*d6 + 7*d7
	// (max 252 < 256, zero cross-byte carry). Adding 2*d gives weights 2..9 on d0..d7.
	w := (v * 0x0001020304050607) >> 56
	d := (v * 0x0101010101010101) >> 56
	d8 := uint64((h >> 8) & 0x0F)
	d9 := uint64((h >> 16) & 0x0F)

	// sum2 = sum1 + (d0+..+d8) + 2*d9 = w + 3*d + 11*d8 + 2*d9 ≡ w + 3*d + 2*d9 (mod 11).
	sum1 := w + 2*d + 10*d8
	sum2 := w + 3*d + 2*d9

	e1 := uint64(cpfCheckDigit[sum1&1023])
	e2 := uint64(cpfCheckDigit[sum2&1023])
	return uint64(h>>16) == e1|e2<<8
}

// String returns the string representation of CNH.
func (cnh CNH) String() string {
	if len(cnh) != 11 {
		return ""
	}

	s := string(cnh)
	lo := load64(s)
	hi := load32(s[7:])

	v := lo ^ 0x3030303030303030
	h := hi ^ 0x30303030
	if (v|(v+0x0606060606060606)|uint64(h|(h+0x06060606)))&0xF0F0F0F0F0F0F0F0 != 0 {
		return ""
	}

	w := (v * 0x0001020304050607) >> 56
	d := (v * 0x0101010101010101) >> 56
	d8 := uint64((h >> 8) & 0x0F)
	d9 := uint64((h >> 16) & 0x0F)

	sum1 := w + 2*d + 10*d8
	sum2 := w + 3*d + 2*d9

	e1 := uint64(cpfCheckDigit[sum1&1023])
	e2 := uint64(cpfCheckDigit[sum2&1023])
	if uint64(h>>16) != e1|e2<<8 {
		return ""
	}
	return s
}
