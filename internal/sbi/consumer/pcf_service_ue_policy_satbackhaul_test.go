package consumer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	amf_context "github.com/free5gc/amf/internal/context"
	"github.com/free5gc/amf/pkg/factory"
	"github.com/free5gc/openapi/models"
	Npcf_UEPolicy "github.com/free5gc/openapi/pcf/UEPolCtrl"
)

// The UE Policy Association request carries the satellite backhaul category of the gNB serving the UE, so that the
// PCF may take a GEO satellite backhaul into account (TS 23.501 clause 5.43.2).
const uePolicySatSupi = "imsi-208930000000001"

func TestUEPolicyControlCreateSendsSatBackhaulCategory(t *testing.T) {
	// Do not run in parallel: AMFContext is shared by the package.
	self := amf_context.GetSelf()
	oldOAuth2Required := self.OAuth2Required.Load()
	oldServedGuamiList := self.ServedGuamiList
	oldPool := self.SatelliteBackhaulPool
	t.Cleanup(func() {
		self.OAuth2Required.Store(oldOAuth2Required)
		self.ServedGuamiList = oldServedGuamiList
		self.SatelliteBackhaulPool = oldPool
	})
	self.OAuth2Required.Store(false)
	plmn := &models.PlmnId{Mcc: "208", Mnc: "93"}
	self.ServedGuamiList = []models.Guami{{PlmnId: &models.PlmnIdNid{Mcc: "208", Mnc: "93"}, AmfId: testAmfID}}
	self.SatelliteBackhaulPool = make(map[string]models.SatelliteBackhaulCategory)
	self.LoadSatelliteBackhaul([]factory.SatelliteBackhaul{
		{Category: models.SatelliteBackhaulCategory_GEO, PlmnId: plmn, GnbIds: []string{"000102"}},
	})
	ranAt := func(gnbID string) *amf_context.AmfRan {
		return &amf_context.AmfRan{RanId: &models.GlobalRanNodeId{
			PlmnId: plmn, GNbId: &models.GNbId{BitLength: 24, GNBValue: gnbID},
		}}
	}

	testCases := []struct {
		name  string
		ranUe *amf_context.RanUe
		want  models.SatelliteBackhaulCategory
	}{
		{"gNB with a satellite backhaul", &amf_context.RanUe{Ran: ranAt("000102")}, models.SatelliteBackhaulCategory_GEO},
		{"gNB without one", &amf_context.RanUe{Ran: ranAt("ffffff")}, ""},
		{"RAN UE without a RAN", &amf_context.RanUe{}, ""},
		{"no RAN UE", nil, ""},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			type receivedBody struct {
				SatBackhaulCategory models.SatelliteBackhaulCategory `json:"satBackhaulCategory"`
			}
			received := make(chan receivedBody, 1)
			const policyPath = "/npcf-ue-policy-control/v1/policies"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body receivedBody
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode PCF request: %v", err)
					http.Error(w, "invalid JSON", http.StatusBadRequest)
					return
				}
				select {
				case received <- body:
				default:
					t.Error("received more than one policy creation request")
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Location", "http://"+r.Host+policyPath+"/ue-policy-test")
				w.WriteHeader(http.StatusCreated)
				if _, err := w.Write([]byte(`{"suppFeat":"0"}`)); err != nil {
					t.Errorf("write PCF response: %v", err)
				}
			}))
			defer server.Close()

			configuration := Npcf_UEPolicy.NewConfiguration()
			configuration.SetBasePath(server.URL)
			configuration.SetHTTPClient(server.Client())
			service := &npcfService{UEPolicyClients: map[string]*Npcf_UEPolicy.APIClient{
				server.URL: Npcf_UEPolicy.NewAPIClient(configuration),
			}}
			ue := &amf_context.AmfUe{
				Supi: uePolicySatSupi, PcfUri: server.URL, PlmnId: *plmn,
				RanUe: map[models.AccessType]*amf_context.RanUe{},
			}
			if tc.ranUe != nil {
				ue.RanUe[models.AccessType_3_GPP_ACCESS] = tc.ranUe
			}

			if _, err := service.UEPolicyControlCreate(ue, models.AccessType_3_GPP_ACCESS); err != nil {
				t.Fatalf("UEPolicyControlCreate: %v", err)
			}
			select {
			case got := <-received:
				if got.SatBackhaulCategory != tc.want {
					t.Errorf("satBackhaulCategory = %q, want %q", got.SatBackhaulCategory, tc.want)
				}
			default:
				t.Fatal("PCF did not receive a policy creation request")
			}
		})
	}
}
