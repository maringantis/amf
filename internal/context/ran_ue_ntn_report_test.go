package context

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/free5gc/amf/internal/logger"
	"github.com/free5gc/ngap/aper"
	"github.com/free5gc/ngap/ie"
	"github.com/free5gc/openapi/models"
)

func TestUserLocationCarriesNtnTaiInfo(t *testing.T) {
	plmn := aper.OctetString{0x02, 0xf8, 0x39}
	nrLocation := func(exts ...ie.UserLocationInformationNRExtIEs) *ie.UserLocationInformation {
		nr := &ie.UserLocationInformationNR{
			NRCGI: &ie.NRCGI{
				PLMNIdentity:   &ie.PLMNIdentity{Value: plmn},
				NRCellIdentity: &ie.NRCellIdentity{Value: aper.BitString{Bytes: []byte{0, 0, 0, 0, 0x10}, BitLength: 36}},
			},
			TAI: &ie.TAI{PLMNIdentity: &ie.PLMNIdentity{Value: plmn}, TAC: &ie.TAC{Value: aper.OctetString{0, 0, 1}}},
		}
		if len(exts) > 0 {
			nr.IEExtensions = &ie.ProtocolExtensionContainerUserLocationInformationNRExtIEs{List: exts}
		}
		return &ie.UserLocationInformation{Choice: nr}
	}
	ranUe := &RanUe{Log: logger.NgapLog}

	ext := nrNTNTAIInformationExtIEs(plmn, aper.OctetString{0, 0, 2})
	ext.NRNTNTAIInformation.UELocationDerivedTACInNRNTN = &ie.TAC{Value: aper.OctetString{0, 0, 0x0a}}
	ranUe.UpdateLocation(nrLocation(ext))

	require.Equal(t, &models.NtnTaiInfo{
		PlmnId:     &models.PlmnIdNid{Mcc: "208", Mnc: "93"},
		TacList:    []string{"000002"},
		DerivedTac: "00000a",
	}, ranUe.LocationCopy().NrLocation.NtnTaiInfo)

	ranUe.UpdateLocation(nrLocation())
	require.Nil(t, ranUe.LocationCopy().NrLocation.NtnTaiInfo)
}
