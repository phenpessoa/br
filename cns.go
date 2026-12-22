package br

import (
	"database/sql/driver"
	"encoding/binary"
	"errors"
	"math/bits"
	"math/rand/v2"
	"unsafe"
)

// CNS represents a Brazilian CNS.
type CNS string

// NewCNS creates a new CNS instance from a string representation.
//
// It verifies the CNS's validity using checksum digits.
func NewCNS(s string) (CNS, error) {
	cns := CNS(s)
	if !cns.IsValid() {
		return "", ErrInvalidCNS
	}
	return cns, nil
}

// cnsRandState holds the state for wyrand used by GenerateCNS.
var cnsRandState = rand.Uint64()

// cnsFirst3 packs for each of the 500 valid 3-digit CNS prefixes (first digit
// in {1,2,7,8,9}, followed by two digits 00..99):
//   - bits  0..31: ASCII bytes [d0+'0', d1+'0', d2+'0', ' ']
//   - bits 32..47: weighted sum 15*d0 + 14*d1 + 13*d2
//
// Sized to 512 so masking with &511 eliminates bounds checks.
var cnsFirst3 = func() (t [512]uint64) {
	firsts := [5]uint64{1, 2, 7, 8, 9}
	idx := 0
	for _, d0 := range firsts {
		for d1 := range uint64(10) {
			for d2 := range uint64(10) {
				ascii := (d0 + '0') | (d1+'0')<<8 | (d2+'0')<<16 | uint64(' ')<<24
				ws := 15*d0 + 14*d1 + 13*d2
				t[idx] = ascii | ws<<32
				idx++
			}
		}
	}
	return t
}()

// cnsTail maps sum % 11 (where sum is the weighted sum of the first 11 digits
// with weights 15..5) to the packed 4-byte suffix "00XY" that makes the full
// 15-digit CNS checksum divisible by 11.
var cnsTail = [11]uint32{
	uint32('0') | uint32('0')<<8 | uint32('0')<<16 | uint32('0')<<24, // r=0 -> 0000
	uint32('0') | uint32('0')<<8 | uint32('1')<<16 | uint32('8')<<24, // r=1 -> 0018
	uint32('0') | uint32('0')<<8 | uint32('0')<<16 | uint32('9')<<24, // r=2 -> 0009
	uint32('0') | uint32('0')<<8 | uint32('0')<<16 | uint32('8')<<24, // r=3 -> 0008
	uint32('0') | uint32('0')<<8 | uint32('0')<<16 | uint32('7')<<24, // r=4 -> 0007
	uint32('0') | uint32('0')<<8 | uint32('0')<<16 | uint32('6')<<24, // r=5 -> 0006
	uint32('0') | uint32('0')<<8 | uint32('0')<<16 | uint32('5')<<24, // r=6 -> 0005
	uint32('0') | uint32('0')<<8 | uint32('0')<<16 | uint32('4')<<24, // r=7 -> 0004
	uint32('0') | uint32('0')<<8 | uint32('0')<<16 | uint32('3')<<24, // r=8 -> 0003
	uint32('0') | uint32('0')<<8 | uint32('0')<<16 | uint32('2')<<24, // r=9 -> 0002
	uint32('0') | uint32('0')<<8 | uint32('0')<<16 | uint32('1')<<24, // r=10 -> 0001
}

