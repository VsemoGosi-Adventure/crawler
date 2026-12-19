package provider

import (
	"encoding/json"
	"testing"
)

func TestTimepadLocationCoordinates(t *testing.T) {
	cases := []struct {
		name string
		data string
		want bool
	}{
		{name: "string pair", data: `{"coordinates":["55.75","37.62"]}`, want: true},
		{name: "numeric pair", data: `{"coordinates":[55.75,37.62]}`, want: true},
		{name: "named pair takes precedence", data: `{"latitude":55.75,"longitude":37.62,"coordinates":[1,2]}`, want: true},
		{name: "malformed pair", data: `{"coordinates":["unknown",37.62]}`},
		{name: "missing coordinates", data: `{"coordinates":null}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var loc timepadLocation
			if err := json.Unmarshal([]byte(tc.data), &loc); err != nil {
				t.Fatal(err)
			}
			lat, lon := loc.coordinates()
			if !tc.want {
				if lat != nil || lon != nil {
					t.Fatal("expected both coordinates to be absent")
				}
				return
			}
			if lat == nil || lon == nil {
				t.Fatal("expected both coordinates to be present")
			}
			if *lat != 55.75 || *lon != 37.62 {
				t.Fatalf("coordinates = (%v, %v), want (55.75, 37.62)", *lat, *lon)
			}
		})
	}
}
