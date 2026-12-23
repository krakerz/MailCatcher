package store

import (
	"context"
	"testing"
	"time"
)

func TestInboxStats(t *testing.T) {
	st := openTest(t)
	ctx := context.Background()

	stats, err := st.InboxStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 0 {
		t.Fatalf("empty db stats = %+v, want empty", stats)
	}

	other := &Inbox{Name: "Other", Slug: "other", FormatTemplate: "{local}.{name}", AssumedTLD: "com"}
	if err := st.CreateInbox(ctx, other); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Truncate(time.Millisecond)
	oldAt := now.Add(-48 * time.Hour)
	recentAt := now.Add(-2 * time.Hour)
	newestAt := now.Add(-10 * time.Minute)

	msgs := []struct {
		m   *Message
		raw string
	}{
		{&Message{InboxID: 1, Direction: "in", ReceivedAt: oldAt}, "Subject: old\r\n\r\n1\r\n"},
		{&Message{InboxID: 1, Direction: "in", ReceivedAt: recentAt}, "Subject: recent\r\n\r\n2\r\n"},
		{&Message{InboxID: 1, Direction: "in", ReceivedAt: newestAt}, "Subject: newest\r\n\r\n3\r\n"},
		// Outbound must be excluded from Total, Last24h and LastAt.
		{&Message{InboxID: 1, Direction: "out", ReceivedAt: now}, "Subject: out\r\n\r\n4\r\n"},
		{&Message{InboxID: other.ID, Direction: "in", ReceivedAt: oldAt}, "Subject: other-old\r\n\r\n5\r\n"},
	}
	for _, tc := range msgs {
		if _, err := st.InsertMessage(ctx, tc.m, []byte(tc.raw), nil); err != nil {
			t.Fatal(err)
		}
	}

	stats, err = st.InboxStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 2 {
		t.Fatalf("len(stats) = %d, want 2", len(stats))
	}

	d := stats[1]
	if d.Total != 3 || d.Last24h != 2 || !d.LastAt.Equal(newestAt) {
		t.Fatalf("default stats = %+v, want Total=3 Last24h=2 LastAt=%v", d, newestAt)
	}
	o := stats[other.ID]
	if o.Total != 1 || o.Last24h != 0 || !o.LastAt.Equal(oldAt) {
		t.Fatalf("other stats = %+v, want Total=1 Last24h=0 LastAt=%v", o, oldAt)
	}
}
