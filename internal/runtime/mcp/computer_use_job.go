package mcp

import (
	"context"
	"log/slog"
	goruntime "runtime"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/runtime/install"
)

const (
	COMPUTER_USE_GRANT   = "cua-driver permissions grant"
	COMPUTER_USE_TIMEOUT = 10 * time.Minute
)

var computerUse install.Progress

func ComputerUseStatus() install.State {
	state := install.State{Supported: ComputerUseSupported(), Enabled: ComputerUseEnabled()}
	if state.Enabled && goruntime.GOOS == "darwin" {
		state.Grant = COMPUTER_USE_GRANT
	}
	return computerUse.Fill(state)
}

func SetComputerUse(enable bool) error {
	if !ComputerUseSupported() {
		return msg.New(msg.Invalid, "computer use", "not supported on %s", platformName())
	}
	if !computerUse.Begin() {
		return install.ErrBusy
	}
	if !enable {
		err := DisableComputerUse()
		if m := Manager(); err == nil && m != nil {
			m.Disconnect(COMPUTER_USE_SERVER)
		}
		computerUse.End(nil)
		return err
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), COMPUTER_USE_TIMEOUT)
		defer cancel()
		err := connectComputerUse(ctx)
		if err != nil {
			slog.Warn("[Internal] computer use: enable",
				slog.String("error", err.Error()))
		}
		computerUse.End(err)
	}()
	return nil
}

func connectComputerUse(ctx context.Context) error {
	if err := EnableComputerUse(ctx); err != nil {
		return err
	}
	m := Manager()
	if m == nil {
		return nil
	}
	computerUse.SetStep(install.STEP_CONNECT, "")
	return m.ReconnectServer(ctx, COMPUTER_USE_SERVER)
}
