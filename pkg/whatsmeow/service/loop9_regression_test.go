package whatsmeow_service

import (
	"os"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/store"
)

func TestApplyWhatsAppVersionUpdatesHandshakeAndRegistrationPayloads(t *testing.T) {
	originalVersion := store.GetWAVersion()
	originalAppVersion := store.BaseClientPayload.UserAgent.AppVersion
	originalPrimary := store.DeviceProps.Version.Primary
	originalSecondary := store.DeviceProps.Version.Secondary
	originalTertiary := store.DeviceProps.Version.Tertiary
	t.Cleanup(func() {
		store.SetWAVersion(originalVersion)
		store.BaseClientPayload.UserAgent.AppVersion = originalAppVersion
		store.DeviceProps.Version.Primary = originalPrimary
		store.DeviceProps.Version.Secondary = originalSecondary
		store.DeviceProps.Version.Tertiary = originalTertiary
	})

	applyWhatsAppVersion(clientVersion{Major: 2, Minor: 3000, Patch: 1044225050})

	if got := store.GetWAVersion().String(); got != "2.3000.1044225050" {
		t.Fatalf("unexpected websocket version: %s", got)
	}
	if got := store.BaseClientPayload.GetUserAgent().GetAppVersion().GetTertiary(); got != 1044225050 {
		t.Fatalf("handshake payload kept stale version: %d", got)
	}
	if got := store.DeviceProps.GetVersion().GetTertiary(); got != 1044225050 {
		t.Fatalf("registration payload kept stale version: %d", got)
	}
}

func TestApplyWhatsAppVersionIgnoresIncompleteVersion(t *testing.T) {
	originalVersion := store.GetWAVersion()
	applyWhatsAppVersion(clientVersion{Major: 2, Minor: 3000})
	if got := store.GetWAVersion(); got != originalVersion {
		t.Fatalf("incomplete version changed whatsmeow version: %s", got.String())
	}
}

func TestRestoreRequiresPersistedConnectedState(t *testing.T) {
	if shouldRestorePersistedInstance(false) {
		t.Fatal("disconnected instance would be restored implicitly")
	}
	if !shouldRestorePersistedInstance(true) {
		t.Fatal("connected instance would not be recovered after a runtime restart")
	}
}

func TestLoop9ConnectionSafetyPatterns(t *testing.T) {
	source, err := os.ReadFile("whatsmeow.go")
	if err != nil {
		t.Fatalf("read whatsmeow source: %v", err)
	}
	text := string(source)

	required := []string{
		"mycli.WAClient.SetForceActiveDeliveryReceipts(false)",
		"Inactive delivery receipts enabled for linked-device mode",
		"Always online was disabled, stopping presence updates",
		"A stop/logout/QR-timeout must stay stopped",
	}
	for _, pattern := range required {
		if !strings.Contains(text, pattern) {
			t.Fatalf("required production safety pattern is missing: %q", pattern)
		}
	}

	forbidden := []string{
		`fmt.Println("QR code:\n", code)`,
		`fmt.Printf("QR code:`,
		"Restarting client",
		"SetPassive(context.Background(), true)",
		"UserInfo cache cleared for token",
	}
	for _, pattern := range forbidden {
		if strings.Contains(text, pattern) {
			t.Fatalf("unsafe production pattern is present: %q", pattern)
		}
	}
}
