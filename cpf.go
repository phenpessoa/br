package br

import (
	"database/sql/driver"
	"encoding/binary"
	"errors"
	"math/bits"
	"math/rand/v2"
	"unsafe"
)

// CPF represents a Brazilian CPF.
type CPF string

// NewCPF creates a new CPF instance from a string representation.
//
// It verifies the CPF's validity using checksum digits and rejects CPFs whose
// digits are all the same.
func NewCPF(s string) (CPF, error) {
	cpf := CPF(s)
	if !cpf.IsValid() {
		return "", ErrInvalidCPF
	}
	return cpf, nil
}

// cpfRandState holds the state for wyrand used by GenerateCPF.
var cpfRandState = rand.Uint64()

// cpfGroup3 packs for each 3-digit value g = 100*a + 10*b + c in [0, 999]:
//   - bits  0..31: ASCII bytes [a+'0', b+'0', c+'0', '.']
//   - bits 32..39: digit sum       ds = a + b + c       (0..27)
//   - bits 40..47: weighted sum    ws = 4*a + 3*b + 2*c (0..81)
//
// Sized to 1024 so masking with &1023 eliminates bounds checks.
var cpfGroup3 = func() (t [1024]uint64) {
	for g := range uint64(1000) {
		a := g / 100
		b := (g / 10) % 10
		c := g % 10
		ascii := (a + '0') | (b+'0')<<8 | (c+'0')<<16 | uint64('.')<<24
		ds := a + b + c
		ws := 4*a + 3*b + 2*c
		t[g] = ascii | ds<<32 | ws<<40
	}
	return t
}()

// GenerateCPF generates a pseudo-random valid CPF.
//
// GenerateCPF is optimized for single-goroutine usage and is not safe for
// concurrent calls; use GenerateCPFConcurrent when generating CPFs from
// multiple goroutines.
func GenerateCPF() CPF {
	// Allocate output buffer upfront so no live values spill across malloc.
	buf := new([14]byte)

	// Generate three independent uniform 3-digit groups in [0, 1000) from a
	// single 64-bit random word using 21-bit Lemire rejection (2^21 % 1000 = 152,
	// rejection probability < 0.022% per triple).
	const (
		mask21 = (1 << 21) - 1
		thresh = (1 << 21) % 1000
	)

	var g0, g1, g2 uint64
	for {
		// wyrand (Wang Yi): passes BigCrush and PractRand.
		cpfRandState += 0xa0761d6478bd642f
		hi, lo := bits.Mul64(cpfRandState, cpfRandState^0xe7037ed1a0b428db)
		r := hi ^ lo

		p0 := (r & mask21) * 1000
		p1 := ((r >> 21) & mask21) * 1000
		p2 := ((r >> 42) & mask21) * 1000
		if (((p0&mask21)-thresh)|((p1&mask21)-thresh)|((p2&mask21)-thresh))>>63 != 0 {
			continue
		}

		g0 = p0 >> 21
		g1 = p1 >> 21
		g2 = p2 >> 21
		if (g0^g1)|(g1^g2) == 0 && g0%111 == 0 {
			continue
		}
		break
	}

	e0 := cpfGroup3[g0&1023]
	e1 := cpfGroup3[g1&1023]
	e2 := cpfGroup3[g2&1023]

	binary.LittleEndian.PutUint32(buf[0:4], uint32(e0))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(e1))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(e2)^('.'^'-')<<24)

	// Upper 32 bits of each entry hold ds (byte 0, max 27) and ws (byte 1, max 81).
	// Adding all three cannot overflow either byte lane (max 81 and 243).
	s := (e0 >> 32) + (e1 >> 32) + (e2 >> 32)
	ds0 := (e0 >> 32) & 0xFF
	ds1 := (e1 >> 32) & 0xFF

	// sum1 = (10*d0+9*d1+8*d2) + (7*d3+6*d4+5*d5) + (4*d6+3*d7+2*d8)
	//      = ws + 6*ds0 + 3*ds1
	sum1 := (s >> 8) + 6*ds0 + 3*ds1
	c1 := uint64(cpfCheckDigit[sum1&1023])
	sum2 := sum1 + (s & 0xFF) + 2*c1
	c2 := uint64(cpfCheckDigit[sum2&1023])

	buf[12] = byte(c1) + '0'
	buf[13] = byte(c2) + '0'
	return CPF(unsafe.String(&buf[0], 14))
}

