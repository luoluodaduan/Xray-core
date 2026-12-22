package command_test

import (
	"context"
	"testing"

	"github.com/luoluodaduan/xray-core/app/dispatcher"
	"github.com/luoluodaduan/xray-core/app/log"
	. "github.com/luoluodaduan/xray-core/app/log/command"
	"github.com/luoluodaduan/xray-core/app/proxyman"
	"github.com/luoluodaduan/xray-core/common"
	"github.com/luoluodaduan/xray-core/common/serial"
	"github.com/luoluodaduan/xray-core/core"
)

func TestLoggerRestart(t *testing.T) {
	v, err := core.New(&core.Config{
		App: []*serial.TypedMessage{
			serial.ToTypedMessage(&log.Config{}),
			serial.ToTypedMessage(&dispatcher.Config{}),
			serial.ToTypedMessage(&proxyman.InboundConfig{}),
			serial.ToTypedMessage(&proxyman.OutboundConfig{}),
		},
	})
	common.Must(err)
	common.Must(v.Start())

	server := &LoggerServer{
		Logger: v.Logger,
	}
	common.Must2(server.RestartLogger(context.Background(), &RestartLoggerRequest{}))
}
