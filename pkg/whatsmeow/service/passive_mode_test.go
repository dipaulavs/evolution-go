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
		"Inactive delivery receipts enabled for linked-device mode",
	}
	for _, pattern := range required {
		if !strings.Contains(string(source), pattern) {
			t.Fatalf("passive notification-preserving pattern is missing: %q", pattern)
		}
	}
	if strings.Contains(string(source), "SetPassive(context.Background(), true)") {
		t.Fatal("offline linked-device mode must not force SetPassive(true), which causes periodic session EOFs")
	}
}
