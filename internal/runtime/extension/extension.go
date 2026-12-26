package extension

import (
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/runtime/ghidra"
	"github.com/pardnchiu/agenvoy/internal/runtime/install"
	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

const (
	COMPUTER_USE = "computer_use"
	GHIDRA       = "ghidra"
)

func Status(name string) install.State {
	switch name {
	case COMPUTER_USE:
		return mcp.ComputerUseStatus()
	case GHIDRA:
		return ghidra.Status()
	}
	return install.State{}
}

func Set(name string, enable bool) error {
	switch name {
	case COMPUTER_USE:
		return mcp.SetComputerUse(enable)
	case GHIDRA:
		return ghidra.Set(enable)
	}
	return msg.New(msg.Invalid, "extension", "unknown %q", name)
}

func NeedsPassword(name string) bool {
	return name == GHIDRA && !ghidra.Status().Busy && ghidra.NeedsPassword()
}
