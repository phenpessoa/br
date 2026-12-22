package br

import (
	"strings"
	"sync"
	"testing"
)

var cnsSink CNS

func BenchmarkGenerateCNS(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		cnsSink = GenerateCNS()
	}
}

func TestGenerateCNS(t *testing.T) {
	for range 1_000_000 {
		if cns := GenerateCNS(); !cns.IsValid() {
			t.Errorf("invalid CNS generated: %s", string(cns))
		}
	}
}

func BenchmarkCNS_IsValid15(b *testing.B) {
	const randomCNS = CNS("708521331850008")
	if !randomCNS.IsValid() {
		b.Error("invalid randomCNS on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		boolSink = randomCNS.IsValid()
	}
}

func BenchmarkCNS_IsValid18(b *testing.B) {
	const randomCNS = CNS("708 5213 3185 0008")
	if !randomCNS.IsValid() {
		b.Error("invalid randomCNS on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		boolSink = randomCNS.IsValid()
	}
}

func BenchmarkCNS_IsValid15Invalid(b *testing.B) {
	const randomCNS = CNS("708521331850009")
	if randomCNS.IsValid() {
		b.Error("valid randomCNS on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		boolSink = randomCNS.IsValid()
	}
}

func BenchmarkCNS_IsValid18Invalid(b *testing.B) {
	const randomCNS = CNS("708 5213 3185 0009")
	if randomCNS.IsValid() {
		b.Error("valid randomCNS on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		boolSink = randomCNS.IsValid()
	}
}

func TestCNS_IsValid(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cns   CNS
		valid bool
	}{
		{
			name:  "formatted random CNS",
			cns:   CNS("708 5213 3185 0008"),
			valid: true,
		},
		{
			name:  "raw random CNS",
			cns:   CNS("708521331850008"),
			valid: true,
		},
		{
			name:  "invalid formatted CNS",
			cns:   CNS("708 5213 3185 0001"),
			valid: false,
		},
		{
			name:  "cns with len 14",
			cns:   CNS(strings.Repeat("1", 14)),
			valid: false,
		},
		{
			name:  "cns with len 19",
			cns:   CNS(strings.Repeat("1", 19)),
			valid: false,
		},
		{
			name:  "cns with invalid first digit",
			cns:   CNS("008521331850008"),
			valid: false,
		},
		{
			name:  "empty cns",
			cns:   CNS(""),
			valid: false,
		},
		{
			name:  "cns with invalid separator 1",
			cns:   CNS("708A5213A3185A0008"),
			valid: false,
		},
		{
			name:  "cns with invalid separator 2",
			cns:   CNS("708.5213.3185.0008"),
			valid: false,
		},
		{
			name:  "cns with invalid separator 3",
			cns:   CNS("708-5213-3185-0008"),
			valid: false,
		},
		{
			name:  "cns with invalid format",
			cns:   CNS("7085 213 3185 0008"),
			valid: false,
		},
		{
			name:  "cns with invalid digits",
			cns:   CNS("915 5017 0193 0306"),
			valid: false,
		},
		{
			name:  "cns with invalid digits 2",
			cns:   CNS("915501701930306"),
			valid: false,
		},
		{
			name:  "cns with invalid digits 3",
			cns:   CNS("174 2241 7133 0004"),
			valid: false,
		},
		{
			name:  "cns with invalid digits 4",
			cns:   CNS("174224171330004"),
			valid: false,
		},
		{
			name:  "cns with invalid digits 5",
			cns:   CNS("259 7557 3388 0001"),
			valid: false,
		},
		{
			name:  "cns with invalid digits 6",
			cns:   CNS("259755733880001"),
			valid: false,
		},
		{
			name:  "valid 1",
			cns:   CNS("174 5984 3528 0018"),
			valid: true,
		},
		{
			name:  "valid 2",
			cns:   CNS("174598435280018"),
			valid: true,
		},
		{
			name:  "valid random 1 raw",
			cns:   CNS("183213080530001"),
			valid: true,
		},
		{
			name:  "valid random 1 formatted",
			cns:   CNS("183 2130 8053 0001"),
			valid: true,
		},
		{
			name:  "valid random 2 raw",
			cns:   CNS("264271429160001"),
			valid: true,
		},
		{
			name:  "valid random 2 formatted",
			cns:   CNS("264 2714 2916 0001"),
			valid: true,
		},
		{
			name:  "valid random 3 raw",
			cns:   CNS("701673879130008"),
			valid: true,
		},
		{
			name:  "valid random 3 formatted",
			cns:   CNS("701 6738 7913 0008"),
			valid: true,
		},
		{
			name:  "valid random 4 raw",
			cns:   CNS("898751271300007"),
			valid: true,
		},
		{
			name:  "valid random 4 formatted",
			cns:   CNS("898 7512 7130 0007"),
			valid: true,
		},
		{
			name:  "valid random 5 raw",
			cns:   CNS("968624179750008"),
			valid: true,
		},
		{
			name:  "valid random 5 formatted",
			cns:   CNS("968 6241 7975 0008"),
			valid: true,
		},
		{
			name:  "valid random 6 raw",
			cns:   CNS("219248489290018"),
			valid: true,
		},
		{
			name:  "valid random 6 formatted",
			cns:   CNS("219 2484 8929 0018"),
			valid: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.cns.IsValid() != tc.valid {
				t.Errorf(
					"\ncns: %s\nshould be valid: %v\nis valid: %v",
					tc.cns, tc.valid, tc.cns.IsValid(),
				)
			}
		})
	}
}

func TestCNS_String(t *testing.T) {
	for _, tc := range []struct {
		name string
		cns  CNS
		want string
	}{
		{
			name: "formatted random CNS",
			cns:  CNS("708 5213 3185 0008"),
			want: "708 5213 3185 0008",
		},
		{
			name: "raw random CNS",
			cns:  CNS("708521331850008"),
			want: "708 5213 3185 0008",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.cns.String() != tc.want {
				t.Errorf(
					"\ncns: %s\nshould be formatted like: %s\nis formatted like: %s",
					tc.cns, tc.want, tc.cns.String(),
				)
			}
		})
	}
}

func cnsRefValid(s string) bool {
	var digits [15]byte
	switch len(s) {
	case 15:
		copy(digits[:], s)
	case 18:
		if s[3] != ' ' || s[8] != ' ' || s[13] != ' ' {
			return false
		}
		copy(digits[0:3], s[0:3])
		copy(digits[3:7], s[4:8])
		copy(digits[7:11], s[9:13])
		copy(digits[11:15], s[14:18])
	default:
		return false
	}

	switch digits[0] {
	case '1', '2', '7', '8', '9':
	default:
		return false
	}

	var sum int
	for i, c := range digits {
		if c < '0' || c > '9' {
			return false
		}
		sum += int(c-'0') * (15 - i)
	}
	return sum%11 == 0
}

func TestCNS_AllByteMutationsAndDifferential(t *testing.T) {
	for _, base := range []string{"708521331850008", "708 5213 3185 0008", "174598435280018", "174 5984 3528 0018"} {
		buf := make([]byte, len(base))
		for pos := range len(base) {
			copy(buf, base)
			for b := range 256 {
				buf[pos] = byte(b)
				s := string(buf)
				got := CNS(s).IsValid()
				want := cnsRefValid(s)
				if got != want {
					t.Fatalf("IsValid(%q) = %v, want %v (pos=%d, byte=%#x)", s, got, want, pos, b)
				}
				str := CNS(s).String()
				if want {
					if len(str) != 18 || !cnsRefValid(str) {
						t.Fatalf("String(%q) = %q, want valid 18-byte CNS", s, str)
					}
				} else if str != "" {
					t.Fatalf("String(%q) = %q, want empty", s, str)
				}
			}
		}
	}

	for range 20_000 {
		formatted := GenerateCNS()
		if !cnsRefValid(string(formatted)) || !formatted.IsValid() {
			t.Fatalf("GenerateCNS produced invalid CNS: %q", formatted)
		}
		raw := CNS(string(formatted[0:3]) + string(formatted[4:8]) + string(formatted[9:13]) + string(formatted[14:18]))
		if !raw.IsValid() || raw.String() != string(formatted) {
			t.Fatalf("raw round-trip failed for %q", formatted)
		}
		if formatted.String() != string(formatted) {
			t.Fatalf("formatted.String() = %q, want %q", formatted.String(), formatted)
		}
	}
}

func BenchmarkCNS_String18(b *testing.B) {
	const cns = CNS("708 5213 3185 0008")
	b.ReportAllocs()
	for range b.N {
		stringSink = cns.String()
	}
}

func BenchmarkCNS_String15(b *testing.B) {
	const cns = CNS("708521331850008")
	b.ReportAllocs()
	for range b.N {
		stringSink = cns.String()
	}
}

func BenchmarkCNS_IsValid18Batch(b *testing.B) {
	cnss := make([]CNS, 4096)
	for i := range cnss {
		cnss[i] = GenerateCNS()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		boolSink = cnss[i&4095].IsValid()
	}
}

func TestGenerateCNSConcurrent(t *testing.T) {
	const workers = 8
	const perWorker = 50_000
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for range perWorker {
				cns := GenerateCNSConcurrent()
				if !cns.IsValid() || !cnsRefValid(string(cns)) {
					t.Errorf("invalid CNS generated concurrently: %s", string(cns))
					return
				}
			}
		}()
	}
	wg.Wait()
}

func BenchmarkGenerateCNSConcurrent(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		var local CNS
		for pb.Next() {
			local = GenerateCNSConcurrent()
		}
		if local != "" && len(local) != 18 {
			b.Errorf("unexpected cns len: %d", len(local))
		}
	})
}
