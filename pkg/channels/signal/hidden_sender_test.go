package signal

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/sipeed/picoclaw/pkg/bus"
	"github.com/sipeed/picoclaw/pkg/config"
)

const (
	hiddenUUID   = "4424b205-51af-46d5-920c-4aeb2edf33cc"
	strangerUUID = "00000000-1111-2222-3333-444444444444"
)

type rpcRecorder struct {
	mu    sync.Mutex
	calls []jsonRPCRequest
}

func (r *rpcRecorder) handler(w http.ResponseWriter, req *http.Request) {
	body, _ := io.ReadAll(req.Body)
	var call jsonRPCRequest
	_ = json.Unmarshal(body, &call)
	r.mu.Lock()
	r.calls = append(r.calls, call)
	r.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"timestamp":1}}`))
}

func (r *rpcRecorder) byMethod(method string) []map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []map[string]any
	for _, c := range r.calls {
		if c.Method == method {
			b, _ := json.Marshal(c.Params)
			var m map[string]any
			_ = json.Unmarshal(b, &m)
			out = append(out, m)
		}
	}
	return out
}

func newHiddenSenderChannel(t *testing.T, cliURL string) (*SignalChannel, *bus.MessageBus) {
	t.Helper()
	b := bus.NewMessageBus()
	bc := &config.Channel{Type: ChannelSignal, Enabled: true, AllowFrom: config.FlexibleStringSlice{"+4540989808", hiddenUUID}}
	ch, err := NewSignalChannel(bc, &SignalSettings{Account: "+4571376774", SignalCLIURL: cliURL}, b)
	if err != nil {
		t.Fatalf("NewSignalChannel: %v", err)
	}
	ch.ctx, ch.cancel = context.WithCancel(context.Background())
	t.Cleanup(ch.cancel)
	return ch, b
}

func nextInbound(t *testing.T, b *bus.MessageBus, wait time.Duration) (bus.InboundMessage, bool) {
	t.Helper()
	select {
	case msg := <-b.InboundChan():
		return msg, true
	case <-time.After(wait):
		return bus.InboundMessage{}, false
	}
}

func TestHiddenNumberDMRoundTrip(t *testing.T) {
	envelopes := map[string]signalEnvelope{
		"source carries the UUID": {Source: hiddenUUID, SourceUUID: hiddenUUID, Timestamp: 1700000000000},
		"only sourceUuid is set":  {SourceUUID: hiddenUUID, Timestamp: 1700000000001},
	}
	for name, env := range envelopes {
		t.Run(name, func(t *testing.T) {
			rec := &rpcRecorder{}
			srv := httptest.NewServer(http.HandlerFunc(rec.handler))
			defer srv.Close()
			ch, b := newHiddenSenderChannel(t, srv.URL)

			env.DataMessage = &signalDataMessage{Timestamp: env.Timestamp, Message: "har vi Love Actually?"}
			ch.handleEvent(signalEvent{Envelope: env})

			msg, ok := nextInbound(t, b, 2*time.Second)
			if !ok {
				t.Fatal("hidden-number DM was not published")
			}
			if msg.Context.ChatID != hiddenUUID || msg.Context.ChatType != "direct" {
				t.Fatalf("inbound chat = %q/%q, want %q/direct", msg.Context.ChatID, msg.Context.ChatType, hiddenUUID)
			}

			if err := ch.sendMessage(context.Background(), msg.Context.ChatID, "Ja, **den er på Plex**"); err != nil {
				t.Fatalf("sendMessage: %v", err)
			}
			sends := rec.byMethod("send")
			if len(sends) != 1 {
				t.Fatalf("got %d send calls, want 1", len(sends))
			}
			if _, isGroup := sends[0]["groupId"]; isGroup {
				t.Fatalf("reply to a hidden-number DM was sent as a group message: %v", sends[0])
			}
			rcpt, _ := sends[0]["recipient"].([]any)
			if len(rcpt) != 1 || rcpt[0] != hiddenUUID {
				t.Fatalf("recipient = %v, want [%s]", sends[0]["recipient"], hiddenUUID)
			}

			ch.sendTyping(msg.Context.ChatID)
			typing := rec.byMethod("sendTyping")
			if len(typing) != 1 || typing[0]["groupId"] != nil {
				t.Fatalf("typing indicator params = %v, want a recipient", typing)
			}
		})
	}
}

func TestHiddenNumberStrangerRejected(t *testing.T) {
	rec := &rpcRecorder{}
	srv := httptest.NewServer(http.HandlerFunc(rec.handler))
	defer srv.Close()
	ch, b := newHiddenSenderChannel(t, srv.URL)

	ch.handleEvent(signalEvent{Envelope: signalEnvelope{
		SourceUUID: strangerUUID, Timestamp: 1700000000002,
		DataMessage: &signalDataMessage{Timestamp: 1700000000002, Message: "hej"},
	}})
	if msg, ok := nextInbound(t, b, 300*time.Millisecond); ok {
		t.Fatalf("message from a UUID outside allow_from was published: %+v", msg.Context)
	}
}
