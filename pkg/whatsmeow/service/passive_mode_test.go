package whatsmeow_service

import (
	"os"
	"strings"
	"testing"
)

func TestOfflineInstanceEnablesPassiveLinkedDeviceMode(t *testing.T) {
	source, err := os.ReadFile("whatsmeow.go")
	if err != nil {
		t.Fatalf("read whatsmeow source: %v", err)
	}

	required := []string{
		"if !mycli.Instance.AlwaysOnline {",
		"mycli.WAClient.SetForceActiveDeliveryReceipts(false)",
		"mycli.WAClient.SetPassive(context.Background(), true)",
		"Passive linked-device mode enabled",
	}
	for _, pattern := range required {
		if !strings.Contains(string(source), pattern) {
			t.Fatalf("passive notification-preserving pattern is missing: %q", pattern)
		}
	}
}
