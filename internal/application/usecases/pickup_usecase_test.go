package usecases

import (
	"testing"
)

func TestCalculateDistance(t *testing.T) {
	// Cubbon Park area, Bangalore
	lat1, lon1 := 12.9716, 77.5946
	// ~90 meters away
	lat2, lon2 := 12.9722, 77.5952
	// Hebbal (~7 km away)
	lat3, lon3 := 13.0350, 77.5970

	d1 := calculateDistance(lat1, lon1, lat2, lon2)
	d2 := calculateDistance(lat1, lon1, lat3, lon3)

	t.Logf("Distance 1 (adjacent): %.2f meters", d1)
	t.Logf("Distance 2 ( Hebbal ): %.2f meters", d2)

	if d1 > 150.0 {
		t.Errorf("Expected distance between adjacent points to be < 150m, got %.2f", d1)
	}

	if d2 < 5000.0 {
		t.Errorf("Expected distance to Hebbal to be > 5km, got %.2f", d2)
	}
}
