package toolAdapter

import (
	"errors"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
)

func Scripts() (*Translator, error) {
	translator := New(configs.SCRIPT_TOOL_PREFIX)
	err := errors.Join(
		translator.Scan(filesystem.ScriptToolsDir),
		translator.Scan(filesystem.SystemScriptToolsDir),
	)
	return translator, err
}
