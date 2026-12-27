package cloudapi

import "testing"

// Incomplete data must be rejected before anything is sent to the server.
func TestRequestTunnelTokenRequiresAllFields(t *testing.T) {
	for _, fields := range [][3]string{{"", "e", "p"}, {"n", "", "p"}, {"n", "e", ""}} {
		// The URL is invalid, so an attempted request would yield another error.
		_, err := RequestTunnelToken("invalid://", fields[0], fields[1], fields[2])
		if err == nil || err.Error() != "tunnel name, user email, and password are required" {
			t.Errorf("%q: unexpected error %v", fields, err)
		}
	}
}
