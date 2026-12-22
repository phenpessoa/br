package br

import (
	"sync"
	"testing"
)

var plateSink Plate

func BenchmarkGeneratePlate(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		plateSink = GeneratePlate()
	}
}

func TestGeneratePlate(t *testing.T) {
	for range 1_000_000 {
		if plate := GeneratePlate(); !plate.IsValid() {
			t.Errorf("invalid Plate generated: %s", string(plate))
		}
	}
}

func BenchmarkPlate_IsValid8(b *testing.B) {
	const plate = Plate("BRA-2023")
	if !plate.IsValid() {
		b.Error("invalid plate on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		boolSink = plate.IsValid()
	}
}

func BenchmarkPlate_IsValid7(b *testing.B) {
	const plate = Plate("BRA2023")
	if !plate.IsValid() {
		b.Error("invalid plate on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		boolSink = plate.IsValid()
	}
}

func BenchmarkPlate_IsValidInvalid8(b *testing.B) {
	const plate = Plate("BRA-202A")
	if plate.IsValid() {
		b.Error("valid plate on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		boolSink = plate.IsValid()
	}
}

func BenchmarkPlate_IsValidInvalid7(b *testing.B) {
	const plate = Plate("BRA202A")
	if plate.IsValid() {
		b.Error("valid plate on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		boolSink = plate.IsValid()
	}
}

func BenchmarkPlate_String8Dash(b *testing.B) {
	const plate = Plate("BRA-2023")
	if !plate.IsValid() {
		b.Error("invalid plate on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		stringSink = plate.String()
	}
}

func BenchmarkPlate_String8Dot(b *testing.B) {
	const plate = Plate("BRA.2023")
	if !plate.IsValid() {
		b.Error("invalid plate on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		stringSink = plate.String()
	}
}

func BenchmarkPlate_String7(b *testing.B) {
	const plate = Plate("BRA2023")
	if !plate.IsValid() {
		b.Error("invalid plate on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		stringSink = plate.String()
	}
}

func BenchmarkPlate_String8DashLower(b *testing.B) {
	const plate = Plate("bra-2a23")
	if !plate.IsValid() {
		b.Error("invalid plate on benchmark")
		b.FailNow()
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		stringSink = plate.String()
	}
}

func TestPlate_IsValid(t *testing.T) {
	for _, tc := range []struct {
		name  string
		plate Plate
		valid bool
	}{
		{
			name:  "formatted BR 1 plate",
			plate: Plate("BRA-2023"),
			valid: true,
		},
		{
			name:  "formatted BR 2 plate",
			plate: Plate("BRA.2023"),
			valid: true,
		},
		{
			name:  "raw BR plate",
			plate: Plate("BRA2023"),
			valid: true,
		},
		{
			name:  "formatted Mercosul 1 plate",
			plate: Plate("BRA-2A23"),
			valid: true,
		},
		{
			name:  "formatted Mercosul 2 plate",
			plate: Plate("BRA.2A23"),
			valid: true,
		},
		{
			name:  "raw Mercosul plate",
			plate: Plate("BRA2A23"),
			valid: true,
		},
		{
			name:  "invalid plate 1",
			plate: Plate("BRA223"),
			valid: false,
		},
		{
			name:  "invalid plate 1",
			plate: Plate("BRA02023"),
			valid: false,
		},
		{
			name:  "invalid plate 1",
			plate: Plate("BRAA2023"),
			valid: false,
		},
		{
			name:  "invalid plate 2",
			plate: Plate("BRA-A023"),
			valid: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.plate.IsValid() != tc.valid {
				t.Errorf(
					"\nplate: %s\nshould be valid: %v\nis valid: %v",
					tc.plate, tc.valid, tc.plate.IsValid(),
				)
			}
		})
	}
}

func TestPlate_String(t *testing.T) {
	for _, tc := range []struct {
		name  string
		plate Plate
		want  string
	}{
		{
			name:  "invalid plate",
			plate: Plate("34fsd"),
			want:  "",
		},
		{
			name:  "raw plate",
			plate: Plate("BRA2023"),
			want:  "BRA-2023",
		},
		{
			name:  "already formatted plate",
			plate: Plate("BRA-2023"),
			want:  "BRA-2023",
		},
		{
			name:  "dot formatted plate",
			plate: Plate("BRA.2023"),
			want:  "BRA-2023",
		},
		{
			name:  "lowercase mercosul plate",
			plate: Plate("bra-2a23"),
			want:  "BRA-2A23",
		},
		{
			name:  "lowercase raw plate",
			plate: Plate("bra2023"),
			want:  "BRA-2023",
		},
		{
			name:  "lowercase dot plate",
			plate: Plate("bra.2a23"),
			want:  "BRA-2A23",
		},
		{
			name:  "mixed case mercosul plate",
			plate: Plate("Bra-2a23"),
			want:  "BRA-2A23",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.plate.String() != tc.want {
				t.Errorf(
					"\nplate: %s\nshould be formatted like: %s\nis formatted like: %s",
					tc.plate, tc.want, tc.plate.String(),
				)
			}
		})
	}
}

func plateRefValid(s string) bool {
	var raw [7]byte
	switch len(s) {
	case 7:
		copy(raw[:], s)
	case 8:
		if s[3] != '-' && s[3] != '.' {
			return false
		}
		copy(raw[0:3], s[0:3])
		copy(raw[3:7], s[4:8])
	default:
		return false
	}

	isAlpha := func(b byte) bool {
		return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
	}
	isDig := func(b byte) bool {
		return b >= '0' && b <= '9'
	}
	return isAlpha(raw[0]) && isAlpha(raw[1]) && isAlpha(raw[2]) &&
		isDig(raw[3]) && (isDig(raw[4]) || isAlpha(raw[4])) &&
		isDig(raw[5]) && isDig(raw[6])
}

func TestPlate_AllByteMutationsAndDifferential(t *testing.T) {
	bases := []string{
		"BRA-2023",
		"BRA.2023",
		"BRA2023",
		"bra-2a23",
		"bra.2a23",
		"bra2a23",
		"BRA-2Z23",
		"BRA2A23",
	}

	for _, base := range bases {
		buf := make([]byte, len(base))
		for pos := range len(base) {
			copy(buf, base)
			for b := range 256 {
				buf[pos] = byte(b)
				s := string(buf)
				got := Plate(s).IsValid()
				want := plateRefValid(s)
				if got != want {
					t.Fatalf("IsValid(%q) = %v, want %v (pos=%d, byte=%#x)", s, got, want, pos, b)
				}
				str := Plate(s).String()
				if want {
					if len(str) != 8 || str[3] != '-' || !plateRefValid(str) {
						t.Fatalf("String(%q) = %q, want valid XXX-XXXX plate", s, str)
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

	for range 20_000 {
		p := GeneratePlate()
		if !plateRefValid(string(p)) || !p.IsValid() {
			t.Fatalf("GeneratePlate produced invalid plate: %q", p)
		}
		if got := p.String(); got != string(p) {
			t.Fatalf("String(%q) = %q, want %q", p, got, p)
		}
		raw := Plate(string(p[0:3]) + string(p[4:8]))
		if !raw.IsValid() || raw.String() != string(p) {
			t.Fatalf("raw round-trip failed for %q", p)
		}
	}
}

func BenchmarkPlate_IsValid8Batch(b *testing.B) {
	plates := make([]Plate, 4096)
	for i := range plates {
		plates[i] = GeneratePlate()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		boolSink = plates[i&4095].IsValid()
	}
}

func TestGeneratePlateConcurrent(t *testing.T) {
	const workers = 8
	const perWorker = 50_000
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for range perWorker {
				plate := GeneratePlateConcurrent()
				if !plate.IsValid() || !plateRefValid(string(plate)) {
					t.Errorf("invalid Plate generated concurrently: %s", string(plate))
					return
				}
			}
		}()
	}
	wg.Wait()
}

func BenchmarkGeneratePlateConcurrent(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		var local Plate
		for pb.Next() {
			local = GeneratePlateConcurrent()
		}
		if local != "" && len(local) != 8 {
			b.Errorf("unexpected plate len: %d", len(local))
		}
	})
}
