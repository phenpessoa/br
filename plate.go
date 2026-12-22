package br

import (
	"database/sql/driver"
	"encoding/binary"
	"errors"
	"math/bits"
	"math/rand/v2"
	"unsafe"
)

// Plate represents a Brazilian vehicle license plate.
type Plate string

// NewPlate creates a new Plate instance from a string representation.
func NewPlate(s string) (Plate, error) {
	plate := Plate(s)
	if !plate.IsValid() {
		return "", ErrInvalidPlate
	}
	return plate, nil
}

// plateRandState holds the state for wyrand used by GeneratePlate.
var plateRandState = rand.Uint64()

// plateAlpha2 packs all 26*26 = 676 uppercase letter pairs into uint16.
var plateAlpha2 = func() (t [1024]uint16) {
	for i := range 26 {
		for j := range 26 {
			t[i*26+j] = uint16('A'+i) | uint16('A'+j)<<8
		}
	}
	return t
}()

// plateL2DashD4 packs all 26*10 = 260 triples [L2, '-', D4] into bits 0..23 of uint32.
var plateL2DashD4 = func() (t [512]uint32) {
	for i := range 26 {
		for j := range 10 {
			t[i*10+j] = uint32('A'+i) | uint32('-')<<8 | uint32('0'+j)<<16
		}
	}
	return t
}()

const plateAlphaNum = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// GeneratePlate generates a pseudo-random valid Plate.
//
// GeneratePlate is optimized for single-goroutine usage and is not safe for
// concurrent calls; use GeneratePlateConcurrent when generating plates from
// multiple goroutines.
func GeneratePlate() Plate {
	// Allocate output buffer upfront so no live values spill across malloc.
	buf := new([8]byte)

	const (
		mask16 = 0xFFFF
		t676   = (1 << 16) % 676
		t260   = (1 << 16) % 260
		t36    = (1 << 16) % 36
		t100   = (1 << 16) % 100
	)

	var i0, i1, i2, i3 uint64
	for {
		plateRandState += 0xa0761d6478bd642f
		hi, lo := bits.Mul64(plateRandState, plateRandState^0xe7037ed1a0b428db)
		r := hi ^ lo

		p0 := (r & mask16) * 676
		p1 := ((r >> 16) & mask16) * 260
		p2 := ((r >> 32) & mask16) * 36
		p3 := (r >> 48) * 100
		if (((p0&mask16)-t676)|((p1&mask16)-t260)|((p2&mask16)-t36)|((p3&mask16)-t100))>>63 != 0 {
			continue
		}
		i0, i1, i2, i3 = p0>>16, p1>>16, p2>>16, p3>>16
		break
	}

	out := uint64(plateAlpha2[i0&1023]) |
		uint64(plateL2DashD4[i1&511])<<16 |
		uint64(plateAlphaNum[i2])<<40 |
		uint64(uint16(cpfGroup3[i3&1023]>>8))<<48

	binary.LittleEndian.PutUint64(buf[:], out)
	return Plate(unsafe.String(&buf[0], 8))
}

// GeneratePlateConcurrent generates a pseudo-random valid Plate and is safe
// for concurrent use from multiple goroutines.
func GeneratePlateConcurrent() Plate {
	buf := new([8]byte)

	const (
		mask16 = 0xFFFF
		t676   = (1 << 16) % 676
		t260   = (1 << 16) % 260
		t36    = (1 << 16) % 36
		t100   = (1 << 16) % 100
	)

	var i0, i1, i2, i3 uint64
	for {
		r := rand.Uint64()

		p0 := (r & mask16) * 676
		p1 := ((r >> 16) & mask16) * 260
		p2 := ((r >> 32) & mask16) * 36
		p3 := (r >> 48) * 100
		if (((p0&mask16)-t676)|((p1&mask16)-t260)|((p2&mask16)-t36)|((p3&mask16)-t100))>>63 != 0 {
			continue
		}
		i0, i1, i2, i3 = p0>>16, p1>>16, p2>>16, p3>>16
		break
	}

	out := uint64(plateAlpha2[i0&1023]) |
		uint64(plateL2DashD4[i1&511])<<16 |
		uint64(plateAlphaNum[i2])<<40 |
		uint64(uint16(cpfGroup3[i3&1023]>>8))<<48

	binary.LittleEndian.PutUint64(buf[:], out)
	return Plate(unsafe.String(&buf[0], 8))
}

// ErrInvalidPlate is an error returned when an invalid license plate is encountered.
var ErrInvalidPlate = errors.New("br: invalid license plate")

// IsValid checks whether the provided license plate is valid based on specific formatting rules.
//
// IsValid will return true if the plate if either a MercoSul or a Brazilian type plate.
//
// The formats accepted are: XXXXXXX, XXX-XXXX, XXX.XXXX
func (p Plate) IsValid() bool {
	var w uint64
	switch len(p) {
	case 8:
		w = load64(string(p))
	case 7:
		s := string(p)
		w = (uint64(load32(s)) & 0x00FFFFFF) | (uint64('-') << 24) | (uint64(load32(s[3:])) << 32)
	default:
		return false
	}

	// Uppercase letter lanes (0, 1, 2, 5) when bit 6 is set; leaves digits and
	// separators untouched.
	up := w &^ ((w & 0x0000400000404040) >> 1)
	u := up & 0x7F7F7F7F7F7F7F7F

	// Single-word SWAR range check across all 8 lanes (zero cross-byte carry
	// because every byte of u <= 0x7F):
	//   lanes 0,1,2:   'A'..'Z' (0x41..0x5A) -> +0x3F, +0x25
	//   lane  3:       '-'..'.' (0x2D..0x2E) -> +0x53, +0x51
	//   lanes 4,5,6,7: '0'..'9' (0x30..0x39) -> +0x50, +0x46
	// Lane 5 also accepts 'A'..'Z' (Mercosul format).
	ok := ((u + 0x50505050533F3F3F) &^ (u + 0x4646464651252525)) |
		(((u + 0x00003F0000000000) &^ (u + 0x0000250000000000)) & 0x0000800000000000)

	return (up|^ok)&0x8080808080808080 == 0
}

// String returns the license plate as an uppercase formatted string.
//
// String always returns the plate in the XXX-XXXX format and in uppercase.
func (p Plate) String() string {
	var w uint64
	isLen8 := len(p) == 8
	if isLen8 {
		w = load64(string(p))
	} else if len(p) == 7 {
		s := string(p)
		w = (uint64(load32(s)) & 0x00FFFFFF) | (uint64('-') << 24) | (uint64(load32(s[3:])) << 32)
	} else {
		return ""
	}

	up := w &^ ((w & 0x0000400000404040) >> 1)
	u := up & 0x7F7F7F7F7F7F7F7F

	ok := ((u + 0x50505050533F3F3F) &^ (u + 0x4646464651252525)) |
		(((u + 0x00003F0000000000) &^ (u + 0x0000250000000000)) & 0x0000800000000000)

	if (up|^ok)&0x8080808080808080 != 0 {
		return ""
	}

	formatted := (up &^ (0xFF << 24)) | (uint64('-') << 24)
	if isLen8 && formatted == w {
		return string(p)
	}

	buf := new([8]byte)
	binary.LittleEndian.PutUint64(buf[:], formatted)
	return unsafe.String(&buf[0], 8)
}

// Value implements the driver.Valuer interface for Plate.
func (p Plate) Value() (driver.Value, error) {
	return p.String(), nil
}
