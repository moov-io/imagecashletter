// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package imagecashletter

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestICLWrite writes an ICL File
func TestICLWrite(t *testing.T) {
	file := NewFile().SetHeader(mockFileHeader())

	// Create CheckDetail
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	cd.AddImageViewDetail(mockImageViewDetail())
	cd.AddImageViewData(mockImageViewData())
	cd.AddImageViewAnalysis(mockImageViewAnalysis())
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	// CheckDetail 2
	cdTwo := mockCheckDetail()
	cdTwo.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cdTwo.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cdTwo.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	cdTwo.AddImageViewDetail(mockImageViewDetail())
	cdTwo.AddImageViewData(mockImageViewData())
	cdTwo.AddImageViewAnalysis(mockImageViewAnalysis())
	bundle.AddCheckDetail(cdTwo)

	// Create ReturnDetail
	rd := mockReturnDetail()
	rd.AddReturnDetailAddendumA(mockReturnDetailAddendumA())
	rd.AddReturnDetailAddendumB(mockReturnDetailAddendumB())
	rd.AddReturnDetailAddendumC(mockReturnDetailAddendumC())
	rd.AddReturnDetailAddendumD(mockReturnDetailAddendumD())
	rd.AddImageViewDetail(mockImageViewDetail())
	rd.AddImageViewData(mockImageViewData())
	rd.AddImageViewAnalysis(mockImageViewAnalysis())
	returnBundle := NewBundle(mockBundleHeader())
	returnBundle.BundleHeader.BundleSequenceNumber = "2"
	returnBundle.AddReturnDetail(rd)

	rdTwo := mockReturnDetail()
	rdTwo.AddReturnDetailAddendumA(mockReturnDetailAddendumA())
	rdTwo.AddReturnDetailAddendumB(mockReturnDetailAddendumB())
	rdTwo.AddReturnDetailAddendumC(mockReturnDetailAddendumC())
	rdTwo.AddReturnDetailAddendumD(mockReturnDetailAddendumD())
	rdTwo.AddImageViewDetail(mockImageViewDetail())
	rdTwo.AddImageViewData(mockImageViewData())
	rdTwo.AddImageViewAnalysis(mockImageViewAnalysis())
	returnBundle.AddReturnDetail(rdTwo)

	// Create CashLetter
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	cl.AddBundle(returnBundle)
	require.NoError(t, cl.Create())
	file.AddCashLetter(cl)

	clTwo := NewCashLetter(mockCashLetterHeader())
	clTwo.CashLetterHeader.CashLetterID = "A2"
	clTwo.AddBundle(bundle)
	clTwo.AddBundle(returnBundle)
	require.NoError(t, clTwo.Create())
	file.AddCashLetter(clTwo)

	// Create file
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	b := &bytes.Buffer{}
	f := NewWriter(b)
	require.NoError(t, f.Write(file))

	r := NewReader(strings.NewReader(b.String()))
	_, err := r.Read()
	require.NoError(t, err)
	require.NoError(t, r.File.Validate())
}

// TestICLWriteCreditItem writes an ICL file with a CreditItem
func TestICLWriteCreditItem(t *testing.T) {
	file := NewFile().SetHeader(mockFileHeader())

	// CreditItem
	ci := mockCreditItem()

	// Create CheckDetail
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	cd.AddImageViewDetail(mockImageViewDetail())
	cd.AddImageViewData(mockImageViewData())
	cd.AddImageViewAnalysis(mockImageViewAnalysis())
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	// CheckDetail 2
	cdTwo := mockCheckDetail()
	cdTwo.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cdTwo.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cdTwo.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	cdTwo.AddImageViewDetail(mockImageViewDetail())
	cdTwo.AddImageViewData(mockImageViewData())
	cdTwo.AddImageViewAnalysis(mockImageViewAnalysis())
	bundle.AddCheckDetail(cdTwo)

	// Create CashLetter
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddCreditItem(ci)
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())
	file.AddCashLetter(cl)

	clTwo := NewCashLetter(mockCashLetterHeader())
	clTwo.CashLetterHeader.CashLetterID = "A2"
	clTwo.AddBundle(bundle)

	require.NoError(t, clTwo.Create())
	file.AddCashLetter(clTwo)

	// Create file
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	b := &bytes.Buffer{}
	f := NewWriter(b)
	require.NoError(t, f.Write(file))

	r := NewReader(strings.NewReader(b.String()))
	_, err := r.Read()
	require.NoError(t, err)
	require.NoError(t, r.File.Validate())
}

