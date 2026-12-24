// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package imagecashletter

import (
	"strconv"
	"strings"
	"time"
)

// converters handles golang to imagecashletter type Converters
type converters struct{}

func (c *converters) parseNumField(r string) (s int) {
	s, _ = strconv.Atoi(strings.TrimSpace(r))
	return s
}

func (c *converters) parseStringField(r string) (s string) {
	s = strings.TrimSpace(r)
	return s
}

// stringToBytesField
func (c *converters) stringToBytesField(r string) (b []byte) {
	b = []byte(r)
	return b

}

// formatYYYYMMDDDate takes a time.Time and returns a string of YYYYMMDD. A date which isn't set is
// returned as blanks, because conditional fields that are not used shall be filled with blanks.
func (c *converters) formatYYYYMMDDDate(t time.Time) string {
	if t.IsZero() {
		return c.alphaField("", 8)
	}
	return t.Format("20060102")
}

// parseYYYMMDDDate returns a time.Time when passed time as YYYYMMDD
func (c *converters) parseYYYYMMDDDate(s string) time.Time {
	t, _ := time.Parse("20060102", s)
	return t
}

// formatSimpleTime returns a string of HHMM when  passed a time.Time
func (c *converters) formatSimpleTime(t time.Time) string {
	return t.Format("1504")
}

// parseSimpleTime returns a time.Time when passed a string of HHMM
func (c *converters) parseSimpleTime(s string) time.Time {
	t, _ := time.Parse("1504", s)
	return t
}

// alphaField Alphanumeric and Alphabetic fields are left-justified and space filled.
func (c *converters) alphaField(s string, max uint) string {
	ln := uint(len(s))
	if ln > max {
		return s[:max]
	}
	rem := max - ln
	if !validSizeUint(rem) {
		return ""
	} else {
		s += strings.Repeat(" ", int(rem))
	}
	return s
}

// numericField right-justified, unsigned, and zero filled
func (c *converters) numericField(n int, max uint) string {
	s := strconv.Itoa(n)
	ln := uint(len(s))
	if ln > max {
		return s[ln-max:]
	}

	rem := max - ln
	if !validSizeUint(rem) {
		return ""
	} else {
		s = strings.Repeat("0", int(rem)) + s
	}
	return s
}

// nbsmField is a numeric-blank/special MICR (NBSM) or numeric-blank/special MICR On-Us (NBSMOS)
// which are right-justified and blank filled
func (c *converters) nbsmField(s string, max uint) string {
	ln := uint(len(s))
	if ln > max {
		return s[ln-max:]
	}

	rem := max - ln
	if !validSizeUint(rem) {
		return ""
	} else {
		s = strings.Repeat(" ", int(rem)) + s
	}
	return s
}

// stringField slices to max length and zero filled
func (c *converters) stringField(s string, max uint) string {
	ln := uint(len(s))
	if ln > max {
		return s[:max]
	}

	rem := max - ln
	if !validSizeUint(rem) {
		return ""
	} else {
		s = strings.Repeat("0", int(rem)) + s
	}
	return s
}

// formatLengthField renders a declared X9 length into a fixed-width digit field.
// Out-of-range n writes 0. Digit fields always use numericField so values like "+1"
// or " 1" cannot zero-pad into a string Atoi will not parse. Space-padded fields
// keep the original pad when the raw string already fits (NB signature "0    ");
// a wider string is rewritten with numericField so the count is not truncated.
func (c *converters) formatLengthField(raw string, n, max int, width uint, spacePad bool) string {
	if n > max || n < 0 {
		return c.numericField(0, width)
	}
	if spacePad {
		if uint(len(raw)) > width {
			return c.numericField(n, width)
		}
		return c.alphaField(raw, width)
	}
	return c.numericField(n, width)
}
