package br

import (
	"database/sql/driver"
	"encoding/binary"
	"errors"
	"math/bits"
	"math/rand/v2"
	"unsafe"
)

// CNPJ represents a Brazilian CNPJ.
type CNPJ string

// NewCNPJ creates a new CNPJ instance from a string representation.
//
// It verifies the CNPJ's validity using checksum digits.
func NewCNPJ(s string) (CNPJ, error) {
	cnpj := CNPJ(s)
	if !cnpj.IsValid() {
		return "", ErrInvalidCNPJ
	}
	return cnpj, nil
}

// cnpjRandState holds the state for wyrand used by GenerateCNPJ.
var cnpjRandState = rand.Uint64()

// cnpjCheckDigit maps sum in [0, 4095] to its CNPJ check digit:
// 0 if sum%11 < 2, else 11 - sum%11.
// Sized to 4096 so masking with &4095 eliminates bounds checks; max sum2 is 2622.
var cnpjCheckDigit = func() (t [4096]byte) {
	for i := range t {
		if r := i % 11; r >= 2 {
			t[i] = byte(11 - r)
		}
	}
	return t
}()

// cnpjPair2 packs for each pair index p = 36*i + j (0 <= p < 1296):
//   - byte 0: ASCII char a (from alphaNumericals[i])
//   - byte 1: ASCII char b (from alphaNumericals[j])
//   - byte 2: numeric value va = a - '0' (0..42)
//   - byte 3: numeric value vb = b - '0' (0..42)
//
// Sized to 2048 so masking with &2047 eliminates bounds checks.
var cnpjPair2 = func() (t [2048]uint32) {
	const alpha = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for i := range 36 {
		a := uint32(alpha[i])
		va := a - '0'
		for j := range 36 {
			b := uint32(alpha[j])
			vb := b - '0'
			t[i*36+j] = a | b<<8 | va<<16 | vb<<24
		}
	}
	return t
}()

// GenerateCNPJ generates a pseudo-random valid CNPJ.
//
// GenerateCNPJ is optimized for single-goroutine usage and is not safe for
// concurrent calls; use GenerateCNPJConcurrent when generating CNPJs from
// multiple goroutines.
func GenerateCNPJ() CNPJ {
	// Allocate output buffer upfront so no live values spill across malloc.
	buf := new([18]byte)

	const (
		pairs  = 36 * 36 // 1296
		mask21 = (1 << 21) - 1
		thresh = (1 << 21) % pairs // 224
	)

	var i0, i1, i2, i3, i4, i5 uint64
	for {
		cnpjRandState += 0xa0761d6478bd642f
		hi, lo := bits.Mul64(cnpjRandState, cnpjRandState^0xe7037ed1a0b428db)
		r := hi ^ lo
		q0 := (r & mask21) * pairs
		q1 := ((r >> 21) & mask21) * pairs
		q2 := ((r >> 42) & mask21) * pairs
		if (((q0&mask21)-thresh)|((q1&mask21)-thresh)|((q2&mask21)-thresh))>>63 != 0 {
			continue
		}
		i0, i1, i2 = q0>>21, q1>>21, q2>>21
		break
	}
	for {
		cnpjRandState += 0xa0761d6478bd642f
		hi, lo := bits.Mul64(cnpjRandState, cnpjRandState^0xe7037ed1a0b428db)
		r := hi ^ lo
		q3 := (r & mask21) * pairs
		q4 := ((r >> 21) & mask21) * pairs
		q5 := ((r >> 42) & mask21) * pairs
		if (((q3&mask21)-thresh)|((q4&mask21)-thresh)|((q5&mask21)-thresh))>>63 != 0 {
			continue
		}
		i3, i4, i5 = q3>>21, q4>>21, q5>>21
		break
	}

	p0 := cnpjPair2[i0&2047]
	p1 := cnpjPair2[i1&2047]
	p2 := cnpjPair2[i2&2047]
	p3 := cnpjPair2[i3&2047]
	p4 := cnpjPair2[i4&2047]
	p5 := cnpjPair2[i5&2047]

	// Write formatted XX.XXX.XXX/XXXX- prefix directly into buf.
	binary.LittleEndian.PutUint16(buf[0:2], uint16(p0))
	buf[2] = '.'
	binary.LittleEndian.PutUint16(buf[3:5], uint16(p1))
	buf[5] = byte(p2)
	buf[6] = '.'
	buf[7] = byte(p2 >> 8)
	binary.LittleEndian.PutUint16(buf[8:10], uint16(p3))
	buf[10] = '/'
	binary.LittleEndian.PutUint16(buf[11:13], uint16(p4))
	binary.LittleEndian.PutUint16(buf[13:15], uint16(p5))
	buf[15] = '-'

	v0, v1 := uint64((p0>>16)&0xFF), uint64(p0>>24)
	v2, v3 := uint64((p1>>16)&0xFF), uint64(p1>>24)
	v4, v5 := uint64((p2>>16)&0xFF), uint64(p2>>24)
	v6, v7 := uint64((p3>>16)&0xFF), uint64(p3>>24)
	v8, v9 := uint64((p4>>16)&0xFF), uint64(p4>>24)
	v10, v11 := uint64((p5>>16)&0xFF), uint64(p5>>24)

	sum1 := 5*v0 + 4*v1 + 3*v2 + 2*v3 + 9*v4 + 8*v5 + 7*v6 + 6*v7 + 5*v8 + 4*v9 + 3*v10 + 2*v11
	c1 := uint64(cnpjCheckDigit[sum1&4095])
	sum2 := sum1 + (v0 + v1 + v2 + v3 + v5 + v6 + v7 + v8 + v9 + v10 + v11) - 7*v4 + 2*c1
	c2 := uint64(cnpjCheckDigit[sum2&4095])

	buf[16] = byte(c1) + '0'
	buf[17] = byte(c2) + '0'
	return CNPJ(unsafe.String(&buf[0], 18))
}

