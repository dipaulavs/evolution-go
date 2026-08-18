package auth_middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestValidateJIDFieldsDoesNotRejectArrayAsEmptyScalar(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST(
		"/test",
		NewJIDValidationMiddleware().ValidateJIDFields("participants"),
		func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) },
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/test",
		bytes.NewBufferString(`{"participants":["5531999999999"]}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("expected array to reach the next handler, got %d: %s", response.Code, response.Body.String())
	}
}

func TestGroupParticipantValidationAcceptsDocumentedPayload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST(
		"/test",
		NewJIDValidationMiddleware().ValidateJIDFields("groupJid"),
		NewJIDValidationMiddleware().ValidateMultipleNumbers("participants"),
		func(ctx *gin.Context) {
			var payload struct {
				GroupJID     string   `json:"groupJid"`
				Participants []string `json:"participants"`
			}
			if err := ctx.ShouldBindJSON(&payload); err != nil {
				ctx.String(http.StatusBadRequest, err.Error())
				return
			}
			if payload.GroupJID != "120363409953094441@g.us" || len(payload.Participants) != 1 || payload.Participants[0] == "" {
				ctx.String(http.StatusBadRequest, "group participant payload not preserved")
				return
			}
			ctx.Status(http.StatusNoContent)
		},
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/test",
		bytes.NewBufferString(`{"groupJid":"120363409953094441@g.us","action":"add","participants":["96087545225362@lid"]}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("expected documented field to pass, got %d: %s", response.Code, response.Body.String())
	}
}
