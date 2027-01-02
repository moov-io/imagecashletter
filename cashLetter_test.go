package imagecashletter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCashLetterPanics(t *testing.T) {
	var cl *CashLetter

	require.Nil(t, cl.GetBundles())
	require.Nil(t, cl.GetRoutingNumberSummary())
	require.Nil(t, cl.GetCreditItems())
}

// TestCashLetterNoBundle validates no Bundle when CashLetterHeader.RecordTypeIndicator = "N"
func TestCashLetterNoBundle(t *testing.T) {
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
	cl.GetHeader().RecordTypeIndicator = "N"
	cl.AddBundle(bundle)
	err := cl.Create()
	var e *CashLetterError
	require.ErrorAs(t, err, &e)
	require.Equal(t, "RecordTypeIndicator", e.FieldName)
}

// TestCashLetterNoRoutingNumberSummary validates no Bundle when CashLetterHeader.CollectionTypeIndicator is not
// 00, 01, 02
func TestCashLetterRoutingNumberSummary(t *testing.T) {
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
	cl.GetHeader().CollectionTypeIndicator = "03"
	cl.AddBundle(bundle)
	rns := mockRoutingNumberSummary()
	cl.AddRoutingNumberSummary(rns)
	err := cl.Create()
	var e *CashLetterError
	require.ErrorAs(t, err, &e)
	require.Equal(t, "CollectionTypeIndicator", e.FieldName)
}

