package web

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"mailcatcher/internal/store"
)

func TestInboxesPageLiveStats(t *testing.T) {
	c, st := setup(t)
	ctx := context.Background()

	empty := &store.Inbox{Name: "Empty", Slug: "empty", FormatTemplate: "{local}.{name}", AssumedTLD: "com"}
	if err := st.CreateInbox(ctx, empty); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Truncate(time.Millisecond)
	msgs := []struct {
		m   *store.Message
		raw string
	}{
		{&store.Message{InboxID: 1, Direction: "in", ReceivedAt: now.Add(-48 * time.Hour)}, "Subject: old\r\n\r\n1\r\n"},
		{&store.Message{InboxID: 1, Direction: "in", ReceivedAt: now.Add(-30 * time.Minute)}, "Subject: r1\r\n\r\n2\r\n"},
		{&store.Message{InboxID: 1, Direction: "in", ReceivedAt: now.Add(-5 * time.Minute)}, "Subject: r2\r\n\r\n3\r\n"},
		{&store.Message{InboxID: 1, Direction: "out", ReceivedAt: now}, "Subject: out\r\n\r\n4\r\n"},
	}
	for _, tc := range msgs {
		if _, err := st.InsertMessage(ctx, tc.m, []byte(tc.raw), nil); err != nil {
			t.Fatal(err)
		}
	}

	c.login("admin", "admin-pass")
	code, _, body := c.do("GET", "/admin/inboxes", nil)
	if code != http.StatusOK {
		t.Fatalf("GET /admin/inboxes: %d", code)
	}
	for _, want := range []string{
		"<dt>24h</dt><dd>2</dd>",
		"<dt>Total</dt><dd>3</dd>",
		"<dt>Last mail</dt>",
		"<dt>24h</dt><dd>0</dd>",
		"<dt>Total</dt><dd>0</dd>",
		"default · key none",
		"0 · key none",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in /admin/inboxes", want)
		}
	}
}
