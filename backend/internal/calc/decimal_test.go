package calc

import (
	"errors"
	"strings"
	"testing"

	"github.com/cockroachdb/apd/v3"
)

// mustParse parses s or fails the test. It is the test-side counterpart of
// Parse for inputs that are known to be valid.
func mustParse(t testing.TB, s string) *apd.Decimal {
	t.Helper()
	d, err := Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return d
}

func TestParse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    string // Format of the result, when no error
		wantErr error
	}{
		{name: "integer", in: "42", want: "42"},
		{name: "negative decimal", in: "-12.5", want: "-12.5"},
		{name: "explicit plus", in: "+5", want: "5"},
		{name: "leading dot", in: ".5", want: "0.5"},
		{name: "trailing dot", in: "5.", want: "5"},
		{name: "surrounding whitespace", in: "  7 \n", want: "7"},
		{name: "scientific", in: "1e3", want: "1000"},
		{name: "scientific negative exponent", in: "2.5E-3", want: "0.0025"},
		{name: "keeps more digits than precision", in: "0.12345678901234567890123456789012345678", want: "0.12345678901234567890123456789012345678"},
		{name: "negative zero", in: "-0", want: "0"},
		{name: "zero with huge exponent", in: "0e99999", want: "0"},
		{name: "zero with exponent beyond int32", in: "-0.00e999999999999", want: "0"},
		{name: "largest exponent", in: "9e6144", want: "9E+6144"},
		{name: "smallest exponent", in: "1e-6143", want: "1E-6143"},

		{name: "empty", in: "", wantErr: ErrInvalidNumber},
		{name: "only whitespace", in: "   ", wantErr: ErrInvalidNumber},
		{name: "letters", in: "abc", wantErr: ErrInvalidNumber},
		{name: "double sign", in: "--1", wantErr: ErrInvalidNumber},
		{name: "two dots", in: "1.2.3", wantErr: ErrInvalidNumber},
		{name: "inner space", in: "1 000", wantErr: ErrInvalidNumber},
		{name: "underscore", in: "1_000", wantErr: ErrInvalidNumber},
		{name: "comma decimal", in: "1,5", wantErr: ErrInvalidNumber},
		{name: "hex", in: "0x10", wantErr: ErrInvalidNumber},
		{name: "dangling exponent", in: "1e", wantErr: ErrInvalidNumber},
		{name: "infinity", in: "Infinity", wantErr: ErrInvalidNumber},
		{name: "short infinity", in: "-inf", wantErr: ErrInvalidNumber},
		{name: "nan", in: "NaN", wantErr: ErrInvalidNumber},
		{name: "signaling nan", in: "sNaN", wantErr: ErrInvalidNumber},
		{name: "too long", in: "1" + strings.Repeat("0", maxInputLen), wantErr: ErrInvalidNumber},
		{name: "exponent above range", in: "1e6145", wantErr: ErrOutOfRange},
		{name: "exponent below range", in: "1e-6144", wantErr: ErrOutOfRange},
		{name: "exponent beyond int32", in: "1e999999999999", wantErr: ErrOutOfRange},
		{name: "negative exponent beyond int32", in: "-2.5e-999999999999", wantErr: ErrOutOfRange},
		{name: "exponent at int32 max", in: "1e2147483647", wantErr: ErrOutOfRange},
		{name: "malformed with huge exponent", in: "1.2.3e999999999999", wantErr: ErrInvalidNumber},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := Parse(tt.in)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Parse(%q) error = %v, want %v", tt.in, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tt.in, err)
			}
			if s := Format(got); s != tt.want {
				t.Errorf("Format(Parse(%q)) = %q, want %q", tt.in, s, tt.want)
			}
		})
	}
}

func TestParseAcceptsMaxLength(t *testing.T) {
	t.Parallel()

	in := "1" + strings.Repeat("0", maxInputLen-1)
	if _, err := Parse(in); err != nil {
		t.Fatalf("Parse of %d-character input: %v", len(in), err)
	}
}

func TestFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   *apd.Decimal
		want string
	}{
		{name: "trailing zeros removed", in: apd.New(150, -2), want: "1.5"},
		{name: "integer with trailing zeros", in: apd.New(1000, 0), want: "1000"},
		{name: "positive exponent shown plainly", in: apd.New(1, 3), want: "1000"},
		{name: "zero with exponent", in: apd.New(0, -5), want: "0"},
		{name: "negative zero", in: new(apd.Decimal).Neg(apd.New(0, 0)), want: "0"},
		{name: "negative", in: apd.New(-25, -1), want: "-2.5"},
		{name: "six leading zeros stay plain", in: apd.New(1, -6), want: "0.000001"},
		{name: "seven leading zeros go scientific", in: apd.New(1, -7), want: "1E-7"},
		{name: "33 integer digits stay plain", in: apd.New(1, 33), want: "1" + strings.Repeat("0", 33)},
		{name: "34 integer digits go scientific", in: apd.New(1, 34), want: "1E+34"},
		{name: "scientific keeps significant digits", in: apd.New(-123, 40), want: "-1.23E+42"},
		{name: "long integer goes scientific", in: mustParse(t, "1234567890123456789012345678901234567"), want: "1.234567890123456789012345678901234567E+36"},
		{name: "long integer with trailing zeros", in: mustParse(t, "12345678901234567890123456789012345000"), want: "1.2345678901234567890123456789012345E+37"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Format(tt.in); got != tt.want {
				t.Errorf("Format(%s) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// FuzzParse checks that Parse never panics, and that whatever it accepts
// survives a Format round trip with the same value.
func FuzzParse(f *testing.F) {
	for _, seed := range []string{"0", "-1.5", "1e3", "0.1", ".5", "9e6144", "NaN", "", "1e-6144", "  2  "} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, s string) {
		d, err := Parse(s)
		if err != nil {
			if !errors.Is(err, ErrInvalidNumber) && !errors.Is(err, ErrOutOfRange) {
				t.Fatalf("Parse(%q) returned an unclassified error: %v", s, err)
			}
			return
		}
		if d.Form != apd.Finite {
			t.Fatalf("Parse(%q) returned non-finite %s", s, d)
		}

		out := Format(d)
		// Format may be longer than maxInputLen, so re-read it without Parse.
		back, _, err := apd.NewFromString(out)
		if err != nil {
			t.Fatalf("Format(Parse(%q)) = %q, which does not parse: %v", s, out, err)
		}
		if back.Cmp(d) != 0 {
			t.Fatalf("round trip changed the value: %q -> %q", s, out)
		}
	})
}