// GenerateCNS generates a pseudo-random valid CNS.
//
// GenerateCNS is optimized for single-goroutine usage and is not safe for
// concurrent calls; use GenerateCNSConcurrent when generating CNS numbers from
// multiple goroutines.
func GenerateCNS() CNS {
	// Allocate output buffer upfront so no live values spill across malloc.
	buf := new([18]byte)

	// Split one 64-bit random word into four 16-bit fields for exact Lemire
	// sampling: g0 in [0,500), g1 in [0,1000), g2 in [0,1000), g3 in [0,100).
	const (
		mask16 = 0xFFFF
		t500   = (1 << 16) % 500
		t1000  = (1 << 16) % 1000
		t100   = (1 << 16) % 100
	)

	var g0, g1, g2, g3 uint64
	for {
		cnsRandState += 0xa0761d6478bd642f
		hi, lo := bits.Mul64(cnsRandState, cnsRandState^0xe7037ed1a0b428db)
		r := hi ^ lo

		p0 := (r & mask16) * 500
		p1 := ((r >> 16) & mask16) * 1000
		p2 := ((r >> 32) & mask16) * 1000
		p3 := (r >> 48) * 100
		if (((p0&mask16)-t500)|((p1&mask16)-t1000)|((p2&mask16)-t1000)|((p3&mask16)-t100))>>63 != 0 {
			continue
		}
		g0, g1, g2, g3 = p0>>16, p1>>16, p2>>16, p3>>16
		break
	}

	e0 := cnsFirst3[g0&511]
	e1 := cpfGroup3[g1&1023]
	e2 := cpfGroup3[g2&1023]
	e3 := cpfGroup3[g3&1023] // g3 in 0..99 => digits 0, d9, d10; bytes 1..2 are d9, d10

	// Write "XXX XXXX XXXX " (bytes 0..13):
	//   0..3:  d0 d1 d2 ' '
	//   4..7:  d3 d4 d5 d6
	//   8:     ' '
	//   9..12: d7 d8 d9 d10
	//   13:    ' '
	binary.LittleEndian.PutUint32(buf[0:4], uint32(e0))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(e1))
	buf[7] = byte(e2)
	buf[8] = ' '
	binary.LittleEndian.PutUint16(buf[9:11], uint16(e2>>8))
	binary.LittleEndian.PutUint16(buf[11:13], uint16(e3>>8))
	buf[13] = ' '

	// Compute weighted sum of the first 11 digits with weights 15..5:
	//   d0..d2:  e0 >> 32
	//   d3..d5 (weights 12,11,10): ws1 + 8*ds1  (since ws = 4a+3b+2c, ds = a+b+c)
	//   d6..d8 (weights  9, 8, 7): ws2 + 5*ds2
	//   d9..d10 (weights 6, 5; e3 has a=0, b=d9, c=d10):
	//            ws3 = 3*d9 + 2*d10, ds3 = d9 + d10 => ws3 + 3*ds3 = 6*d9 + 5*d10
	ds1 := (e1 >> 32) & 0xFF
	ws1 := e1 >> 40
	ds2 := (e2 >> 32) & 0xFF
	ws2 := e2 >> 40
	ds3 := (e3 >> 32) & 0xFF
	ws3 := e3 >> 40

	sum := (e0 >> 32) + ws1 + 8*ds1 + ws2 + 5*ds2 + ws3 + 3*ds3
	binary.LittleEndian.PutUint32(buf[14:18], cnsTail[uint32(sum)%11])
	return CNS(unsafe.String(&buf[0], 18))
}

// GenerateCNSConcurrent generates a pseudo-random valid CNS and is safe for
// concurrent use from multiple goroutines.
func GenerateCNSConcurrent() CNS {
	buf := new([18]byte)

	const (
		mask16 = 0xFFFF
		t500   = (1 << 16) % 500
		t1000  = (1 << 16) % 1000
		t100   = (1 << 16) % 100
	)

	var g0, g1, g2, g3 uint64
	for {
		r := rand.Uint64()

		p0 := (r & mask16) * 500
		p1 := ((r >> 16) & mask16) * 1000
		p2 := ((r >> 32) & mask16) * 1000
		p3 := (r >> 48) * 100
		if (((p0&mask16)-t500)|((p1&mask16)-t1000)|((p2&mask16)-t1000)|((p3&mask16)-t100))>>63 != 0 {
			continue
		}
		g0, g1, g2, g3 = p0>>16, p1>>16, p2>>16, p3>>16
		break
	}

	e0 := cnsFirst3[g0&511]
	e1 := cpfGroup3[g1&1023]
	e2 := cpfGroup3[g2&1023]
	e3 := cpfGroup3[g3&1023]

	binary.LittleEndian.PutUint32(buf[0:4], uint32(e0))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(e1))
	buf[7] = byte(e2)
	buf[8] = ' '
	binary.LittleEndian.PutUint16(buf[9:11], uint16(e2>>8))
	binary.LittleEndian.PutUint16(buf[11:13], uint16(e3>>8))
	buf[13] = ' '

	ds1 := (e1 >> 32) & 0xFF
	ws1 := e1 >> 40
	ds2 := (e2 >> 32) & 0xFF
	ws2 := e2 >> 40
	ds3 := (e3 >> 32) & 0xFF
	ws3 := e3 >> 40

	sum := (e0 >> 32) + ws1 + 8*ds1 + ws2 + 5*ds2 + ws3 + 3*ds3
	binary.LittleEndian.PutUint32(buf[14:18], cnsTail[uint32(sum)%11])
	return CNS(unsafe.String(&buf[0], 18))
}

// ErrInvalidCNS is an error returned when an invalid CNS is encountered.
var ErrInvalidCNS = errors.New("br: invalid cns")

// cnsValidFirstMask has bits set for valid leading CNS digits: 1, 2, 7, 8, 9.
const cnsValidFirstMask = 1<<1 | 1<<2 | 1<<7 | 1<<8 | 1<<9

