package br

import (
	"sync"
	"testing"
)

var cnhSink CNH

func BenchmarkGenerateCNH(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		cnhSink = GenerateCNH()
	}
}

func TestGenerateCNH(t *testing.T) {
	for range 1_000_000 {
		if cnh := GenerateCNH(); !cnh.IsValid() {
			t.Errorf("invalid CNH generated: %s", string(cnh))
		}
	}
}

func BenchmarkCNH_IsValid(b *testing.B) {
	const cnh = CNH("96300689842")
	if !cnh.IsValid() {
		b.Error("invalid cnh on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for range b.N {
		boolSink = cnh.IsValid()
	}
}

func BenchmarkCNH_IsValidInvalid(b *testing.B) {
	const cnh = CNH("96300689843")
	if cnh.IsValid() {
		b.Error("valid cnh on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for range b.N {
		boolSink = cnh.IsValid()
	}
}

func BenchmarkCNH_String(b *testing.B) {
	const cnh = CNH("96300689842")
	if !cnh.IsValid() {
		b.Error("invalid cnh on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for range b.N {
		stringSink = cnh.String()
	}
}

func TestCNH_IsValid(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cnh   CNH
		valid bool
	}{
		{
			name:  "raw CNH 1",
			cnh:   CNH("96300689842"),
			valid: true,
		},
		{
			name:  "raw CNH 2",
			cnh:   CNH("74510118051"),
			valid: true,
		},
		{
			name:  "raw CNH 3",
			cnh:   CNH("93826104830"),
			valid: true,
		},
		{
			name:  "invalid first CNH digit",
			cnh:   CNH("96300689852"),
			valid: false,
		},
		{
			name:  "invalid first CNH digit",
			cnh:   CNH("96300689843"),
			valid: false,
		},
		{
			name:  "empty cnh",
			cnh:   CNH(""),
			valid: false,
		},
		{
			name:  "incorrect length cnh",
			cnh:   CNH("123"),
			valid: false,
		},
		{
			name:  "invalid characters",
			cnh:   CNH("aaaaaaaaaaa"),
			valid: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.cnh.IsValid() != tc.valid {
				t.Errorf(
					"\ncnh: %s\nshould be valid: %v\nis valid: %v",
					tc.cnh, tc.valid, tc.cnh.IsValid(),
				)
			}
		})
	}
}

func TestCNH_String(t *testing.T) {
	for _, tc := range []struct {
		name string
		cnh  CNH
		want string
	}{
		{
			name: "raw CNH",
			cnh:  CNH("96300689842"),
			want: "96300689842",
		},
		{
			name: "empty CNH",
			cnh:  CNH(""),
			want: "",
		},
		{
			name: "invalid",
			cnh:  CNH("123"),
			want: "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.cnh.String() != tc.want {
				t.Errorf(
					"\ncnh: %s\nshould be formatted like: %s\nis formatted like: %s",
					tc.cnh, tc.want, tc.cnh.String(),
				)
			}
		})
	}
}

func cnhRefValid(s string) bool {
	if len(s) != 11 {
		return false
	}
	var sum1, sum2 int
	for i := range 9 {
		c := s[i]
		if c < '0' || c > '9' {
			return false
		}
		d := int(c - '0')
		sum1 += (i + 2) * d
		sum2 += (i + 3) * d
	}
	if s[9] < '0' || s[9] > '9' || s[10] < '0' || s[10] > '9' {
		return false
	}
	d9 := int(s[9] - '0')
	d10 := int(s[10] - '0')
	e1 := 0
	if r := sum1 % 11; r >= 2 {
		e1 = 11 - r
	}
	if d9 != e1 {
		return false
	}
	sum2 += 2 * d9
	e2 := 0
	if r := sum2 % 11; r >= 2 {
		e2 = 11 - r
	}
	return d10 == e2
}

func TestCNH_AllByteMutationsAndDifferential(t *testing.T) {
	base := "96300689842"
	buf := make([]byte, len(base))
	for pos := range len(base) {
		copy(buf, base)
		for b := range 256 {
			buf[pos] = byte(b)
			s := string(buf)
			got := CNH(s).IsValid()
			want := cnhRefValid(s)
			if got != want {
				t.Fatalf("IsValid(%q) = %v, want %v (pos=%d, byte=%#x)", s, got, want, pos, b)
			}
			str := CNH(s).String()
			if want && str != s {
				t.Fatalf("String(%q) = %q, want %q", s, str, s)
			}
			if !want && str != "" {
				t.Fatalf("String(%q) = %q, want empty", s, str)
			}
		}
	}

	for range 20_000 {
		c := GenerateCNH()
		if !cnhRefValid(string(c)) || !c.IsValid() {
			t.Fatalf("GenerateCNH produced invalid CNH: %q", c)
		}
		if got := c.String(); got != string(c) {
			t.Fatalf("String(%q) = %q, want %q", c, got, c)
		}
	}
}

func BenchmarkCNH_IsValidBatch(b *testing.B) {
	cnhs := make([]CNH, 4096)
	for i := range cnhs {
		cnhs[i] = GenerateCNH()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		boolSink = cnhs[i&4095].IsValid()
	}
}

func TestGenerateCNHConcurrent(t *testing.T) {
	const workers = 8
	const perWorker = 50_000
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for range perWorker {
				cnh := GenerateCNHConcurrent()
				if !cnh.IsValid() || !cnhRefValid(string(cnh)) {
					t.Errorf("invalid CNH generated concurrently: %s", string(cnh))
					return
				}
			}
		}()
	}
	wg.Wait()
}

func BenchmarkGenerateCNHConcurrent(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		var local CNH
		for pb.Next() {
			local = GenerateCNHConcurrent()
		}
		if local != "" && len(local) != 11 {
			b.Errorf("unexpected cnh len: %d", len(local))
		}
	})
}