// GenerateCPFConcurrent generates a pseudo-random valid CPF and is safe for
// concurrent use from multiple goroutines.
func GenerateCPFConcurrent() CPF {
	buf := new([14]byte)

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

		g0 = p0 >> 21
		g1 = p1 >> 21
		g2 = p2 >> 21
		if (g0^g1)|(g1^g2) == 0 && g0%111 == 0 {
			continue
		}
		break
	}

	e0 := cpfGroup3[g0&1023]
	e1 := cpfGroup3[g1&1023]
	e2 := cpfGroup3[g2&1023]

	binary.LittleEndian.PutUint32(buf[0:4], uint32(e0))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(e1))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(e2)^('.'^'-')<<24)

	s := (e0 >> 32) + (e1 >> 32) + (e2 >> 32)
	ds0 := (e0 >> 32) & 0xFF
	ds1 := (e1 >> 32) & 0xFF

	sum1 := (s >> 8) + 6*ds0 + 3*ds1
	c1 := uint64(cpfCheckDigit[sum1&1023])
	sum2 := sum1 + (s & 0xFF) + 2*c1
	c2 := uint64(cpfCheckDigit[sum2&1023])

	buf[12] = byte(c1) + '0'
	buf[13] = byte(c2) + '0'
	return CPF(unsafe.String(&buf[0], 14))
}

func cpfFromBase(v uint32) CPF {
	buf := new([14]byte)

	g0 := uint64(v / 1_000_000)
	rem := v - uint32(g0)*1_000_000
	g1 := uint64(rem / 1_000)
	g2 := uint64(rem - uint32(g1)*1_000)

	e0 := cpfGroup3[g0&1023]
	e1 := cpfGroup3[g1&1023]
	e2 := cpfGroup3[g2&1023]

	binary.LittleEndian.PutUint32(buf[0:4], uint32(e0))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(e1))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(e2)^('.'^'-')<<24)

	s := (e0 >> 32) + (e1 >> 32) + (e2 >> 32)
	ds0 := (e0 >> 32) & 0xFF
	ds1 := (e1 >> 32) & 0xFF

	sum1 := (s >> 8) + 6*ds0 + 3*ds1
	c1 := uint64(cpfCheckDigit[sum1&1023])
	sum2 := sum1 + (s & 0xFF) + 2*c1
	c2 := uint64(cpfCheckDigit[sum2&1023])

	buf[12] = byte(c1) + '0'
	buf[13] = byte(c2) + '0'
	return CPF(unsafe.String(&buf[0], 14))
}

// ErrInvalidCPF is an error returned when an invalid CPF is encountered.
var ErrInvalidCPF = errors.New("br: invalid cpf")

// cpfCheckDigit maps sum in [0, 1023] to its CPF check digit:
// 0 if sum%11 < 2, else 11 - sum%11.
// Sized to a power of two (1024) so masking with &1023 eliminates bounds checks
// and keeps IsValid a zero-frame leaf function; only indices [0, 585] are used.
var cpfCheckDigit = func() (t [1024]byte) {
	for i := range t {
		if r := i % 11; r >= 2 {
			t[i] = byte(11 - r)
		}
	}
	return t
}()

