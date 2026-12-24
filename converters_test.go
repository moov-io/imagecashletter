// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestConverters_BlankDate checks that dates which aren't set are written as blanks. They are either
// conditional fields or, for records 32, 35 and 50, accepted as blank in FRB compatibility mode.
func TestConverters_BlankDate(t *testing.T) {
	rd := mockReturnDetail()
	rd.ForwardBundleDate = time.Time{}

	rdAddendumA := mockReturnDetailAddendumA()
	rdAddendumA.BOFDEndorsementDate = time.Time{}

	rdAddendumD := mockReturnDetailAddendumD()
	rdAddendumD.BOFDEndorsementBusinessDate = time.Time{}

	ivDetail := mockImageViewDetail()
	ivDetail.ImageCreatorDate = time.Time{}

	upe := mockUserPayeeEndorsement()
	upe.EndorsementDate = time.Time{}

	clc := mockCashLetterControl()
	clc.SettlementDate = time.Time{}

	tests := []struct {
		field    string
		record   FileRecord
		position int // first character of the date, counted from 1
	}{
		{"31 Forward Bundle Date", rd, 46},
		{"32 Endorsement Date", &rdAddendumA, 13},
		{"35 Endorsement Business Date", &rdAddendumD, 14},
		{"50 Image Creator Date", &ivDetail, 13},
		{"68 Endorsement Date", upe, 96},
		{"90 Settlement Date", clc, 58},
	}
	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			line := tt.record.String()
			require.Equal(t, "        ", line[tt.position-1:tt.position+7])
		})
	}
}

// TestCashLetterControl_BlankSettlementDate reads a record without a Settlement Date and writes it back.
func TestCashLetterControl_BlankSettlementDate(t *testing.T) {
	line := "900000010000000100000000100000000000000Wells Fargo               0              "

	clc := NewCashLetterControl()
	clc.Parse(line)
	require.NoError(t, clc.Validate())
	require.True(t, clc.SettlementDate.IsZero())
	require.Equal(t, line, clc.String())
}
