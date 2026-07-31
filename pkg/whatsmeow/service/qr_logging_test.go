package whatsmeow_service

import (
	"os"
	"strings"
	"testing"
)

func TestQRCodeSecretIsNotPrinted(t *testing.T) {
	source, err := os.ReadFile("whatsmeow.go")
	if err != nil {
		t.Fatalf("read whatsmeow source: %v", err)
	}

	forbidden := []string{
		`fmt.Println("QR code:\n", evt.Code)`,
		`fmt.Printf("QR code:`,
	}
	for _, pattern := range forbidden {
		if strings.Contains(string(source), pattern) {
			t.Fatalf("QR secret logging pattern is present: %q", pattern)
		}
	}
}
