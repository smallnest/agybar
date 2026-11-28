package render

import "strings"

type symbolSet struct {
	powerlineRight string
	capsuleLeft    string
	capsuleRight   string

	model     string
	branch    string
	dirty     string
	context   string
	tokIn     string
	tokOut    string
	quota     string
	quotaTui  string
	plan      string
	agents    string
	tasks     string
	artifacts string
	sandbox   string
	arrow     string
	dot       string

	stateThinking string
	stateWorking  string
	stateToolUse  string
	stateError    string
	stateIdle     string

	modePlan    string
	modeAuto    string
	modeEdits   string
	modeDefault string
	modeWarn    string

	box boxChars
}

type boxChars struct {
	topLeft     string
	topRight    string
	bottomLeft  string
	bottomRight string
	horizontal  string
	vertical    string
	teeLeft     string
	teeRight    string
}

var unicodeSymbols = symbolSet{
	powerlineRight: "\ue0b0", // 
	capsuleLeft:    "\ue0b6", // 
	capsuleRight:   "\ue0b4", // 

	model:     "✦",
	branch:    "⎇",
	dirty:     "●",
	context:   "◔",
	tokIn:     "↑",
	tokOut:    "↓",
	quota:     "⚡",
	quotaTui:  "◱",
	plan:      "★",
	agents:    "◇",
	tasks:     "⧖",
	artifacts: "◈",
	sandbox:   "⊘",
	arrow:     "→",
	dot:       "·",

	stateThinking: "◉",
	stateWorking:  "●",
	stateToolUse:  "⚙",
	stateError:    "✖",
	stateIdle:     "○",

	modePlan:    "❖",
	modeAuto:    "»",
	modeEdits:   "✎",
	modeDefault: "◇",
	modeWarn:    "⚠",

	box: boxChars{
		topLeft:     "╭",
		topRight:    "╮",
		bottomLeft:  "╰",
		bottomRight: "╯",
		horizontal:  "─",
		vertical:    "│",
		teeLeft:     "├",
		teeRight:    "┤",
	},
}

var textSymbols = symbolSet{
	powerlineRight: "\ue0b0",
	capsuleLeft:    "\ue0b6",
	capsuleRight:   "\ue0b4",

	model:     "M",
	branch:    "~",
	dirty:     "*",
	context:   "C",
	tokIn:     "^",
	tokOut:    "v",
	quota:     "Q",
	quotaTui:  "Q",
	plan:      "*",
	agents:    "&",
	tasks:     "T",
	artifacts: "A",
	sandbox:   "X",
	arrow:     "->",
	dot:       "/",

	stateThinking: "@",
	stateWorking:  "*",
	stateToolUse:  "#",
	stateError:    "!",
	stateIdle:     "o",

	modePlan:    "P",
	modeAuto:    ">>",
	modeEdits:   "E",
	modeDefault: "D",
	modeWarn:    "!",

	box: boxChars{
		topLeft:     "+",
		topRight:    "+",
		bottomLeft:  "+",
		bottomRight: "+",
		horizontal:  "-",
		vertical:    "|",
		teeLeft:     "+",
		teeRight:    "+",
	},
}

func symbolsFor(charset string) symbolSet {
	if strings.EqualFold(charset, "text") {
		return textSymbols
	}
	return unicodeSymbols
}

func (s symbolSet) stateIcon(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "thinking":
		return s.stateThinking
	case "working", "running":
		return s.stateWorking
	case "tool_use":
		return s.stateToolUse
	case "error":
		return s.stateError
	default:
		return s.stateIdle
	}
}
