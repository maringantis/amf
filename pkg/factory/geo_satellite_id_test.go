package factory

import (
	"testing"

	"github.com/free5gc/openapi/models"
)

const testGeoSat1 = "geo-1"

func TestSatelliteBackhaul_validateGeoSatelliteId(t *testing.T) {
	plmn := &models.PlmnId{Mcc: "208", Mnc: "93"}
	tests := []struct {
		name     string
		category models.SatelliteBackhaulCategory
		id       string
		wantErr  bool
	}{
		{"GEO with a satellite ID", models.SatelliteBackhaulCategory_GEO, testGeoSat1, false},
		{"GEO without a satellite ID", models.SatelliteBackhaulCategory_GEO, "", false},
		{"LEO with a satellite ID", models.SatelliteBackhaulCategory_LEO, testGeoSat1, true},
		{"MEO with a satellite ID", models.SatelliteBackhaulCategory_MEO, testGeoSat1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := SatelliteBackhaul{
				Category: tt.category, PlmnId: plmn, GnbIds: []string{"000102"}, GeoSatelliteId: tt.id,
			}
			if _, err := item.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
