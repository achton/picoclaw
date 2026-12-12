package signal

import (
	"testing"

	"github.com/sipeed/picoclaw/pkg/bus"
	"github.com/sipeed/picoclaw/pkg/config"
)

func TestPortedConfigDecodesAndFactoryBuilds(t *testing.T) {
	chans := config.ChannelsConfig{
		"signal": {
			Type:     ChannelSignal,
			Enabled:  true,
			Settings: config.RawNode(`{"account":"+4500000000","signal_cli_url":"http://127.0.0.1:8090"}`),
		},
	}
	if err := config.InitChannelList(chans); err != nil {
		t.Fatalf("InitChannelList: %v", err)
	}
	decoded, err := chans["signal"].GetDecoded()
	if err != nil {
		t.Fatalf("GetDecoded: %v", err)
	}
	s, ok := decoded.(*SignalSettings)
	if !ok || s.Account != "+4500000000" || s.SignalCLIURL != "http://127.0.0.1:8090" {
		t.Fatalf("decoded = %#v", decoded)
	}
	cfg := &config.Config{Channels: chans}
	ch, err := NewSignalChannel(chans["signal"], s, bus.NewMessageBus())
	if err != nil || ch == nil {
		t.Fatalf("NewSignalChannel: %v", err)
	}
	_ = cfg
}
