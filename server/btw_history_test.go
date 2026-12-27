package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"shelley.exe.dev/db"
	"shelley.exe.dev/llm"
)

// A /btw can let its reader see more of the parent than the last
// btwReaderParentHistoryLimit messages, as spacecat's hand-off notes need;
// the reader keeps that view when it is rehydrated.
func TestBtwHistory(t *testing.T) {
	server, database, held, parent := newBtwTest(t)
	for i := range btwReaderParentHistoryLimit + 5 {
		if _, err := database.CreateMessage(t.Context(), db.CreateMessageParams{
			ConversationID: parent.ConversationID, Type: db.MessageTypeUser,
			LLMData: llm.UserStringMessage(fmt.Sprintf("PARENT_%03d", i)),
		}); err != nil {
			t.Fatal(err)
		}
	}
	w := postBtwChat(t, server, parent.ConversationID, ChatRequest{
		Message: "/btw echo: notes", Model: "predictable", BtwHistory: btwReaderParentHistoryLimit + 3,
	})
	requireBtwStatus(t, w, http.StatusAccepted)
	var response struct {
		Btw db.BtwReaderIdentity `json:"btw"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	reader := response.Btw.ConversationID
	sees := func(call *heldLLMCall) {
		t.Helper()
		if !requestHasText(call.request, "PARENT_002") || requestHasText(call.request, "PARENT_001") {
			t.Fatalf("reader does not see the last %d parent messages", btwReaderParentHistoryLimit+3)
		}
	}
	call := held.waitCall(t, "echo: notes")
	sees(call)
	releaseAndWaitIdle(t, server, reader, call)

	evictBtwManager(t, server, reader)
	requireBtwStatus(t, postBtwChat(t, server, reader, ChatRequest{Message: "echo: again", Model: "predictable"}), http.StatusAccepted)
	call = held.waitCall(t, "echo: again")
	sees(call)
	releaseAndWaitIdle(t, server, reader, call)
}

func TestBtwHistoryRejected(t *testing.T) {
	server, _, _, parent := newBtwTest(t)
	for name, req := range map[string]ChatRequest{
		"negative":            {Message: "/btw x", BtwHistory: -1},
		"not a /btw":          {Message: "x", BtwHistory: 40},
		"conversation option": {Message: "x", ConversationOptions: &ChatOptions{ConversationOptions: db.ConversationOptions{ParentHistory: 40}}},
	} {
		req.Model = "predictable"
		if w := postBtwChat(t, server, parent.ConversationID, req); w.Code != http.StatusBadRequest {
			t.Errorf("%s: status=%d body=%s", name, w.Code, w.Body.String())
		}
	}
}
