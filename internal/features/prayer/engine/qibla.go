package engine

import "math"

// Kaaba coordinates.
const (
	KaabaLat = 21.4225
	KaabaLon = 39.8262
	earthKm  = 6371.0088
)

// Qibla returns the initial great-circle bearing (degrees clockwise from true
// north, 0..360) and the distance in kilometres from a location to the Kaaba.
func Qibla(lat, lng float64) (bearing float64, distanceKm float64) {
	lat1 := rad(lat)
	lat2 := rad(KaabaLat)
	dLon := rad(KaabaLon - lng)
	y := math.Sin(dLon) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) - math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLon)
	bearing = deg(math.Atan2(y, x))
	if bearing < 0 {
		bearing += 360
	}
	if bearing >= 360 {
		bearing -= 360
	}
	// Haversine distance.
	dLat := lat2 - lat1
	dLng := dLon
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return bearing, earthKm * c
}