// GenerateCNPJConcurrent generates a pseudo-random valid CNPJ and is safe for
// concurrent use from multiple goroutines.
func GenerateCNPJConcurrent() CNPJ {
	buf := new([18]byte)

	const (
		pairs  = 36 * 36 // 1296
		mask21 = (1 << 21) - 1
		thresh = (1 << 21) % pairs // 224
	)

	var i0, i1, i2, i3, i4, i5 uint64
	for {
		r := rand.Uint64()
		q0 := (r & mask21) * pairs
		q1 := ((r >> 21) & mask21) * pairs
		q2 := ((r >> 42) & mask21) * pairs
		if (((q0&mask21)-thresh)|((q1&mask21)-thresh)|((q2&mask21)-thresh))>>63 != 0 {
			continue
		}
		i0, i1, i2 = q0>>21, q1>>21, q2>>21
		break
	}
	for {
		r := rand.Uint64()
		q3 := (r & mask21) * pairs
		q4 := ((r >> 21) & mask21) * pairs
		q5 := ((r >> 42) & mask21) * pairs
		if (((q3&mask21)-thresh)|((q4&mask21)-thresh)|((q5&mask21)-thresh))>>63 != 0 {
			continue
		}
		i3, i4, i5 = q3>>21, q4>>21, q5>>21
		break
	}

	p0 := cnpjPair2[i0&2047]
	p1 := cnpjPair2[i1&2047]
	p2 := cnpjPair2[i2&2047]
	p3 := cnpjPair2[i3&2047]
	p4 := cnpjPair2[i4&2047]
	p5 := cnpjPair2[i5&2047]

	binary.LittleEndian.PutUint16(buf[0:2], uint16(p0))
	buf[2] = '.'
	binary.LittleEndian.PutUint16(buf[3:5], uint16(p1))
	buf[5] = byte(p2)
	buf[6] = '.'
	buf[7] = byte(p2 >> 8)
	binary.LittleEndian.PutUint16(buf[8:10], uint16(p3))
	buf[10] = '/'
	binary.LittleEndian.PutUint16(buf[11:13], uint16(p4))
	binary.LittleEndian.PutUint16(buf[13:15], uint16(p5))
	buf[15] = '-'

	v0, v1 := uint64((p0>>16)&0xFF), uint64(p0>>24)
	v2, v3 := uint64((p1>>16)&0xFF), uint64(p1>>24)
	v4, v5 := uint64((p2>>16)&0xFF), uint64(p2>>24)
	v6, v7 := uint64((p3>>16)&0xFF), uint64(p3>>24)
	v8, v9 := uint64((p4>>16)&0xFF), uint64(p4>>24)
	v10, v11 := uint64((p5>>16)&0xFF), uint64(p5>>24)

	sum1 := 5*v0 + 4*v1 + 3*v2 + 2*v3 + 9*v4 + 8*v5 + 7*v6 + 6*v7 + 5*v8 + 4*v9 + 3*v10 + 2*v11
	c1 := uint64(cnpjCheckDigit[sum1&4095])
	sum2 := sum1 + (v0 + v1 + v2 + v3 + v5 + v6 + v7 + v8 + v9 + v10 + v11) - 7*v4 + 2*c1
	c2 := uint64(cnpjCheckDigit[sum2&4095])

	buf[16] = byte(c1) + '0'
	buf[17] = byte(c2) + '0'
	return CNPJ(unsafe.String(&buf[0], 18))
}

