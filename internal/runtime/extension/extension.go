package extension

import (
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/runtime/install"
	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

const COMPUTER_USE = "computer_use"

func Status(name string) install.State {
	switch name {
	case COMPUTER_USE:
		return mcp.ComputerUseStatus()
	}
	return install.State{}
}

func Set(name string, enable bool) error {
	switch name {
	case COMPUTER_USE:
		return mcp.SetComputerUse(enable)
	}
	return msg.New(msg.Invalid, "extension", "unknown %q", name)
}
