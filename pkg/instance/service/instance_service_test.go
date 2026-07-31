package instance_service

import "testing"

func TestShouldRestartRuntimeClient(t *testing.T) {
	tests := []struct {
		name       string
		immediate  bool
		exists     bool
		connected  bool
		shouldRest bool
	}{
		{name: "explicit reconnect recovers stale client", immediate: true, exists: true, connected: false, shouldRest: true},
		{name: "webhook-only update does not interrupt startup", immediate: false, exists: true, connected: false, shouldRest: false},
		{name: "connected client is kept", immediate: true, exists: true, connected: true, shouldRest: false},
		{name: "missing client follows normal startup path", immediate: true, exists: false, connected: false, shouldRest: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := shouldRestartRuntimeClient(test.immediate, test.exists, test.connected); got != test.shouldRest {
				t.Fatalf("got %t, want %t", got, test.shouldRest)
			}
		})
	}
}
