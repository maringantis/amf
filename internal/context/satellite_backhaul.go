package context

import (
	"strings"

	"github.com/free5gc/amf/pkg/factory"
	"github.com/free5gc/openapi/models"
)

func satelliteBackhaulKey(plmnID *models.PlmnId, gnbID string) string {
	return plmnID.Mcc + plmnID.Mnc + "-" + strings.ToLower(gnbID)
}

func (context *AMFContext) LoadSatelliteBackhaul(list []factory.SatelliteBackhaul) {
	if context.GeoSatelliteIdPool == nil {
		context.GeoSatelliteIdPool = make(map[string]string)
	}
	for _, item := range list {
		for _, gnbID := range item.GnbIds {
			context.SatelliteBackhaulPool[satelliteBackhaulKey(item.PlmnId, gnbID)] = item.Category
			if item.GeoSatelliteId != "" {
				context.GeoSatelliteIdPool[satelliteBackhaulKey(item.PlmnId, gnbID)] = item.GeoSatelliteId
			}
		}
	}
}

// SatelliteBackhaulCategory returns the configured satellite backhaul category of the gNB, or "" if
// the AMF is not aware of one.
func (context *AMFContext) SatelliteBackhaulCategory(ranID *models.GlobalRanNodeId) models.SatelliteBackhaulCategory {
	if ranID == nil || ranID.PlmnId == nil || ranID.GNbId == nil {
		return ""
	}
	return context.SatelliteBackhaulPool[satelliteBackhaulKey(ranID.PlmnId, ranID.GNbId.GNBValue)]
}

// GeoSatelliteId returns the configured GEO satellite ID of the gNB, or "" if there is none.
func (context *AMFContext) GeoSatelliteId(ranID *models.GlobalRanNodeId) string {
	if ranID == nil || ranID.PlmnId == nil || ranID.GNbId == nil {
		return ""
	}
	return context.GeoSatelliteIdPool[satelliteBackhaulKey(ranID.PlmnId, ranID.GNbId.GNBValue)]
}

// SetGeoSatelliteId keeps the GEO satellite ID signaled to the SMF.
func (c *SmContext) SetGeoSatelliteId(geoSatelliteId string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.geoSatelliteId = geoSatelliteId
}

// GeoSatelliteIdChange returns the GEO satellite ID to report to the SMF when the user plane is activated at a
// RAN node served through another GEO satellite than the SMF was told (TS 23.501 clause 5.43.2). It is "" if
// there is nothing to report.
func (c *SmContext) GeoSatelliteIdChange() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.activatingRan == nil {
		return ""
	}
	if current := GetSelf().GeoSatelliteId(c.activatingRan.RanId); current != c.geoSatelliteId {
		return current
	}
	return ""
}

// SetSatelliteBackhaulCat keeps the satellite backhaul category signaled to the SMF.
func (c *SmContext) SetSatelliteBackhaulCat(category models.SatelliteBackhaulCategory) {
	if category == models.SatelliteBackhaulCategory_NON_SATELLITE {
		category = ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.satBackhaulCat = category
}

// SatelliteBackhaulChange returns the satellite backhaul category to report to the SMF when the user plane is
// activated at a RAN node whose backhaul differs from what the SMF was told: its category, or non-satellite
// when it was told of a satellite backhaul (TS 23.501 clause 5.43.4). It is "" if there is nothing to report.
func (c *SmContext) SatelliteBackhaulChange() models.SatelliteBackhaulCategory {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.activatingRan == nil {
		return ""
	}
	current := GetSelf().SatelliteBackhaulCategory(c.activatingRan.RanId)
	switch current {
	case c.satBackhaulCat:
		return ""
	case "":
		return models.SatelliteBackhaulCategory_NON_SATELLITE
	default:
		return current
	}
}
