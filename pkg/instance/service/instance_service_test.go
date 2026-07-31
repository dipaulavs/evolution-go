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

func TestApplyOptionalWebhook(t *testing.T) {
	current := "https://example.test/webhooks/instance-secret"
	replacement := "https://example.test/webhooks/new-secret"
	empty := ""

	if got := applyOptionalWebhook(current, nil); got != current {
		t.Fatalf("omitted webhook erased routing: got %q, want %q", got, current)
	}
	if got := applyOptionalWebhook(current, &replacement); got != replacement {
		t.Fatalf("replacement webhook not applied: got %q, want %q", got, replacement)
	}
	if got := applyOptionalWebhook(current, &empty); got != "" {
		t.Fatalf("explicit empty webhook should clear routing, got %q", got)
	}
}