// ErrInvalidCNPJ is an error returned when an invalid CNPJ is encountered.
var ErrInvalidCNPJ = errors.New("br: invalid cnpj")

// nonAlphaNumUpper64 returns 0 if and only if all 8 bytes of up are in
// '0'..'9' or 'A'..'Z'.
func nonAlphaNumUpper64(up uint64) uint64 {
	u := up & 0x7F7F7F7F7F7F7F7F
	dig := (u + 0x5050505050505050) &^ (u + 0x4646464646464646)
	alp := (u + 0x3F3F3F3F3F3F3F3F) &^ (u + 0x2525252525252525)
	return (up | ^(dig | alp)) & 0x8080808080808080
}

// IsValid checks whether the provided CNPJ is valid based on its checksum digits.
func (cnpj CNPJ) IsValid() bool {
	switch len(cnpj) {
	case 14:
		s := string(cnpj)
		lo := load64(s)
		hi := load64(s[6:])

		// Fast path: all-numeric CNPJ.
		vLo := lo ^ 0x3030303030303030
		vHi := hi ^ 0x3030303030303030
		if (vLo|(vLo+0x0606060606060606)|vHi|(vHi+0x0606060606060606))&0xF0F0F0F0F0F0F0F0 == 0 {
			wLo := (vLo * 0x0302010007060504) >> 56
			dLo := (vLo * 0x0101010101010101) >> 56
			s1Hi := (vHi * 0x0000050403020000) >> 56
			s2Hi := (vHi * 0x0000060504030200) >> 56

			sum1 := wLo + 2*dLo + s1Hi
			sum2 := wLo + 3*dLo - ((vLo >> 29) & 0x78) + s2Hi
			e1 := uint64(cnpjCheckDigit[sum1&4095])
			e2 := uint64(cnpjCheckDigit[sum2&4095])
			return vHi>>48 == e1|e2<<8
		}

		// Alphanumeric path: uppercase letters ('a'..'z' -> 'A'..'Z') while leaving digits unchanged.
		upLo := lo &^ ((lo & 0x4040404040404040) >> 1)
		upHi := hi &^ ((hi & 0x4040404040404040) >> 1)

		dv := (hi >> 48) ^ 0x3030
		if nonAlphaNumUpper64(upLo)|nonAlphaNumUpper64(upHi)|((dv|(dv+0x0606))&0xF0F0) != 0 {
			return false
		}

		vLo = upLo - 0x3030303030303030
		vHi = (upHi - 0x3030303030303030) >> 16

		eLo := vLo & 0x00FF00FF00FF00FF        // v0 v2 v4 v6
		oLo := (vLo >> 8) & 0x00FF00FF00FF00FF // v1 v3 v5 v7
		eHi := vHi & 0x00FF00FF                // v8 v10
		oHi := (vHi >> 8) & 0x00FF00FF         // v9 v11

		const (
			we1 = 5<<48 | 3<<32 | 9<<16 | 7
			wo1 = 4<<48 | 2<<32 | 8<<16 | 6
			we2 = 6<<48 | 4<<32 | 2<<16 | 8
			wo2 = 5<<48 | 3<<32 | 9<<16 | 7
		)
		s1Hi := (eHi*(5<<48|3<<32))>>48 + (oHi*(4<<48|2<<32))>>48
		eoHi := eHi + oHi
		dHi := (eoHi & 0xFF) + (eoHi >> 16)

		sum1 := (eLo*we1)>>48 + (oLo*wo1)>>48 + s1Hi
		sum2 := (eLo*we2)>>48 + (oLo*wo2)>>48 + s1Hi + dHi + 2*(dv&0x0F)

		e1 := uint64(cnpjCheckDigit[sum1&4095])
		e2 := uint64(cnpjCheckDigit[sum2&4095])
		return dv == e1|e2<<8

	case 18:
		s := string(cnpj)
		w0 := load64(s)     // c0 c1 '.' c2 c3 c4 '.' c5
		w1 := load64(s[8:]) // c6 c7 '/' c8 c9 c10 c11 '-'
		dv := (uint64(s[16]) | uint64(s[17])<<8) ^ 0x3030

		// Fast path: all-numeric formatted CNPJ.
		v0 := w0 ^ 0x302E3030302E3030
		v1 := w1 ^ 0x2D303030302F3030
		if ((v0|(v0+0x060F0606060F0606)|v1|(v1+0x0F060606060F0606))&0xF0F0F0F0F0F0F0F0)|((dv|(dv+0x0606))&0xF0F0) == 0 {
			w0Sum := (v0 * 0x0302000100070006) >> 56
			d0Sum := (v0 * 0x0101010101010101) >> 56
			s1_1 := (v1 * 0x0706000504030200) >> 56
			d1Sum := (v1 * 0x0101010101010101) >> 56

			sum1 := w0Sum + 2*d0Sum + s1_1
			sum2 := w0Sum + 3*d0Sum - ((v0 >> 37) & 0x78) + s1_1 + d1Sum + 2*(dv&0x0F)
			cd1 := uint64(cnpjCheckDigit[sum1&4095])
			cd2 := uint64(cnpjCheckDigit[sum2&4095])
			return dv == cd1|cd2<<8
		}

		const (
			pMask0 = 0x00FF000000FF0000
			pWant0 = uint64('.')<<16 | uint64('.')<<48
			blend0 = uint64('0')<<16 | uint64('0')<<48
			pMask1 = 0xFF00000000FF0000
			pWant1 = uint64('/')<<16 | uint64('-')<<56
			blend1 = uint64('0')<<16 | uint64('0')<<56
		)

		pd := ((w0 ^ pWant0) & pMask0) | ((w1 ^ pWant1) & pMask1)
		d0 := (w0 &^ pMask0) | blend0
		d1 := (w1 &^ pMask1) | blend1

		up0 := d0 &^ ((d0 & 0x4040404040404040) >> 1)
		up1 := d1 &^ ((d1 & 0x4040404040404040) >> 1)
		if pd|nonAlphaNumUpper64(up0)|nonAlphaNumUpper64(up1)|((dv|(dv+0x0606))&0xF0F0) != 0 {
			return false
		}

		v0 = up0 - 0x3030303030303030 // c0 c1 0 c2 c3 c4 0 c5
		v1 = up1 - 0x3030303030303030 // c6 c7 0 c8 c9 c10 c11 0

		c0 := v0 & 0xFF
		c3 := (v0 >> 32) & 0xFF
		o0 := (v0 >> 8) & 0x00FF00FF00FF00FF // c1 c2 c4 c5
		e1 := v1 & 0x00FF00FF00FF00FF        // c6 0 c9 c11
		o1 := (v1 >> 8) & 0x00FF00FF00FF00FF // c7 c8 c10 0

		const (
			wo0_1 = 4<<48 | 3<<32 | 9<<16 | 8
			wo0_2 = 5<<48 | 4<<32 | 2<<16 | 9
			we1_1 = 7<<48 | 4<<16 | 2
			wo1_1 = 6<<48 | 5<<32 | 3<<16
		)
		s1v1 := (e1*we1_1)>>48 + (o1*wo1_1)>>48
		dv1Sum := ((e1 + o1) * 0x0001000100010001) >> 48

		sum1 := 5*c0 + 2*c3 + (o0*wo0_1)>>48 + s1v1
		sum2 := 6*c0 + 3*c3 + (o0*wo0_2)>>48 + s1v1 + dv1Sum + 2*(dv&0x0F)

		cd1 := uint64(cnpjCheckDigit[sum1&4095])
		cd2 := uint64(cnpjCheckDigit[sum2&4095])
		return dv == cd1|cd2<<8

	default:
		return false
	}
}