// TestICLWriteCreditRecord writes an ICL file with a Credit record
func TestICLWriteCreditRecord(t *testing.T) {
	file := NewFile().SetHeader(mockFileHeader())

	// CreditItem
	ci := mockCredit()

	// Create CheckDetail
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	cd.AddImageViewDetail(mockImageViewDetail())
	cd.AddImageViewData(mockImageViewData())
	cd.AddImageViewAnalysis(mockImageViewAnalysis())
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	// CheckDetail 2
	cdTwo := mockCheckDetail()
	cdTwo.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cdTwo.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cdTwo.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	cdTwo.AddImageViewDetail(mockImageViewDetail())
	cdTwo.AddImageViewData(mockImageViewData())
	cdTwo.AddImageViewAnalysis(mockImageViewAnalysis())
	bundle.AddCheckDetail(cdTwo)

	// Create CashLetter
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddCredit(ci)
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())
	file.AddCashLetter(cl)

	clTwo := NewCashLetter(mockCashLetterHeader())
	clTwo.CashLetterHeader.CashLetterID = "A2"
	clTwo.AddBundle(bundle)

	require.NoError(t, clTwo.Create())
	file.AddCashLetter(clTwo)

	// Create file
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	b := &bytes.Buffer{}
	f := NewWriter(b)
	require.NoError(t, f.Write(file))

	r := NewReader(strings.NewReader(b.String()))
	_, err := r.Read()
	require.NoError(t, err)
	require.NoError(t, r.File.Validate())
}

// TestICLWriteRoutingNumberSummary writes an ICL file with a RoutingNumberSummary
func TestICLWriteRoutingNumber(t *testing.T) {
	file := NewFile().SetHeader(mockFileHeader())

	// RoutingNumberSummary
	rns := mockRoutingNumberSummary()

	// Create CheckDetail
	cd := mockCheckDetail()
	cd.AddCheckDetailAddendumA(mockCheckDetailAddendumA())
	cd.AddCheckDetailAddendumB(mockCheckDetailAddendumB())
	cd.AddCheckDetailAddendumC(mockCheckDetailAddendumC())
	cd.AddImageViewDetail(mockImageViewDetail())
	cd.AddImageViewData(mockImageViewData())
	cd.AddImageViewAnalysis(mockImageViewAnalysis())
	bundle := NewBundle(mockBundleHeader())
	bundle.AddCheckDetail(cd)

	// Create CashLetter
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	cl.AddRoutingNumberSummary(rns)
	require.NoError(t, cl.Create())
	file.AddCashLetter(cl)

	// Create file
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	b := &bytes.Buffer{}
	f := NewWriter(b)
	require.NoError(t, f.Write(file))

	r := NewReader(strings.NewReader(b.String()))
	_, err := r.Read()
	require.NoError(t, err)
	require.NoError(t, r.File.Validate())

	// The parsed RoutingNumberSummary should keep the values that were written
	summaries := r.File.CashLetters[0].GetRoutingNumberSummary()
	require.Len(t, summaries, 1)
	require.Equal(t, rns.CashLetterRoutingNumber, summaries[0].CashLetterRoutingNumber)
	require.Equal(t, rns.RoutingNumberTotalAmount, summaries[0].RoutingNumberTotalAmount)
	require.Equal(t, rns.RoutingNumberItemCount, summaries[0].RoutingNumberItemCount)
	require.Equal(t, rns.String(), summaries[0].String())
}