// IsValid checks whether the provided CPF is valid based on its checksum
// digits.
//
// CPFs whose digits are all the same (e.g. 111.111.111-11) satisfy the
// checksum but are never issued, and are rejected.
func (cpf CPF) IsValid() bool {
	switch len(cpf) {
	case 11:
		s := string(cpf)
		lo := load64(s)
		hi := load32(s[7:])

		v := lo ^ 0x3030303030303030
		h := hi ^ 0x30303030
		if (v|(v+0x0606060606060606)|uint64(h|(h+0x06060606)))&0xF0F0F0F0F0F0F0F0 != 0 {
			return false
		}
		if (lo^bits.RotateLeft64(lo, 8))|uint64(hi^bits.RotateLeft32(hi, 8)) == 0 {
			return false
		}

		w := (v * 0x0706050403020100) >> 56
		d := (v * 0x0101010101010101) >> 56
		d8 := uint64((h >> 8) & 0x0F)
		d9 := uint64((h >> 16) & 0x0F)

		sum1 := w + 3*d + 2*d8
		sum2 := (w + 4*d) + (3*d8 + 2*d9)

		e1 := uint64(cpfCheckDigit[sum1&1023])
		e2 := uint64(cpfCheckDigit[sum2&1023])
		return uint64(h>>16) == e1|e2<<8

	case 14:
		s := string(cpf)
		lo := load64(s)
		hi := load64(s[6:])

		v := lo ^ 0x2E3030302E303030
		h := hi ^ 0x30302D3030302E30
		if (v|(v+0x0F0606060F060606)|h|(h+0x06060F0606060F06))&0xF0F0F0F0F0F0F0F0 != 0 {
			return false
		}

		lo32 := uint32(v)
		if (lo32^uint32(v>>32))|(lo32^uint32(h>>16))|((lo32^(lo32>>8))&0xFFFF) == 0 {
			return false
		}

		wv := (v * 0x0504030002010000) >> 56 // 5*d0 + 4*d1 + 3*d2 + 2*d3 + d4
		dv := (v * 0x0101010101010101) >> 56 // d0 + d1 + d2 + d3 + d4 + d5
		h1 := (h * 0x0000040302000000) >> 56 // 4*d6 + 3*d7 + 2*d8
		h2 := (h * 0x0000050403000200) >> 56 // 5*d6 + 4*d7 + 3*d8 + 2*dv1

		dv5 := 5 * dv
		sum1 := (wv + h1) + dv5
		sum2 := (wv + dv) + (h2 + dv5)

		e1 := uint64(cpfCheckDigit[sum1&1023])
		e2 := uint64(cpfCheckDigit[sum2&1023])
		return h>>48 == e1|e2<<8

	default:
		return false
	}
}

// String returns the formatted CPF string with punctuation as XXX.XXX.XXX-XX.
func (cpf CPF) String() string {
	switch len(cpf) {
	case 14:
		s := string(cpf)
		lo := load64(s)
		hi := load64(s[6:])

		v := lo ^ 0x2E3030302E303030
		h := hi ^ 0x30302D3030302E30
		if (v|(v+0x0F0606060F060606)|h|(h+0x06060F0606060F06))&0xF0F0F0F0F0F0F0F0 != 0 {
			return ""
		}

		lo32 := uint32(v)
		if (lo32^uint32(v>>32))|(lo32^uint32(h>>16))|((lo32^(lo32>>8))&0xFFFF) == 0 {
			return ""
		}

		wv := (v * 0x0504030002010000) >> 56
		dv := (v * 0x0101010101010101) >> 56
		h1 := (h * 0x0000040302000000) >> 56
		h2 := (h * 0x0000050403000200) >> 56

		dv5 := 5 * dv
		sum1 := (wv + h1) + dv5
		sum2 := (wv + dv) + (h2 + dv5)

		e1 := uint64(cpfCheckDigit[sum1&1023])
		e2 := uint64(cpfCheckDigit[sum2&1023])
		if h>>48 != e1|e2<<8 {
			return ""
		}
		return s

	case 11:
		s := string(cpf)
		lo := load64(s)
		hi := load32(s[7:])

		v := lo ^ 0x3030303030303030
		h := hi ^ 0x30303030
		if (v|(v+0x0606060606060606)|uint64(h|(h+0x06060606)))&0xF0F0F0F0F0F0F0F0 != 0 {
			return ""
		}
		if (lo^bits.RotateLeft64(lo, 8))|uint64(hi^bits.RotateLeft32(hi, 8)) == 0 {
			return ""
		}

		w := (v * 0x0706050403020100) >> 56
		d := (v * 0x0101010101010101) >> 56
		d8 := uint64((h >> 8) & 0x0F)
		d9 := uint64((h >> 16) & 0x0F)

		sum1 := w + 3*d + 2*d8
		sum2 := (w + 4*d) + (3*d8 + 2*d9)

		e1 := uint64(cpfCheckDigit[sum1&1023])
		e2 := uint64(cpfCheckDigit[sum2&1023])
		if uint64(h>>16) != e1|e2<<8 {
			return ""
		}

		buf := new([14]byte)
		binary.LittleEndian.PutUint32(buf[0:4], uint32(lo))
		buf[3] = '.'
		binary.LittleEndian.PutUint32(buf[4:8], uint32(lo>>24))
		buf[7] = '.'
		binary.LittleEndian.PutUint16(buf[8:10], uint16(lo>>48))
		buf[10] = byte(hi >> 8)
		buf[11] = '-'
		binary.LittleEndian.PutUint16(buf[12:14], uint16(hi>>16))
		return unsafe.String(&buf[0], 14)

	default:
		return ""
	}
}

// Value implements the driver.Valuer interface for CPF.
func (cpf CPF) Value() (driver.Value, error) {
	return cpf.String(), nil
}
