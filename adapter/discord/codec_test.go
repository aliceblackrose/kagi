package discord

import (
	"errors"
	"math"
	"math/bits"
	"slices"
	"testing"

	"github.com/aliceblackrose/kagi"
)

func TestCatalog(t *testing.T) {
	want := (uint64(1)<<53 - 1) &^ (uint64(1) << 47)
	if got := KnownMask(); got != want {
		t.Fatalf("KnownMask = %#x, want %#x", got, want)
	}
	var seen uint64
	nodes := make(map[kagi.Node]bool)
	for _, f := range Flags() {
		if bits.OnesCount64(f.Mask) != 1 || seen&f.Mask != 0 || nodes[f.Node] {
			t.Fatalf("invalid or duplicate flag: %+v", f)
		}
		if err := f.Node.Validate(); err != nil || f.Node.IsPattern() {
			t.Fatalf("invalid catalog node: %q", f.Node)
		}
		seen |= f.Mask
		nodes[f.Node] = true
		decoded, unknown := Decode(f.Mask)
		if !slices.Equal(decoded, []kagi.Node{f.Node}) || unknown != 0 {
			t.Fatalf("decode flag %+v: %v, %#x", f, decoded, unknown)
		}
		got, err := Encode(f.Node)
		if err != nil || got != f.Mask || !Has(got, f.Node) {
			t.Fatalf("encode flag %+v: %#x, %v", f, got, err)
		}
	}
	if got := Flags(); len(got) != 52 {
		t.Fatalf("catalog length = %d", len(got))
	}
	copy := Flags()
	copy[0] = Flag{}
	if Flags()[0].Mask != 1 {
		t.Fatal("catalog mutated through returned slice")
	}
}

func TestCodec(t *testing.T) {
	mask := uint64(1<<1 | 1<<2 | 1<<11 | 1<<63)
	nodes, unknown := Decode(mask)
	if !slices.Equal(nodes, []kagi.Node{KickMembers, BanMembers, SendMessages}) || unknown != 1<<63 {
		t.Fatalf("Decode = %v, %#x", nodes, unknown)
	}
	encoded, err := Encode(append(nodes, KickMembers)...)
	if err != nil || encoded|unknown != mask {
		t.Fatalf("round trip = %#x, %v", encoded, err)
	}
	for _, n := range []kagi.Node{"discord.*", "custom.ban", "", "discord.unknown"} {
		if got, err := Encode(BanMembers, n); got != 0 || !errors.Is(err, ErrUnknownNode) || Has(math.MaxUint64, n) {
			t.Errorf("invalid node %q: %#x, %v", n, got, err)
		}
	}
	if Has(1<<3, BanMembers) || !Has(1<<3, Administrator) {
		t.Fatal("raw checks must not expand Administrator")
	}
}

func TestDecimalMask(t *testing.T) {
	for _, n := range []uint64{0, 2048, math.MaxUint64} {
		if got, err := ParseMask(FormatMask(n)); err != nil || got != n {
			t.Fatalf("round trip %d = %d, %v", n, got, err)
		}
	}
	for _, raw := range []string{"", "-1", "+1", " 1", "0x10", "1.0", "18446744073709551616"} {
		if _, err := ParseMask(raw); !errors.Is(err, ErrInvalidMask) {
			t.Errorf("ParseMask(%q) error = %v", raw, err)
		}
	}
}

func FuzzRoundTrip(f *testing.F) {
	f.Add(uint64(0))
	f.Add(uint64(math.MaxUint64))
	f.Add(uint64(1 << 47))
	f.Fuzz(func(t *testing.T, mask uint64) {
		nodes, unknown := Decode(mask)
		encoded, err := Encode(nodes...)
		if err != nil || encoded|unknown != mask || encoded&unknown != 0 {
			t.Fatalf("round trip %#x = %#x + %#x, %v", mask, encoded, unknown, err)
		}
	})
}
