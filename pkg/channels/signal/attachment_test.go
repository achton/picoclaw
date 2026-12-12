package signal

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func attachmentEvent(ts int64) signalEvent {
	return signalEvent{Envelope: signalEnvelope{
		SourceNumber: "+4540989808", Timestamp: ts,
		DataMessage: &signalDataMessage{
			Timestamp:   ts,
			Message:     "se her",
			Attachments: []signalAttachment{{ID: "att1", ContentType: "image/jpeg", Filename: "photo.jpg"}},
		},
	}}
}

func TestAttachmentIsDownloaded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/attachments/att1" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("jpegbytes"))
	}))
	defer srv.Close()
	ch, b := newHiddenSenderChannel(t, srv.URL)

	ch.handleEvent(attachmentEvent(1700000000100))

	msg, ok := nextInbound(t, b, 2*time.Second)
	if !ok {
		t.Fatal("message with attachment was not published")
	}
	if !strings.Contains(msg.Content, "[image: photo]") || len(msg.Media) != 1 {
		t.Fatalf("content=%q media=%v", msg.Content, msg.Media)
	}
	data, err := os.ReadFile(msg.Media[0])
	if err != nil || string(data) != "jpegbytes" {
		t.Fatalf("downloaded file %q: %q, %v", msg.Media[0], data, err)
	}
	os.Remove(msg.Media[0])
}

func TestStalledAttachmentCancelledByStop(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	ch, b := newHiddenSenderChannel(t, srv.URL)

	done := make(chan struct{})
	go func() {
		ch.handleEvent(attachmentEvent(1700000000200))
		close(done)
	}()

	time.Sleep(200 * time.Millisecond)
	ch.cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handleEvent still blocked on the attachment 2s after the channel was cancelled")
	}
	if msg, ok := nextInbound(t, b, 200*time.Millisecond); ok {
		t.Fatalf("message published after cancellation: %+v", msg.Context)
	}
}