func TestCashLetter_customSequenceNumber(t *testing.T) {
	// Create a forward check bundle
	checkBundleHeader := mockBundleHeader()
	checkBundleHeader.SetBundleSequenceNumber(564)
	checkBundle := NewBundle(checkBundleHeader)
	cd := mockCheckDetail()
	cd.SetEceInstitutionItemSequenceNumber(283)
	cd.AddendumCount = 4
	firstAddendumA := mockCheckDetailAddendumA()
	firstAddendumA.RecordNumber = 1
	firstAddendumA.BOFDItemSequenceNumber = "000000000111222"
	cd.AddCheckDetailAddendumA(firstAddendumA)
	secondAddendumA := mockCheckDetailAddendumA()
	secondAddendumA.RecordNumber = 2
	secondAddendumA.BOFDItemSequenceNumber = ""
	cd.AddCheckDetailAddendumA(secondAddendumA)
	firstAddendumC := mockCheckDetailAddendumC()
	firstAddendumC.RecordNumber = 1
	firstAddendumC.EndorsingBankItemSequenceNumber = "7"
	cd.AddCheckDetailAddendumC(firstAddendumC)
	secondAddendumC := mockCheckDetailAddendumC()
	secondAddendumC.RecordNumber = 2
	secondAddendumC.EndorsingBankItemSequenceNumber = ""
	cd.AddCheckDetailAddendumC(secondAddendumC)
	checkBundle.AddCheckDetail(cd)

	// Create a return bundle
	returnBundleHeader := mockBundleHeader()
	returnBundleHeader.BundleSequenceNumber = "" // test auto-increment behavior
	returnBundle := NewBundle(returnBundleHeader)
	rd := mockReturnDetail()
	rd.SetEceInstitutionItemSequenceNumber(4923)
	rd.AddendumCount = 4
	firstReturnAddendumA := mockReturnDetailAddendumA()
	firstReturnAddendumA.BOFDItemSequenceNumber = "000000000111222"
	rd.AddReturnDetailAddendumA(firstReturnAddendumA)
	secondReturnAddendumA := mockReturnDetailAddendumAWithoutBOFDItemSequenceNumber()
	secondReturnAddendumA.RecordNumber = 2
	rd.AddReturnDetailAddendumA(secondReturnAddendumA)
	firstReturnAddendumD := mockReturnDetailAddendumD()
	firstReturnAddendumD.EndorsingBankItemSequenceNumber = "000000000333444"
	rd.AddReturnDetailAddendumD(firstReturnAddendumD)
	secondReturnAddendumD := mockReturnDetailAddendumDWithoutEndorsingBankItemSequenceNumber()
	secondReturnAddendumD.RecordNumber = 2
	rd.AddReturnDetailAddendumD(secondReturnAddendumD)
	returnBundle.AddReturnDetail(rd)

	clh := mockCashLetterHeader()
	cl := NewCashLetter(clh)
	cl.AddBundle(checkBundle)
	cl.AddBundle(returnBundle)
	require.NoError(t, cl.Create())

	require.Len(t, cl.Bundles, 2)
	require.Equal(t, "0564", cl.Bundles[0].BundleHeader.BundleSequenceNumber)
	require.Equal(t, "0565", cl.Bundles[1].BundleHeader.BundleSequenceNumber)

	require.Len(t, cl.Bundles[0].Checks, 1)
	wantCheckSeq := "000000000000283"
	require.Equal(t, wantCheckSeq, cl.Bundles[0].Checks[0].EceInstitutionItemSequenceNumber)

	// CheckDetailAddendumA
	require.Len(t, cl.Bundles[0].Checks[0].CheckDetailAddendumA, 2)
	require.Equal(t, 1, cl.Bundles[0].Checks[0].CheckDetailAddendumA[0].RecordNumber)
	require.Equal(t, 2, cl.Bundles[0].Checks[0].CheckDetailAddendumA[1].RecordNumber)
	require.Equal(t, "000000000111222", cl.Bundles[0].Checks[0].CheckDetailAddendumA[0].BOFDItemSequenceNumber, "should not have overwritten custom sequence number")
	require.Equal(t, wantCheckSeq, cl.Bundles[0].Checks[0].CheckDetailAddendumA[1].BOFDItemSequenceNumber, "should have populated empty sequence number")

	// CheckDetailAddendumC
	require.Len(t, cl.Bundles[0].Checks[0].CheckDetailAddendumC, 2)
	require.Equal(t, 1, cl.Bundles[0].Checks[0].CheckDetailAddendumC[0].RecordNumber)
	require.Equal(t, 2, cl.Bundles[0].Checks[0].CheckDetailAddendumC[1].RecordNumber)
	require.Equal(t, "7", cl.Bundles[0].Checks[0].CheckDetailAddendumC[0].EndorsingBankItemSequenceNumber, "should not have overwritten custom sequence number")
	require.Equal(t, wantCheckSeq, cl.Bundles[0].Checks[0].CheckDetailAddendumC[1].EndorsingBankItemSequenceNumber, "should have populated empty sequence number")

	require.Len(t, cl.Bundles[1].Returns, 1)
	wantReturnSeq := "000000000004923"
	require.Equal(t, wantReturnSeq, cl.Bundles[1].Returns[0].EceInstitutionItemSequenceNumber)
	require.Len(t, cl.Bundles[1].Returns[0].ReturnDetailAddendumA, 2)
	require.Equal(t, "000000000111222", cl.Bundles[1].Returns[0].ReturnDetailAddendumA[0].BOFDItemSequenceNumber, "should not have overwritten custom sequence number")
	require.Equal(t, wantReturnSeq, cl.Bundles[1].Returns[0].ReturnDetailAddendumA[1].BOFDItemSequenceNumber, "should have populated empty sequence number")
	require.Len(t, cl.Bundles[1].Returns[0].ReturnDetailAddendumD, 2)
	require.Equal(t, "000000000333444", cl.Bundles[1].Returns[0].ReturnDetailAddendumD[0].EndorsingBankItemSequenceNumber, "should not have overwritten custom sequence number")
	require.Equal(t, wantReturnSeq, cl.Bundles[1].Returns[0].ReturnDetailAddendumD[1].EndorsingBankItemSequenceNumber, "should have populated empty sequence number")
}

// TestCashLetterValidate_NilHeader verifies basic structural check for CashLetterHeader
// is enforced even when SkipAll is set (to avoid later nil derefs in build/processing).
func TestCashLetterValidate_NilHeader(t *testing.T) {
	cl := CashLetter{} // no header set
	err := cl.Validate()
	require.Error(t, err)
	require.Equal(t, "nil CashLetterHeader", err.Error())
}

