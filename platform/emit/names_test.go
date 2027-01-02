package emit

import (
	"strings"
	"testing"
)

func TestKeys(t *testing.T) {
	for _, key := range strings.Fields(`a A ä ? + - 1 Space Enter Escape F5 ArrowUp
		Ctrl+s Ctrl+Shift+z Ctrl+Alt+Shift+k Alt+x Alt+ArrowUp Shift+Enter Shift+Tab Ctrl++ Ctrl+- Ctrl+? Ctrl+1
		Ctrl+Shift+1 Ctrl+Enter Ctrl+Alt+Delete Ctrl+Alt+n Ctrl+ы Ctrl+Space Shift+F10`) {
		if wrong := wrongKey(key); wrong != "" {
			t.Errorf("%s: %s", key, wrong)
		}
	}
	for key, want := range map[string]string{
		"Esc":           `Is it "Escape"?`,
		"Escape,":       "a comma behind it",
		"ctrl+s":        `write "Ctrl+s" instead of "ctrl+s"`,
		"Ctrl+S":        `write "Ctrl+s"`,
		"Cmd+s":         `write "Ctrl+s"`,
		"Meta+Shift+z":  `write "Ctrl+Shift+z"`,
		"Shift+Ctrl+z":  `write "Ctrl+Shift+z"`,
		"Alt+Ctrl+k":    `write "Ctrl+Alt+k"`,
		"Option+x":      `write "Alt+x"`,
		"Ctrl+Shift+?":  `write "Ctrl+?"`,
		"Shift+a":       `Write "A" instead of "Shift+a"`,
		"Shift+1":       `write the sign that Shift gives`,
		"Ctrl+Shift":    "no key besides Ctrl, Alt and Shift",
		"Ctrl+k+s":      "",
		"g+i":           "only be pressed together with Ctrl, Alt and Shift",
		"Ctrl+Esc":      `no key is called "Esc"`,
		"Ctrl+KeyS":     `no key is called "KeyS". Is it "s"?`,
		"Ctrl+t":        "browsers keep",
		"Ctrl+Shift+n":  "browsers keep",
		"Ctrl+Tab":      "browsers keep",
		"Ctrl+PageDown": "browsers keep",
	} {
		if wrong := wrongKey(key); wrong == "" || !strings.Contains(wrong, want) {
			t.Errorf("%s: got %q, want %q", key, wrong, want)
		}
	}
}

func TestEvents(t *testing.T) {
	const window, element, form = "window", "element", "form"
	for _, c := range []struct{ on, where, want string }{
		{"click", window, ""},
		{"scroll", window, ""},
		{"scroll", element, ""},
		{"resize", element, ""},
		{"focusout", form, ""},
		{"focus", window, ""},
		{"blur", element, ""},
		{"cancel", form, ""}, // a field for files tells the form
		{"toggle", element, ""},
		{"popstate", window, ""},
		{"toggle", window, `"toggle" only reaches the element itself`},
		{"mouseenter", window, "needs its ID"},
		{"ended", window, "needs its ID"},
		{"invalid", form, "needs its ID"},
		{"blur", form, `Wait for "focusout"`},
		{"focus", form, `Wait for "focusin"`},
		{"popstate", element, `"popstate" only reaches the window`},
		{"online", form, "must not have an ID or a Form"},
		{"beforeunload", window, "AskBeforeLeaving"},
		{"beforeunload", element, "AskBeforeLeaving"},
		{"unload", window, `Wait for "pagehide"`},
		{"DOMContentLoaded", window, "Open runs"},
	} {
		if wrong := wrongPlace(c.on, c.where == element, c.where == form); (wrong == "") != (c.want == "") || !strings.Contains(wrong, c.want) {
			t.Errorf("%s of the %s: got %q, want %q", c.on, c.where, wrong, c.want)
		}
	}
	for _, on := range strings.Fields("click contextmenu wheel dragstart paste keydown touchmove beforeinput") {
		if wrong := wrongPrevent(on); wrong != "" {
			t.Errorf("%s: %s", on, wrong)
		}
	}
	for on, want := range map[string]string{
		"change":           `at "change", there is nothing that Prevent could stop`,
		"input":            `wait for "beforeinput"`,
		"scroll":           `wait for "wheel" and "touchmove"`,
		"pointermove":      "touch-action: none",
		"visibilitychange": "AskBeforeLeaving",
	} {
		if wrong := wrongPrevent(on); !strings.HasSuffix(wrong, want) && !strings.Contains(wrong, want) {
			t.Errorf("%s: got %q, want %q", on, wrong, want)
		}
	}
	for _, list := range [][]string{prevented, elementEvents, windowEvents} {
		for _, on := range list {
			if wrong := wrongEvent(on); wrong != "" {
				t.Error(wrong)
			}
		}
	}
}

func TestConditions(t *testing.T) {
	for _, text := range []string{"(max-width: 600px)", "print", "screen and (min-width: 1px)", "(width >= 600px) and (not (hover))", "not print", "only screen", "print, (max-width: 1px)", " ALL "} {
		if wrong := wrongCondition(text); wrong != "" {
			t.Errorf("%s: %s", text, wrong)
		}
	}
	for text, want := range map[string]string{
		"max-width: 600px":          "stands in brackets",
		"@media (max-width: 600px)": "leave out",
		" @MEDIA print":             "leave out",
		"(max-width: 600px":         "a bracket is missing",
		"":                          "stands in brackets",
		"print, max-width: 1px":     "stands in brackets",
		"(hover), max-width: 1px":   "stands in brackets",
		"(hover), (max-width: 1px":  "a bracket is missing",
	} {
		if wrong := wrongCondition(text); !strings.Contains(wrong, want) {
			t.Errorf("%q: got %q, want %q", text, wrong, want)
		}
	}
}

func TestElsewhere(t *testing.T) {
	for _, address := range []string{"https://shop.example/", "HTTP://shop.example", "//shop.example/", "mailto:ann@shop.example", "javascript:x", "a:b"} {
		if !elsewhere(address) {
			t.Errorf("%q counts as an address of this website", address)
		}
	}
	for _, address := range []string{"", "/", "/shop", "shop", "../shop", "?at=12:30", "#12:30", "/at/12:30", "shop/12:30", "?next=//x"} {
		if elsewhere(address) {
			t.Errorf("%q counts as an address of another website", address)
		}
	}
}