func TestICLWrite_VariableLengthOption(t *testing.T) {
	fileBytes, err := os.ReadFile(filepath.Join("test", "testdata", "valid-ascii.x937"))
	require.NoError(t, err)

	fd := bytes.NewReader(fileBytes)
	r := NewReader(fd, ReadVariableLineLengthOption())
	file, err := r.Read()
	require.NoError(t, err)

	b := &bytes.Buffer{}
	w := NewWriter(b, WriteVariableLineLengthOption())
	require.NoError(t, w.Write(&file))
	require.Equal(t, fileBytes, b.Bytes())
}

func TestWriteLine_VariableLengthPrefixMatchesBytes(t *testing.T) {
	iv := NewImageViewData()
	iv.EceInstitutionRoutingNumber = "121042882"
	iv.LengthImageReferenceKey = "0000"
	iv.LengthDigitalSignature = "0"
	iv.LengthImageData = "0000001"
	// Extra image bytes used to be written while the 4-byte prefix counted record.String(),
	// so a reader treated them as the next record. The prefix now matches the bytes written,
	// and the image is truncated to the declared length.
	iv.ImageData = []byte{0x20, 0x00, 0x00, 0x00, 0x50, 0xF2, 0xF5}

	var buf bytes.Buffer
	w := NewWriter(&buf, WriteVariableLineLengthOption(), WriteEbcdicEncodingOption())
	require.NoError(t, w.writeLine(&iv))
	w.Flush()

	out := buf.Bytes()
	require.Greater(t, len(out), 4)
	require.Equal(t, uint32(len(out)-4), binary.BigEndian.Uint32(out[:4]))
	require.Equal(t, "0000001", iv.LengthImageDataField())
	require.Equal(t, 1, len(iv.imageDataBytes()))
}

func TestICLWrite_EbcdicEncodingOption(t *testing.T) {
	fileBytes, err := os.ReadFile(filepath.Join("test", "testdata", "valid-ebcdic.x937"))
	require.NoError(t, err)

	fd := bytes.NewReader(fileBytes)
	r := NewReader(fd, ReadVariableLineLengthOption(), ReadEbcdicEncodingOption())
	file, err := r.Read()
	require.NoError(t, err)

	b := &bytes.Buffer{}
	w := NewWriter(b, WriteVariableLineLengthOption(), WriteEbcdicEncodingOption())
	require.NoError(t, w.Write(&file))
	require.Equal(t, fileBytes, b.Bytes())
}

func TestWriter_ImageViewValidationNoError(t *testing.T) {
	cd := &CheckDetail{
		ImageViewDetail: []ImageViewDetail{
			mockImageViewDetail(),
		},
		ImageViewData: []ImageViewData{
			mockImageViewData(),
		},
		ImageViewAnalysis: []ImageViewAnalysis{
			mockImageViewAnalysis(),
		},
	}

	var buf bytes.Buffer
	w := NewWriter(&buf)

	err := w.writeCheckImageView(cd)
	// should not be an error in this case
	require.NoError(t, err)

}

func TestWriter_ImageViewValidationDataMismatch(t *testing.T) {
	cd := &CheckDetail{
		ImageViewDetail: []ImageViewDetail{
			mockImageViewDetail(),
		},
		// empty imageViewdata parameter
		ImageViewData: []ImageViewData{},
		ImageViewAnalysis: []ImageViewAnalysis{
			mockImageViewAnalysis(),
		},
	}

	var buf bytes.Buffer
	w := NewWriter(&buf)

	err := w.writeCheckImageView(cd)
	require.Error(t, err)

	require.ErrorContains(t, err, "ImageViewData")
}

func TestWriter_ImageViewValidationAnalysisMismatch(t *testing.T) {
	cd := &CheckDetail{
		ImageViewDetail: []ImageViewDetail{
			mockImageViewDetail(),
		},
		ImageViewData: []ImageViewData{
			mockImageViewData(),
		},
		// empty imageViewAnalysis parameter
		ImageViewAnalysis: []ImageViewAnalysis{},
	}

	var buf bytes.Buffer
	w := NewWriter(&buf)

	err := w.writeCheckImageView(cd)
	require.Error(t, err)

	require.ErrorContains(t, err, "ImageViewAnalysis")
}
