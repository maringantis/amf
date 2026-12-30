package context

import (
	"testing"

	"github.com/free5gc/amf/pkg/factory"
	"github.com/free5gc/openapi/models"
)

// withGeoSatelliteId configures GEO satellite geo-1 for the gNB 000001, geo-2 for 000003, and GEO without a
// satellite ID for 000004.
const (
	testGeoSat1 = "geo-1"
	testGeoSat2 = "geo-2"
)

func withGeoSatelliteId(t *testing.T) {
	t.Helper()
	// Not run in parallel: AMFContext is shared by the package.
	self := GetSelf()
	oldPool, oldCategories := self.GeoSatelliteIdPool, self.SatelliteBackhaulPool
	t.Cleanup(func() { self.GeoSatelliteIdPool, self.SatelliteBackhaulPool = oldPool, oldCategories })
	self.GeoSatelliteIdPool = make(map[string]string)
	self.SatelliteBackhaulPool = make(map[string]models.SatelliteBackhaulCategory)
	plmn := &models.PlmnId{Mcc: "208", Mnc: "93"}
	self.LoadSatelliteBackhaul([]factory.SatelliteBackhaul{
		{
			Category: models.SatelliteBackhaulCategory_GEO, PlmnId: plmn, GnbIds: []string{"000001"},
			GeoSatelliteId: testGeoSat1,
		},
		{
			Category: models.SatelliteBackhaulCategory_GEO, PlmnId: plmn, GnbIds: []string{"000003"},
			GeoSatelliteId: testGeoSat2,
		},
		{Category: models.SatelliteBackhaulCategory_GEO, PlmnId: plmn, GnbIds: []string{"000004"}},
		{Category: models.SatelliteBackhaulCategory_LEO, PlmnId: plmn, GnbIds: []string{"000002"}},
	})
}

func TestGeoSatelliteId(t *testing.T) {
	withGeoSatelliteId(t)
	plmn := &models.PlmnId{Mcc: "208", Mnc: "93"}
	gnb := func(id string) *models.GlobalRanNodeId {
		return &models.GlobalRanNodeId{PlmnId: plmn, GNbId: &models.GNbId{BitLength: 24, GNBValue: id}}
	}
	tests := []struct {
		name string
		id   *models.GlobalRanNodeId
		want string
	}{
		{"listed gNB", gnb("000001"), testGeoSat1},
		{"hex case does not matter", gnb("00000A"), ""},
		{"GEO gNB without a satellite ID", gnb("000004"), ""},
		{"gNB of another category", gnb("000002"), ""},
		{"unlisted gNB", gnb("ffffff"), ""},
		{"no RAN node ID", nil, ""},
		{"no PLMN", &models.GlobalRanNodeId{GNbId: &models.GNbId{GNBValue: "000001"}}, ""},
		{"not a gNB", &models.GlobalRanNodeId{PlmnId: plmn, N3IwfId: "000001"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetSelf().GeoSatelliteId(tt.id); got != tt.want {
				t.Errorf("GeoSatelliteId() = %q, want %q", got, tt.want)
			}
		})
	}
}

// The GEO satellite ID reported when the user plane is activated follows what the SMF was told
// (TS 23.501 clause 5.43.2).
func TestGeoSatelliteIdChange(t *testing.T) {
	withGeoSatelliteId(t)
	tests := []struct {
		name     string
		signaled string
		ran      *AmfRan
		want     string
	}{
		{"newly served through a GEO satellite", "", ranAt("000001"), testGeoSat1},
		{"same satellite", testGeoSat1, ranAt("000001"), ""},
		{"another GEO satellite", testGeoSat1, ranAt("000003"), testGeoSat2},
		{"satellite ID not configured", testGeoSat1, ranAt("000004"), ""},
		{"terrestrial", "", ranAt("ffffff"), ""},
		{"RAN node without an ID", testGeoSat1, &AmfRan{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			smContext := NewSmContext(5)
			smContext.SetGeoSatelliteId(tt.signaled)

			var got string
			smContext.ActivateUpCnx(tt.ran, &RanUe{}, func() bool {
				got = smContext.GeoSatelliteIdChange()
				return true
			})
			if got != tt.want {
				t.Errorf("GeoSatelliteIdChange() = %q, want %q", got, tt.want)
			}
			if after := smContext.GeoSatelliteIdChange(); after != "" {
				t.Errorf("GeoSatelliteIdChange() after the activation = %q, want none", after)
			}
		})
	}
}