func TestCashLetterValidate_NilHeaderSkipAll(t *testing.T) {
	cl := CashLetter{}
	cl.SetValidation(&ValidateOpts{SkipAll: true})
	// Nil header check happens before SkipAll for structural safety
	err := cl.Validate()
	require.Error(t, err)
	require.Equal(t, "nil CashLetterHeader", err.Error())
}

func TestCashLetterBuild_NilHeader(t *testing.T) {
	cl := NewCashLetter(nil)
	err := cl.build()
	require.Error(t, err)
	require.Equal(t, "nil CashLetterHeader", err.Error())
}

func TestCashLetter_returnSequenceNumbers(t *testing.T) {
	bundle := NewBundle(mockBundleHeader())
	for _, seq := range []string{"", "", "4923", ""} {
		rd := mockReturnDetail()
		rd.EceInstitutionItemSequenceNumber = seq
		rd.AddendumCount = 0
		bundle.AddReturnDetail(rd)
	}

	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(bundle)
	require.NoError(t, cl.Create())

	// Returns without a sequence number are numbered like checks: one more than the item before
	want := []string{"000000000000001", "000000000000002", "000000000004923", "000000000004924"}
	require.Len(t, cl.Bundles[0].Returns, len(want))
	for i, rd := range cl.Bundles[0].Returns {
		require.Equal(t, want[i], rd.EceInstitutionItemSequenceNumber, "return %d", i)
	}
}

// TestCashLetterCreate_SettlementDate verifies that Create keeps a SettlementDate that is already set
// and uses the current date when there is none.
func TestCashLetterCreate_SettlementDate(t *testing.T) {
	cl := NewCashLetter(mockCashLetterHeader())
	cl.AddBundle(mockBundleChecks(t))

	settlementDate := time.Date(2018, time.September, 6, 0, 0, 0, 0, time.UTC)
	cl.GetControl().SettlementDate = settlementDate
	require.NoError(t, cl.Create())
	require.Equal(t, settlementDate, cl.GetControl().SettlementDate, "should not have overwritten settlement date")
	require.Equal(t, 1, cl.GetControl().CashLetterBundleCount)

	cl.GetControl().SettlementDate = time.Time{}
	require.NoError(t, cl.Create())
	require.WithinDuration(t, time.Now(), cl.GetControl().SettlementDate, time.Minute, "should have populated empty settlement date")

	cl.SetControl(nil)
	require.NoError(t, cl.Create())
	require.WithinDuration(t, time.Now(), cl.GetControl().SettlementDate, time.Minute, "should have populated missing control")
}

// TestCashLetterCreate_InvalidBundleSequenceNumber verifies that the error for an invalid Bundle
// has the sequence number that Create sets, so it tells which Bundle is invalid.
func TestCashLetterCreate_InvalidBundleSequenceNumber(t *testing.T) {
	noEntries := mockBundleChecks(t)
	noEntries.Checks = nil
	wrongCheckCount := mockBundleChecks(t)
	wrongCheckCount.Checks[0].AddendumCount = 9
	wrongReturnCount := mockBundleReturns(t)
	wrongReturnCount.Returns[0].AddendumCount = 9

	tests := []struct {
		name      string
		bundle    *Bundle
		fieldName string
	}{
		{"no entries", noEntries, "entries"},
		{"check addendum count", wrongCheckCount, "AddendumCount"},
		{"return addendum count", wrongReturnCount, "AddendumCount"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cl := NewCashLetter(mockCashLetterHeader())
			cl.AddBundle(mockBundleChecks(t))
			cl.AddBundle(tc.bundle)
			for _, b := range cl.Bundles {
				b.BundleHeader.BundleSequenceNumber = ""
			}

			var e *BundleError
			require.ErrorAs(t, cl.Create(), &e)
			require.Equal(t, tc.fieldName, e.FieldName)
			require.Equal(t, "0002", e.BundleSequenceNumber)
		})
	}
}
