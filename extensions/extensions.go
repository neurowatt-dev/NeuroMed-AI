package extensions

import "embed"

//go:embed tools/ghidra_analyze/tool.json tools/ghidra_analyze/script.py tools/ghidra_analyze/GhidraReport.java
var GhidraTool embed.FS

const GHIDRA_TOOL_DIR = "tools/ghidra_analyze"