// IsValid checks whether the provided CNS is valid based on its checksum digits.
func (cns CNS) IsValid() bool {
	switch len(cns) {
	case 15:
		s := string(cns)
		lo := load64(s)     // d0..d7
		hi := load64(s[7:]) // d7..d14

		v0 := lo ^ 0x3030303030303030
		v1 := hi ^ 0x3030303030303030
		if (v0|(v0+0x0606060606060606)|v1|(v1+0x0606060606060606))&0xF0F0F0F0F0F0F0F0 != 0 {
			return false
		}
		if (cnsValidFirstMask>>(v0&0x0F))&1 == 0 {
			return false
		}

		// w0 + 8*d0 = 15*d0 + 14*d1 + 13*d2 + 12*d3 + 11*d4 + 10*d5 + 9*d6 + 8*d7
		// w1        = 7*d8 + 6*d9 + 5*d10 + 4*d11 + 3*d12 + 2*d13 + 1*d14
		w0 := (v0 * 0x0706050403020100) >> 56
		d0 := (v0 * 0x0101010101010101) >> 56
		w1 := (v1 * 0x0007060504030201) >> 56
		return uint32(w0+8*d0+w1)%11 == 0

	case 18:
		s := string(cns)
		w0 := load64(s)      // d0 d1 d2 ' ' d3 d4 d5 d6
		w1 := load64(s[8:])  // ' ' d7 d8 d9 d10 ' ' d11 d12
		w2 := load32(s[14:]) // d11 d12 d13 d14

		v0 := w0 ^ 0x3030303020303030
		v1 := w1 ^ 0x3030203030303020
		v2 := w2 ^ 0x30303030
		if (v0|(v0+0x060606060F060606)|v1|(v1+0x06060F060606060F)|uint64(v2|(v2+0x06060606)))&0xF0F0F0F0F0F0F0F0 != 0 {
			return false
		}
		if (cnsValidFirstMask>>(v0&0x0F))&1 == 0 {
			return false
		}

		// sw0 + 9*sd0 = 15*d0 + 14*d1 + 13*d2 + 12*d3 + 11*d4 + 10*d5 + 9*d6
		// s1          = 8*d7 + 7*d8 + 6*d9 + 5*d10
		// s2          = 4*d11 + 3*d12 + 2*d13 + 1*d14
		sw0 := (v0 * 0x0605040003020100) >> 56
		sd0 := (v0 * 0x0101010101010101) >> 56
		s1 := (v1 * 0x0008070605000000) >> 56
		s2 := (v2 * 0x04030201) >> 24
		return uint32(sw0+9*sd0+s1+uint64(s2))%11 == 0

	default:
		return false
	}
}

// String returns the CNS formatted as XXX XXXX XXXX XXXX.
func (cns CNS) String() string {
	switch len(cns) {
	case 18:
		s := string(cns)
		w0 := load64(s)
		w1 := load64(s[8:])
		w2 := load32(s[14:])

		v0 := w0 ^ 0x3030303020303030
		v1 := w1 ^ 0x3030203030303020
		v2 := w2 ^ 0x30303030
		if (v0|(v0+0x060606060F060606)|v1|(v1+0x06060F060606060F)|uint64(v2|(v2+0x06060606)))&0xF0F0F0F0F0F0F0F0 != 0 {
			return ""
		}
		if (cnsValidFirstMask>>(v0&0x0F))&1 == 0 {
			return ""
		}

		sw0 := (v0 * 0x0605040003020100) >> 56
		sd0 := (v0 * 0x0101010101010101) >> 56
		s1 := (v1 * 0x0008070605000000) >> 56
		s2 := (v2 * 0x04030201) >> 24
		if uint32(sw0+9*sd0+s1+uint64(s2))%11 != 0 {
			return ""
		}
		return s

	case 15:
		s := string(cns)
		lo := load64(s)
		hi := load64(s[7:])

		v0 := lo ^ 0x3030303030303030
		v1 := hi ^ 0x3030303030303030
		if (v0|(v0+0x0606060606060606)|v1|(v1+0x0606060606060606))&0xF0F0F0F0F0F0F0F0 != 0 {
			return ""
		}
		if (cnsValidFirstMask>>(v0&0x0F))&1 == 0 {
			return ""
		}

		w0 := (v0 * 0x0706050403020100) >> 56
		d0 := (v0 * 0x0101010101010101) >> 56
		w1 := (v1 * 0x0007060504030201) >> 56
		if uint32(w0+8*d0+w1)%11 != 0 {
			return ""
		}

		buf := new([18]byte)
		binary.LittleEndian.PutUint32(buf[0:4], uint32(lo))
		buf[3] = ' '
		binary.LittleEndian.PutUint32(buf[4:8], uint32(lo>>24))
		buf[8] = ' '
		binary.LittleEndian.PutUint32(buf[9:13], uint32(hi))
		buf[13] = ' '
		binary.LittleEndian.PutUint32(buf[14:18], uint32(hi>>32))
		return unsafe.String(&buf[0], 18)

	default:
		return ""
	}
}

// Value implements the driver.Valuer interface for CNS.
func (cns CNS) Value() (driver.Value, error) {
	return cns.String(), nil
}
