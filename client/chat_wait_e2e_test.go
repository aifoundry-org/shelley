package client

import (
	"net/url"
	"testing"
	"time"

	"shelley.exe.dev/db"
)

// chat -wait waits on the turn that answers its own message: not one that
// ended before it was sent, nor the turn running when it was queued.
func TestChatWaitAgainstRealServer(t *testing.T) {
	ctx := t.Context()
	database, cc, httpClient, baseURL := newRealServer(t)
	httpClient.Timeout = 30 * time.Second // fail rather than hang
	model := "predictable"
	conv, err := database.CreateConversation(ctx, nil, true, nil, &model, db.ConversationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	id := conv.ConversationID
	send := func(text string) string {
		t.Helper()
		var resp map[string]string
		if err := cc.doJSON(httpClient, "POST", baseURL+"/api/conversation/"+url.PathEscape(id)+"/chat",
			buildChatRequest(chatRequestWire{Message: text, Model: model}, id), &resp); err != nil {
			t.Fatal(err)
		}
		if resp["message_id"] == "" {
			t.Fatalf("%q: %v, want a message_id", text, resp)
		}
		return resp["message_id"]
	}
	answer := func(after string) (string, int) {
		t.Helper()
		n := 0
		last := awaitTurn(cc, httpClient, baseURL, id, after, func(messageWire) { n++ })
		return simplifyMessage(last).Text, n
	}

	if got, _ := answer(send("echo: first")); got != "first" {
		t.Fatalf("first answer %q", got)
	}
	// The first turn has ended; the second's answer is not it.
	if got, _ := answer(send("echo: second")); got != "second" {
		t.Fatalf("second answer %q", got)
	}
	// Sent while a turn runs, the message waits in the queue, and takes
	// the id chat gave it when it leaves; the running turn's end is not
	// its answer.
	send("delay: 2")
	got, n := answer(send("echo: queued"))
	if got != "queued" || n != 1 {
		t.Fatalf("queued answer %q after %d messages", got, n)
	}

}
