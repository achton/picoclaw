package signal

import (
	"github.com/sipeed/picoclaw/pkg/bus"
	"github.com/sipeed/picoclaw/pkg/channels"
	"github.com/sipeed/picoclaw/pkg/config"
)

// ChannelSignal is the channel type name used in config.
const ChannelSignal = "signal"

// SignalSettings is the settings block for a Signal channel.
type SignalSettings struct {
	Account      string `json:"account"                  yaml:"-" env:"PICOCLAW_CHANNELS_SIGNAL_ACCOUNT"`
	SignalCLIURL string `json:"signal_cli_url,omitempty" yaml:"-" env:"PICOCLAW_CHANNELS_SIGNAL_CLI_URL"`
}

func init() {
	config.RegisterChannelSettings(ChannelSignal, SignalSettings{})
	channels.RegisterFactory(
		ChannelSignal,
		func(channelName, channelType string, cfg *config.Config, b *bus.MessageBus) (channels.Channel, error) {
			bc := cfg.Channels[channelName]
			decoded, err := bc.GetDecoded()
			if err != nil {
				return nil, err
			}
			c, ok := decoded.(*SignalSettings)
			if !ok {
				return nil, channels.ErrSendFailed
			}
			ch, err := NewSignalChannel(bc, c, b)
			if err != nil {
				return nil, err
			}
			if channelName != ChannelSignal {
				ch.SetName(channelName)
			}
			return ch, nil
		},
	)
}