// String returns the formatted CNPJ string with punctuation as XX.XXX.XXX/XXXX-XX.
func (cnpj CNPJ) String() string {
	switch len(cnpj) {
	case 18:
		s := string(cnpj)
		w0 := load64(s)
		w1 := load64(s[8:])
		dv := (uint64(s[16]) | uint64(s[17])<<8) ^ 0x3030

		// Fast path: all-numeric formatted CNPJ is already uppercase.
		v0 := w0 ^ 0x302E3030302E3030
		v1 := w1 ^ 0x2D303030302F3030
		if ((v0|(v0+0x060F0606060F0606)|v1|(v1+0x0F060606060F0606))&0xF0F0F0F0F0F0F0F0)|((dv|(dv+0x0606))&0xF0F0) == 0 {
			w0Sum := (v0 * 0x0302000100070006) >> 56
			d0Sum := (v0 * 0x0101010101010101) >> 56
			s1_1 := (v1 * 0x0706000504030200) >> 56
			d1Sum := (v1 * 0x0101010101010101) >> 56

			sum1 := w0Sum + 2*d0Sum + s1_1
			sum2 := w0Sum + 3*d0Sum - ((v0 >> 37) & 0x78) + s1_1 + d1Sum + 2*(dv&0x0F)
			cd1 := uint64(cnpjCheckDigit[sum1&4095])
			cd2 := uint64(cnpjCheckDigit[sum2&4095])
			if dv == cd1|cd2<<8 {
				return s
			}
			return ""
		}

		const (
			pMask0 = 0x00FF000000FF0000
			pWant0 = uint64('.')<<16 | uint64('.')<<48
			blend0 = uint64('0')<<16 | uint64('0')<<48
			pMask1 = 0xFF00000000FF0000
			pWant1 = uint64('/')<<16 | uint64('-')<<56
			blend1 = uint64('0')<<16 | uint64('0')<<56
		)

		pd := ((w0 ^ pWant0) & pMask0) | ((w1 ^ pWant1) & pMask1)
		d0 := (w0 &^ pMask0) | blend0
		d1 := (w1 &^ pMask1) | blend1

		up0 := d0 &^ ((d0 & 0x4040404040404040) >> 1)
		up1 := d1 &^ ((d1 & 0x4040404040404040) >> 1)
		if pd|nonAlphaNumUpper64(up0)|nonAlphaNumUpper64(up1)|((dv|(dv+0x0606))&0xF0F0) != 0 {
			return ""
		}

		v0 = up0 - 0x3030303030303030
		v1 = up1 - 0x3030303030303030

		c0 := v0 & 0xFF
		c3 := (v0 >> 32) & 0xFF
		o0 := (v0 >> 8) & 0x00FF00FF00FF00FF
		e1 := v1 & 0x00FF00FF00FF00FF
		o1 := (v1 >> 8) & 0x00FF00FF00FF00FF

		const (
			wo0_1 = 4<<48 | 3<<32 | 9<<16 | 8
			wo0_2 = 5<<48 | 4<<32 | 2<<16 | 9
			we1_1 = 7<<48 | 4<<16 | 2
			wo1_1 = 6<<48 | 5<<32 | 3<<16
		)
		s1v1 := (e1*we1_1)>>48 + (o1*wo1_1)>>48
		dv1Sum := ((e1 + o1) * 0x0001000100010001) >> 48

		sum1 := 5*c0 + 2*c3 + (o0*wo0_1)>>48 + s1v1
		sum2 := 6*c0 + 3*c3 + (o0*wo0_2)>>48 + s1v1 + dv1Sum + 2*(dv&0x0F)

		cd1 := uint64(cnpjCheckDigit[sum1&4095])
		cd2 := uint64(cnpjCheckDigit[sum2&4095])
		if dv != cd1|cd2<<8 {
			return ""
		}

		// Fast path: already uppercase (no byte has both bits 6 and 5 set).
		if ((w0&(w0>>1))|(w1&(w1>>1)))&0x2020202020202020 == 0 {
			return s
		}

		buf := new([18]byte)
		binary.LittleEndian.PutUint64(buf[0:8], (up0&^pMask0)|pWant0)
		binary.LittleEndian.PutUint64(buf[8:16], (up1&^pMask1)|pWant1)
		buf[16] = s[16]
		buf[17] = s[17]
		return unsafe.String(&buf[0], 18)

	case 14:
		s := string(cnpj)
		lo := load64(s)
		hi := load64(s[6:])

		var upLo, upHi uint64
		vLo := lo ^ 0x3030303030303030
		vHi := hi ^ 0x3030303030303030
		if (vLo|(vLo+0x0606060606060606)|vHi|(vHi+0x0606060606060606))&0xF0F0F0F0F0F0F0F0 == 0 {
			wLo := (vLo * 0x0302010007060504) >> 56
			dLo := (vLo * 0x0101010101010101) >> 56
			s1Hi := (vHi * 0x0000050403020000) >> 56
			s2Hi := (vHi * 0x0000060504030200) >> 56

			sum1 := wLo + 2*dLo + s1Hi
			sum2 := wLo + 3*dLo - ((vLo >> 29) & 0x78) + s2Hi
			e1 := uint64(cnpjCheckDigit[sum1&4095])
			e2 := uint64(cnpjCheckDigit[sum2&4095])
			if vHi>>48 != e1|e2<<8 {
				return ""
			}
			upLo, upHi = lo, hi
		} else {
			upLo = lo &^ ((lo & 0x4040404040404040) >> 1)
			upHi = hi &^ ((hi & 0x4040404040404040) >> 1)

			dv := (hi >> 48) ^ 0x3030
			if nonAlphaNumUpper64(upLo)|nonAlphaNumUpper64(upHi)|((dv|(dv+0x0606))&0xF0F0) != 0 {
				return ""
			}

			vLo = upLo - 0x3030303030303030
			vHi = (upHi - 0x3030303030303030) >> 16

			eLo := vLo & 0x00FF00FF00FF00FF
			oLo := (vLo >> 8) & 0x00FF00FF00FF00FF
			eHi := vHi & 0x00FF00FF
			oHi := (vHi >> 8) & 0x00FF00FF

			const (
				we1 = 5<<48 | 3<<32 | 9<<16 | 7
				wo1 = 4<<48 | 2<<32 | 8<<16 | 6
				we2 = 6<<48 | 4<<32 | 2<<16 | 8
				wo2 = 5<<48 | 3<<32 | 9<<16 | 7
			)
			s1Hi := (eHi*(5<<48|3<<32))>>48 + (oHi*(4<<48|2<<32))>>48
			eoHi := eHi + oHi
			dHi := (eoHi & 0xFF) + (eoHi >> 16)

			sum1 := (eLo*we1)>>48 + (oLo*wo1)>>48 + s1Hi
			sum2 := (eLo*we2)>>48 + (oLo*wo2)>>48 + s1Hi + dHi + 2*(dv&0x0F)

			e1 := uint64(cnpjCheckDigit[sum1&4095])
			e2 := uint64(cnpjCheckDigit[sum2&4095])
			if dv != e1|e2<<8 {
				return ""
			}
		}

		buf := new([18]byte)
		binary.LittleEndian.PutUint16(buf[0:2], uint16(upLo))
		buf[2] = '.'
		binary.LittleEndian.PutUint32(buf[3:7], uint32(upLo>>16))
		buf[6] = '.'
		binary.LittleEndian.PutUint32(buf[7:11], uint32(upLo>>40))
		buf[10] = '/'
		binary.LittleEndian.PutUint32(buf[11:15], uint32(upHi>>16))
		buf[15] = '-'
		binary.LittleEndian.PutUint16(buf[16:18], uint16(upHi>>48))
		return unsafe.String(&buf[0], 18)

	default:
		return ""
	}
}

// AlphaNumerical returns the unformatted 14-character alphanumeric CNPJ string.
func (cnpj CNPJ) AlphaNumerical() string {
	if !cnpj.IsValid() {
		return ""
	}

	if len(cnpj) == 18 {
		s := string(cnpj)
		buf := new([14]byte)
		binary.LittleEndian.PutUint16(buf[0:2], uint16(s[0])|uint16(s[1])<<8)
		buf[2], buf[3], buf[4] = s[3], s[4], s[5]
		buf[5], buf[6], buf[7] = s[7], s[8], s[9]
		binary.LittleEndian.PutUint32(buf[8:12], load32(s[11:]))
		buf[12], buf[13] = s[16], s[17]
		return unsafe.String(&buf[0], 14)
	}

	return string(cnpj)
}

// Value implements the driver.Valuer interface for CNPJ.
func (cnpj CNPJ) Value() (driver.Value, error) {
	return cnpj.String(), nil
}
