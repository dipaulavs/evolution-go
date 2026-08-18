package group_service

import (
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
)

func TestParticipantUpdateResultsPreserveWhatsAppOutcome(t *testing.T) {
	expires := time.Date(2026, time.August, 19, 12, 0, 0, 0, time.UTC)
	participants := []types.GroupParticipant{
		{
			JID:         types.NewJID("123456789012345", types.HiddenUserServer),
			PhoneNumber: types.NewJID("5531999999999", types.DefaultUserServer),
			LID:         types.NewJID("123456789012345", types.HiddenUserServer),
			Error:       403,
			AddRequest: &types.GroupParticipantAddRequest{
				Code:       "invite-code",
				Expiration: expires,
			},
		},
	}

	results := participantUpdateResults(participants)
	if len(results) != 1 {
		t.Fatalf("expected one result, got %d", len(results))
	}
	result := results[0]
	if result.JID != "123456789012345@lid" {
		t.Fatalf("unexpected JID: %s", result.JID)
	}
	if result.PhoneNumber != "5531999999999@s.whatsapp.net" {
		t.Fatalf("unexpected phone number: %s", result.PhoneNumber)
	}
	if result.LID != "123456789012345@lid" {
		t.Fatalf("unexpected LID: %s", result.LID)
	}
	if result.Error != 403 {
		t.Fatalf("expected error 403, got %d", result.Error)
	}
	if result.AddRequest == nil || result.AddRequest.Code != "invite-code" || !result.AddRequest.Expiration.Equal(expires) {
		t.Fatalf("add request was not preserved: %#v", result.AddRequest)
	}
}

func TestParticipantUpdateResultsOmitEmptyJIDs(t *testing.T) {
	results := participantUpdateResults([]types.GroupParticipant{{Error: 404}})
	if len(results) != 1 {
		t.Fatalf("expected one result, got %d", len(results))
	}
	result := results[0]
	if result.JID != "" || result.PhoneNumber != "" || result.LID != "" {
		t.Fatalf("empty JIDs must stay empty: %#v", result)
	}
}
