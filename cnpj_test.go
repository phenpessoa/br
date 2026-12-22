package br

import (
	"sync"
	"testing"
)

var cnpjSink CNPJ

func BenchmarkGenerateCNPJ(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		cnpjSink = GenerateCNPJ()
	}
}

func TestGenerateCNPJ(t *testing.T) {
	for range 1_000_000 {
		if cnpj := GenerateCNPJ(); !cnpj.IsValid() {
			t.Errorf("invalid CNPJ generated: %s", string(cnpj))
		}
	}
}

func BenchmarkCNPJ_IsValid18(b *testing.B) {
	const cnpj = CNPJ("33.000.167/1002-46")
	if !cnpj.IsValid() {
		b.Error("invalid cnpj on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for range b.N {
		boolSink = cnpj.IsValid()
	}
}

func BenchmarkCNPJ_IsValid14(b *testing.B) {
	const cnpj = CNPJ("33000167100246")
	if !cnpj.IsValid() {
		b.Error("invalid cnpj on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for range b.N {
		boolSink = cnpj.IsValid()
	}
}

func BenchmarkCNPJ_IsValid18Invalid(b *testing.B) {
	const cnpj = CNPJ("33.000.167/1002-47")
	if cnpj.IsValid() {
		b.Error("valid cnpj on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for range b.N {
		boolSink = cnpj.IsValid()
	}
}

func BenchmarkCNPJ_IsValid14Invalid(b *testing.B) {
	const cnpj = CNPJ("33000167100247")
	if cnpj.IsValid() {
		b.Error("valid cnpj on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for range b.N {
		boolSink = cnpj.IsValid()
	}
}

func BenchmarkCNPJ_String18(b *testing.B) {
	const cnpj = CNPJ("33.000.167/1002-46")
	if !cnpj.IsValid() {
		b.Error("invalid cnpj on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for range b.N {
		stringSink = cnpj.String()
	}
}

func BenchmarkCNPJ_String14(b *testing.B) {
	const cnpj = CNPJ("33000167100246")
	if !cnpj.IsValid() {
		b.Error("invalid cnpj on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for range b.N {
		stringSink = cnpj.String()
	}
}

func TestCNPJ_IsValid(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cnpj  CNPJ
		valid bool
	}{
		{
			name:  "formatted CNPJ Petrobras",
			cnpj:  CNPJ("33.000.167/1002-46"),
			valid: true,
		},
		{
			name:  "raw CNPJ Petrobras",
			cnpj:  CNPJ("33000167100246"),
			valid: true,
		},
		{
			name:  "invalid first digit formatted CNPJ Petrobras",
			cnpj:  CNPJ("33.000.167/1002-56"),
			valid: false,
		},
		{
			name:  "invalid first digit raw CNPJ Petrobras",
			cnpj:  CNPJ("33000167100256"),
			valid: false,
		},
		{
			name:  "invalid second digit formatted CNPJ Petrobras",
			cnpj:  CNPJ("33.000.167/1002-45"),
			valid: false,
		},
		{
			name:  "invalid second digit raw CNPJ Petrobras",
			cnpj:  CNPJ("33000167100245"),
			valid: false,
		},
		{
			name:  "formatted CNPJ BB",
			cnpj:  CNPJ("00.000.000/0001-91"),
			valid: true,
		},
		{
			name:  "raw CNPJ BB",
			cnpj:  CNPJ("00000000000191"),
			valid: true,
		},
		{
			name:  "formatted CNPJ alfanumerico",
			cnpj:  CNPJ("AA.AAA.AAA/AAAA-45"),
			valid: true,
		},
		{
			name:  "raw CNPJ alfanumerico",
			cnpj:  CNPJ("AAAAAAAAAAAA45"),
			valid: true,
		},
		{
			name:  "formatted CNPJ alfanumerico lower",
			cnpj:  CNPJ("aa.aaa.aaa/aaaa-45"),
			valid: true,
		},
		{
			name:  "raw CNPJ alfanumerico lower",
			cnpj:  CNPJ("aaaaaaaaaaaa45"),
			valid: true,
		},
		{
			name:  "formatted CNPJ random 1",
			cnpj:  CNPJ("34.588.324/0001-04"),
			valid: true,
		},
		{
			name:  "formatted CNPJ random 2",
			cnpj:  CNPJ("72.285.712/0001-05"),
			valid: true,
		},
		{
			name:  "formatted CNPJ alfanumerico 2",
			cnpj:  CNPJ("AB.CDE.FGI/HIJK-56"),
			valid: true,
		},
		{
			name:  "raw alfanumerico 3",
			cnpj:  CNPJ("12ABC34501DE35"),
			valid: true,
		},
		{
			name:  "formatted alfanumerico 3",
			cnpj:  CNPJ("12.ABC.345/01DE-35"),
			valid: true,
		},
		{
			name:  "first official alphanumeric CNPJ",
			cnpj:  CNPJ("00.000.000/E08G-12"),
			valid: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isValid := tc.cnpj.IsValid()
			if isValid != tc.valid {
				t.Errorf(
					"\ncnpj: %s\nshould be valid: %v\nis valid: %v",
					tc.cnpj, tc.valid, isValid,
				)
			}
		})
	}
}

func TestCNPJ_String(t *testing.T) {
	for _, tc := range []struct {
		name string
		cnpj CNPJ
		want string
	}{
		{
			name: "formatted CNPJ Petrobras",
			cnpj: CNPJ("33.000.167/1002-46"),
			want: "33.000.167/1002-46",
		},
		{
			name: "raw CNPJ Petrobras",
			cnpj: CNPJ("33000167100246"),
			want: "33.000.167/1002-46",
		},
		{
			name: "formatted CNPJ alfanumerico lower",
			cnpj: CNPJ("aa.aaa.aaa/aaaa-45"),
			want: "AA.AAA.AAA/AAAA-45",
		},
		{
			name: "raw CNPJ alfanumerico lower",
			cnpj: CNPJ("aaaaaaaaaaaa45"),
			want: "AA.AAA.AAA/AAAA-45",
		},
		{
			name: "formatted CNPJ alfanumerico",
			cnpj: CNPJ("AA.AAA.AAA/AAAA-45"),
			want: "AA.AAA.AAA/AAAA-45",
		},
		{
			name: "raw CNPJ alfanumerico",
			cnpj: CNPJ("AAAAAAAAAAAA45"),
			want: "AA.AAA.AAA/AAAA-45",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.cnpj.String() != tc.want {
				t.Errorf(
					"\ncnpj: %s\nshould be formatted like: %s\nis formatted like: %s",
					tc.cnpj, tc.want, tc.cnpj.String(),
				)
			}
		})
	}
}

func TestCNPJAlphaNumerical(t *testing.T) {
	for _, tc := range []struct {
		name string
		cnpj CNPJ
		want string
	}{
		{
			name: "formatted CNPJ Petrobras",
			cnpj: CNPJ("33.000.167/1002-46"),
			want: "33000167100246",
		},
		{
			name: "raw CNPJ Petrobras",
			cnpj: CNPJ("33000167100246"),
			want: "33000167100246",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.cnpj.AlphaNumerical() != tc.want {
				t.Errorf(
					"\ncnpj: %s\nshould be formatted like: %s\nis formatted like: %s",
					tc.cnpj, tc.want, tc.cnpj.String(),
				)
			}
		})
	}
}

// cnpjRefValid is a straightforward reference implementation of CNPJ validation
// used to cross-check the optimized IsValid.
func cnpjRefValid(s string) bool {
	var chars [14]byte
	switch len(s) {
	case 14:
		copy(chars[:], s)
	case 18:
		if s[2] != '.' || s[6] != '.' || s[10] != '/' || s[15] != '-' {
			return false
		}
		copy(chars[0:2], s[0:2])
		copy(chars[2:5], s[3:6])
		copy(chars[5:8], s[7:10])
		copy(chars[8:12], s[11:15])
		copy(chars[12:14], s[16:18])
	default:
		return false
	}

	weights1 := [12]int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	weights2 := [13]int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	var sum1, sum2 int
	for i := range 12 {
		c := chars[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z')) {
			return false
		}
		v := int(c - '0')
		sum1 += weights1[i] * v
		sum2 += weights2[i] * v
	}
	if chars[12] < '0' || chars[12] > '9' || chars[13] < '0' || chars[13] > '9' {
		return false
	}
	d1 := int(chars[12] - '0')
	d2 := int(chars[13] - '0')
	e1 := 0
	if r := sum1 % 11; r >= 2 {
		e1 = 11 - r
	}
	if d1 != e1 {
		return false
	}
	sum2 += weights2[12] * d1
	e2 := 0
	if r := sum2 % 11; r >= 2 {
		e2 = 11 - r
	}
	return d2 == e2
}

func TestCNPJ_AllByteMutationsAndDifferential(t *testing.T) {
	bases := []string{
		"33.000.167/1002-46",
		"33000167100246",
		"12.ABC.345/01DE-35",
		"12ABC34501DE35",
		"aa.aaa.aaa/aaaa-45",
		"aaaaaaaaaaaa45",
	}

	for _, base := range bases {
		buf := make([]byte, len(base))
		for pos := range len(base) {
			copy(buf, base)
			for b := range 256 {
				buf[pos] = byte(b)
				s := string(buf)
				got := CNPJ(s).IsValid()
				want := cnpjRefValid(s)
				if got != want {
					t.Fatalf("IsValid(%q) = %v, want %v (pos=%d, byte=%#x)", s, got, want, pos, b)
				}
				str := CNPJ(s).String()
				if want {
					if len(str) != 18 || !cnpjRefValid(str) {
						t.Fatalf("String(%q) = %q, want valid 18-byte CNPJ", s, str)
					}
					for i := range len(str) {
						if str[i] >= 'a' && str[i] <= 'z' {
							t.Fatalf("String(%q) = %q contains lowercase", s, str)
						}
					}
				} else if str != "" {
					t.Fatalf("String(%q) = %q, want empty", s, str)
				}
			}
		}
	}

	// Verify generated CNPFs, raw round-trips, lowercase round-trips, and AlphaNumerical.
	for range 20_000 {
		formatted := GenerateCNPJ()
		if !cnpjRefValid(string(formatted)) || !formatted.IsValid() {
			t.Fatalf("GenerateCNPJ produced invalid CNPJ: %q", formatted)
		}
		raw := CNPJ(formatted.AlphaNumerical())
		if len(raw) != 14 || !cnpjRefValid(string(raw)) || !raw.IsValid() {
			t.Fatalf("AlphaNumerical(%q) = %q invalid", formatted, raw)
		}
		if got := raw.String(); got != string(formatted) {
			t.Fatalf("raw.String() = %q, want %q", got, formatted)
		}
		if got := formatted.String(); got != string(formatted) {
			t.Fatalf("formatted.String() = %q, want %q", got, formatted)
		}
		lower := make([]byte, len(formatted))
		for i := range len(formatted) {
			c := formatted[i]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			lower[i] = c
		}
		if got := CNPJ(lower).String(); got != string(formatted) {
			t.Fatalf("lower.String() = %q, want %q", got, formatted)
		}
	}
}

func BenchmarkCNPJ_IsValid18Batch(b *testing.B) {
	cnpjs := make([]CNPJ, 4096)
	for i := range cnpjs {
		cnpjs[i] = GenerateCNPJ()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		boolSink = cnpjs[i&4095].IsValid()
	}
}

func BenchmarkCNPJ_IsValid14Batch(b *testing.B) {
	cnpjs := make([]CNPJ, 4096)
	for i := range cnpjs {
		cnpjs[i] = CNPJ(GenerateCNPJ().AlphaNumerical())
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		boolSink = cnpjs[i&4095].IsValid()
	}
}

func TestGenerateCNPJConcurrent(t *testing.T) {
	const workers = 8
	const perWorker = 50_000
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for range perWorker {
				cnpj := GenerateCNPJConcurrent()
				if !cnpj.IsValid() || !cnpjRefValid(string(cnpj)) {
					t.Errorf("invalid CNPJ generated concurrently: %s", string(cnpj))
					return
				}
			}
		}()
	}
	wg.Wait()
}

func BenchmarkGenerateCNPJConcurrent(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		var local CNPJ
		for pb.Next() {
			local = GenerateCNPJConcurrent()
		}
		if local != "" && len(local) != 18 {
			b.Errorf("unexpected cnpj len: %d", len(local))
		}
	})
}
