package consumer

import (
	"net/http"
	"strings"
	"testing"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"

	amf_context "github.com/free5gc/amf/internal/context"
	"github.com/free5gc/amf/pkg/factory"
	"github.com/free5gc/openapi"
	"github.com/free5gc/openapi/models"
	Nsmf_PDUSession "github.com/free5gc/openapi/smf/PDUSess"
)

func withGeoSatelliteIds(t *testing.T) *models.PlmnId {
	t.Helper()
	// Do not run in parallel: AMFContext is shared by the package.
	self := amf_context.GetSelf()
	oldIds, oldCategories := self.GeoSatelliteIdPool, self.SatelliteBackhaulPool
	t.Cleanup(func() { self.GeoSatelliteIdPool, self.SatelliteBackhaulPool = oldIds, oldCategories })
	plmn := &models.PlmnId{Mcc: "208", Mnc: "93"}
	self.GeoSatelliteIdPool = make(map[string]string)
	self.SatelliteBackhaulPool = make(map[string]models.SatelliteBackhaulCategory)
	self.LoadSatelliteBackhaul([]factory.SatelliteBackhaul{
		{
			Category: models.SatelliteBackhaulCategory_GEO, PlmnId: plmn, GnbIds: []string{"000102"},
			GeoSatelliteId: "geo-1",
		},
		{
			Category: models.SatelliteBackhaulCategory_GEO, PlmnId: plmn, GnbIds: []string{"000103"},
			GeoSatelliteId: "geo-2",
		},
	})
	return plmn
}

func TestBuildCreateSmContextRequestGeoSatelliteId(t *testing.T) {
	plmn := withGeoSatelliteIds(t)
	self := amf_context.GetSelf()
	oldGuamiList := self.ServedGuamiList
	t.Cleanup(func() { self.ServedGuamiList = oldGuamiList })
	self.ServedGuamiList = []models.Guami{{PlmnId: &models.PlmnIdNid{Mcc: "208", Mnc: "93"}, AmfId: testAmfID}}

	for name, tc := range map[string]struct {
		gnbID string
		want  string
	}{
		"gNB with a GEO satellite ID": {"000102", "geo-1"},
		"gNB without one":             {"ffffff", ""},
	} {
		t.Run(name, func(t *testing.T) {
			ue := &amf_context.AmfUe{RanUe: map[models.AccessType]*amf_context.RanUe{
				models.AccessType_3_GPP_ACCESS: {Ran: &amf_context.AmfRan{RanId: &models.GlobalRanNodeId{
					PlmnId: plmn, GNbId: &models.GNbId{BitLength: 24, GNBValue: tc.gnbID},
				}}},
			}}
			smContext := amf_context.NewSmContext(5)
			smContext.SetAccessType(models.AccessType_3_GPP_ACCESS)

			data := (&nsmfService{}).buildCreateSmContextRequest(ue, smContext, nil)
			require.Equal(t, tc.want, data.GeoSatelliteId)
		})
	}
}

func TestSendUpdateSmContextRequestGeoSatelliteId(t *testing.T) {
	plmn := withGeoSatelliteIds(t)
	ranAt := func(gnbID string) *amf_context.AmfRan {
		return &amf_context.AmfRan{RanId: &models.GlobalRanNodeId{
			PlmnId: plmn, GNbId: &models.GNbId{BitLength: 24, GNBValue: gnbID},
		}}
	}
	openapi.InterceptInnerHttp2Client(t, false)
	gock.Flush()
	t.Cleanup(gock.OffAll)

	s := &nsmfService{PDUSessionClients: make(map[string]*Nsmf_PDUSession.APIClient)}
	smContext := amf_context.NewSmContext(5)
	smContext.SetSmContextRef("urn:uuid:5b3a8d58-79e6-4f1a-9bd5-4a6e0c9c6e33")
	smContext.SetSmfUri("http://smf.example:8000")
	smContext.SetGeoSatelliteId("geo-1")
	activate := func(ran *amf_context.AmfRan) {
		smContext.ActivateUpCnx(ran, &amf_context.RanUe{}, func() bool {
			_, _, _, err := s.SendUpdateSmContextRequest(smContext,
				&models.Smf_PDUSess_SmContextUpdateData{UpCnxState: models.Smf_PDUSess_UpCnxState_ACTIVATING}, nil, nil)
			return err == nil
		})
	}

	bodies := satBackhaulSmfMock(t, http.StatusNoContent)
	activate(ranAt("000102")) // the satellite the SMF was told
	activate(ranAt("000103")) // another GEO satellite
	activate(ranAt("000103")) // unchanged

	require.Len(t, *bodies, 3)
	require.NotContains(t, (*bodies)[0], "geoSatelliteId")
	require.True(t, strings.Contains((*bodies)[1], `"geoSatelliteId":"geo-2"`), (*bodies)[1])
	require.NotContains(t, (*bodies)[2], "geoSatelliteId")
}
