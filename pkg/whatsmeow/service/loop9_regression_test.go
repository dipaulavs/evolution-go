package whatsmeow_service

import (
	"os"
	"strings"
	"sync"
	"testing"

	instance_model "github.com/evolution-foundation/evolution-go/pkg/instance/model"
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

func TestRestoreRequiresPersistedConnectedOrTransientReconnectState(t *testing.T) {
	cases := []struct {
		name string
		inst *instance_model.Instance
		want bool
	}{
		{
			name: "nil instance",
			inst: nil,
			want: false,
		},
		{
			name: "connected instance",
			inst: &instance_model.Instance{Connected: true, Jid: "553180160822:11@s.whatsapp.net"},
			want: true,
		},
		{
			name: "paired instance interrupted mid-reconnect",
			inst: &instance_model.Instance{Connected: false, Jid: "553180160822:11@s.whatsapp.net", DisconnectReason: "Reconnecting"},
			want: true,
		},
		{
			name: "paired instance after websocket close",
			inst: &instance_model.Instance{Connected: false, Jid: "553195220090:2@s.whatsapp.net", DisconnectReason: "Disconnected emitted because the websocket is closed by the server."},
			want: true,
		},
		{
			name: "unpaired instance must not auto-start QR loop",
			inst: &instance_model.Instance{Connected: false, Jid: "", DisconnectReason: "Reconnecting"},
			want: false,
		},
		{
			name: "logged out instance must stay stopped",
			inst: &instance_model.Instance{Connected: false, Jid: "553184778115:5@s.whatsapp.net", DisconnectReason: "401: logged out from another device"},
			want: false,
		},
		{
			name: "QR limit reached must stay stopped",
			inst: &instance_model.Instance{Connected: false, Jid: "553184778115:4@s.whatsapp.net", DisconnectReason: "QR code limit reached (5)"},
			want: false,
		},
		{
			name: "manual disconnect must stay stopped",
			inst: &instance_model.Instance{Connected: false, Jid: "553180160822:11@s.whatsapp.net", DisconnectReason: "Manual disconnect"},
			want: false,
		},
		{
			name: "empty reason disconnected must stay stopped",
			inst: &instance_model.Instance{Connected: false, Jid: "553180160822:11@s.whatsapp.net", DisconnectReason: ""},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldRestorePersistedInstance(tc.inst); got != tc.want {
				t.Fatalf("shouldRestorePersistedInstance(%+v) = %v, want %v", tc.inst, got, tc.want)
			}
		})
	}
}

func TestKillChannelMapConcurrentAccessIsSafe(t *testing.T) {
	killMap := make(map[string](chan bool))
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		id := "inst-" + string(rune('a'+(i%4)))
		wg.Add(1)
		go func(instanceID string) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				ch := setKillChannel(killMap, instanceID)
				_, _ = getKillChannel(killMap, instanceID)
				signalKillChannel(killMap, instanceID)
				select {
				case <-ch:
				default:
				}
				deleteKillChannel(killMap, instanceID)
			}
		}(id)
	}
	wg.Wait()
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
