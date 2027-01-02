package emit

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Events, keys and attributes go to the browser as texts. When one of them is
// misspelled, a browser says nothing, and the page just doesn't do what it should.
// So goweb build compares them with the names that browsers know.

// events are what browsers send to windows, documents and elements.
var events = strings.Fields(`
	abort afterprint animationcancel animationend animationiteration animationstart
	appinstalled auxclick beforecopy beforecut beforeinput beforeinstallprompt
	beforematch beforepaste beforeprint beforetoggle beforeunload blur cancel canplay
	canplaythrough change click close command compositionend compositionstart
	compositionupdate contentvisibilityautostatechange contextlost contextmenu
	contextrestored copy cuechange cut dblclick devicemotion deviceorientation
	deviceorientationabsolute DOMContentLoaded drag dragend dragenter dragleave dragover
	dragstart drop durationchange emptied encrypted ended enterpictureinpicture error
	focus focusin focusout formdata freeze fullscreenchange fullscreenerror
	gamepadconnected gamepaddisconnected gesturechange gestureend gesturestart
	gotpointercapture hashchange input interest invalid keydown keypress keyup
	languagechange leavepictureinpicture load loadeddata loadedmetadata loadend loadstart
	loseinterest lostpointercapture message messageerror mousedown mouseenter mouseleave
	mousemove mouseout mouseover mouseup offline online orientationchange pagehide
	pagereveal pageshow pageswap paste pause play playing pointercancel pointerdown
	pointerenter pointerleave pointerlockchange pointerlockerror pointermove pointerout
	pointerover pointerrawupdate pointerup popstate prerenderingchange progress ratechange
	readystatechange rejectionhandled reset resize resume scroll scrollend scrollsnapchange
	scrollsnapchanging search securitypolicyviolation seeked seeking select selectionchange
	selectstart slotchange stalled storage submit suspend timeupdate toggle touchcancel
	touchend touchmove touchstart transitioncancel transitionend transitionrun
	transitionstart unhandledrejection unload visibilitychange volumechange waiting
	waitingforkey webglcontextcreationerror webglcontextlost webglcontextrestored
	webkitanimationend webkitanimationiteration webkitanimationstart webkittransitionend
	wheel`)

// keys are those with a name, from https://www.w3.org/TR/uievents-key/, and Space.
// The key for a letter goes by the letter.
var keys = strings.Fields(`
	Space Alt AltGraph CapsLock Control Fn FnLock Meta NumLock ScrollLock Shift Symbol
	SymbolLock Hyper Super Enter Tab ArrowDown ArrowLeft ArrowRight ArrowUp End Home
	PageDown PageUp Backspace Clear Copy CrSel Cut Delete EraseEof ExSel Insert Paste
	Redo Undo Accept Again Attn Cancel ContextMenu Escape Execute Find Help Pause Play
	Props Select ZoomIn ZoomOut BrightnessDown BrightnessUp Eject LogOff Power PowerOff
	PrintScreen Hibernate Standby WakeUp AllCandidates Alphanumeric CodeInput Compose
	Convert Dead FinalMode GroupFirst GroupLast GroupNext GroupPrevious ModeChange
	NextCandidate NonConvert PreviousCandidate Process SingleCandidate HangulMode
	HanjaMode JunjaMode Eisu Hankaku Hiragana HiraganaKatakana KanaMode KanjiMode
	Katakana Romaji Zenkaku ZenkakuHankaku F1 F2 F3 F4 F5 F6 F7 F8 F9 F10 F11 F12 F13
	F14 F15 F16 F17 F18 F19 F20 F21 F22 F23 F24 Soft1 Soft2 Soft3 Soft4 ChannelDown
	ChannelUp Close MailForward MailReply MailSend MediaClose MediaFastForward MediaPause
	MediaPlay MediaPlayPause MediaRecord MediaRewind MediaStop MediaTrackNext
	MediaTrackPrevious New Open Print Save SpellCheck Key11 Key12 AudioBalanceLeft
	AudioBalanceRight AudioBassBoostDown AudioBassBoostToggle AudioBassBoostUp
	AudioFaderFront AudioFaderRear AudioSurroundModeNext AudioTrebleDown AudioTrebleUp
	AudioVolumeDown AudioVolumeUp AudioVolumeMute MicrophoneToggle MicrophoneVolumeDown
	MicrophoneVolumeUp MicrophoneVolumeMute SpeechCorrectionList SpeechInputToggle
	LaunchApplication1 LaunchApplication2 LaunchCalendar LaunchContacts LaunchMail
	LaunchMediaPlayer LaunchMusicPlayer LaunchPhone LaunchScreenSaver LaunchSpreadsheet
	LaunchWebBrowser LaunchWebCam LaunchWordProcessor BrowserBack BrowserFavorites
	BrowserForward BrowserHome BrowserRefresh BrowserSearch BrowserStop AppSwitch Call
	Camera CameraFocus EndCall GoBack GoHome HeadsetHook LastNumberRedial Notification
	MannerMode VoiceDial TV TV3DMode TVAntennaCable TVAudioDescription
	TVAudioDescriptionMixDown TVAudioDescriptionMixUp TVContentsMenu TVDataService TVInput
	TVInputComponent1 TVInputComponent2 TVInputComposite1 TVInputComposite2 TVInputHDMI1
	TVInputHDMI2 TVInputHDMI3 TVInputHDMI4 TVInputVGA1 TVMediaContext TVNetwork
	TVNumberEntry TVPower TVRadioService TVSatellite TVSatelliteBS TVSatelliteCS
	TVSatelliteToggle TVTerrestrialAnalog TVTerrestrialDigital TVTimer AVRInput AVRPower
	ColorF0Red ColorF1Green ColorF2Yellow ColorF3Blue ColorF4Grey ColorF5Brown
	ClosedCaptionToggle Dimmer DisplaySwap DVR Exit FavoriteClear0 FavoriteClear1
	FavoriteClear2 FavoriteClear3 FavoriteRecall0 FavoriteRecall1 FavoriteRecall2
	FavoriteRecall3 FavoriteStore0 FavoriteStore1 FavoriteStore2 FavoriteStore3 Guide
	GuideNextDay GuidePreviousDay Info InstantReplay Link ListProgram LiveContent Lock
	MediaApps MediaAudioTrack MediaLast MediaSkipBackward MediaSkipForward
	MediaStepBackward MediaStepForward MediaTopMenu NavigateIn NavigateNext NavigateOut
	NavigatePrevious NextFavoriteChannel NextUserProfile OnDemand Pairing PinPDown PinPMove
	PinPToggle PinPUp PlaySpeedDown PlaySpeedReset PlaySpeedUp RandomToggle RcLowBattery
	RecordSpeedNext RfBypass ScanChannelsToggle ScreenModeNext Settings SplitScreenToggle
	STBInput STBPower Subtitle Teletext VideoModeNext Wink ZoomToggle`)

// usual has other names that people use for keys, in small letters.
var usual = map[string]string{
	"esc": "Escape", "return": "Enter", "del": "Delete", "ins": "Insert", "spacebar": "Space",
	"up": "ArrowUp", "down": "ArrowDown", "left": "ArrowLeft", "right": "ArrowRight",
	"pgup": "PageUp", "pgdn": "PageDown", "ctrl": "Control",
	"cmd": "Meta", "command": "Meta", "win": "Meta", "windows": "Meta", "option": "Alt",
	"plus": "+", "minus": "-", "slash": "/", "comma": ",", "period": ".", "dot": ".",
}

// wrongKey says what is wrong with a name in the Keys of an action, or "".
func wrongKey(key string) string {
	// Some keys of other alphabets give more than one character.
	if utf8.RuneCountInString(key) == 1 || strings.ContainsFunc(key, func(r rune) bool { return r > 127 }) {
		return ""
	}
	for _, name := range keys {
		if key == name {
			return ""
		}
	}
	if name := strings.TrimSuffix(key, ","); name != key {
		return `"` + name + `" has a comma behind it: only spaces belong between keys`
	}
	// The key can be a plus sign itself.
	if i := strings.LastIndex(strings.TrimSuffix(key, "+"), "+"); i > 0 {
		return wrongTogether(key, strings.Split(key[:i], "+"), key[i+1:])
	}
	meant := usual[strings.ToLower(key)]
	if name, ok := strings.CutPrefix(key, "Key"); ok && len(name) == 1 { // that is KeyboardEvent.code
		meant = strings.ToLower(name)
	} else if name, ok := strings.CutPrefix(key, "Digit"); ok && len(name) == 1 {
		meant = name
	} else if meant == "" {
		meant = nearest(key, keys)
	}
	return `no key is called "` + key + `".` + perhaps(meant)
}

// held has the names that people give to the keys Ctrl, Alt and Shift, in small letters.
var held = map[string]string{
	"ctrl": "Ctrl", "control": "Ctrl", "strg": "Ctrl", "mod": "Ctrl", "cmdorctrl": "Ctrl", "commandorcontrol": "Ctrl",
	"cmd": "Ctrl", "command": "Ctrl", "meta": "Ctrl", "super": "Ctrl", "win": "Ctrl", "windows": "Ctrl",
	"alt": "Alt", "option": "Alt", "opt": "Alt", "shift": "Shift",
}

// wrongTogether says what is wrong with keys that are pressed together, or "".
func wrongTogether(all string, with []string, key string) string {
	down := map[string]bool{}
	for _, name := range with {
		if held[strings.ToLower(name)] == "" {
			return `"` + all + `": keys can only be pressed together with Ctrl, Alt and Shift`
		}
		down[held[strings.ToLower(name)]] = true
	}
	if held[strings.ToLower(key)] != "" {
		return `"` + all + `" has no key besides Ctrl, Alt and Shift`
	}
	r, _ := utf8.DecodeRuneInString(key)
	sign := utf8.RuneCountInString(key) == 1
	letter := sign && unicode.IsLetter(r)
	if sign && !down["Ctrl"] && !down["Alt"] {
		if letter {
			return `Shift makes a capital letter. Write "` + strings.ToUpper(key) + `" instead of "` + all + `"`
		}
		return `"` + all + `": write the sign that Shift gives, such as "?"`
	}
	if sign && !letter && !unicode.IsDigit(r) {
		down["Shift"] = false // it belongs to the sign on some keyboards
	}
	right := ""
	for _, name := range []string{"Ctrl", "Alt", "Shift"} {
		if down[name] {
			right += name + "+"
		}
	}
	if letter {
		key = strings.ToLower(key)
	} else if !sign {
		if wrong := wrongKey(key); wrong != "" {
			return wrong
		}
	}
	if right += key; right != all {
		return `write "` + right + `" instead of "` + all + `"`
	}
	// See IsReservedCommandOrKey in Chromium.
	if down["Ctrl"] && !down["Alt"] && slices.Contains([]string{"n", "t", "w", "Tab", "PageUp", "PageDown"}, key) {
		return `browsers keep "` + all + `" for themselves, and a page never hears of it`
	}
	return ""
}

// prevented are the events at which a page can stop what the browser does by itself.
var prevented = strings.Fields(`
	auxclick beforecopy beforecut beforeinput beforeinstallprompt beforepaste
	beforetoggle cancel click command contextmenu copy cut dblclick drag dragenter
	dragover dragstart drop error gesturechange gestureend gesturestart interest invalid
	keydown keypress keyup mousedown paste pointerdown reset selectstart submit touchend
	touchmove touchstart unhandledrejection webglcontextlost wheel`)

// instead has what can do what Prevent can't.
var instead = map[string]string{
	"input":     `wait for "beforeinput"`,
	"toggle":    `wait for "beforetoggle"`,
	"scroll":    `wait for "wheel" and "touchmove"`,
	"mousemove": `wait for "mousedown"`, "pointermove": "the style touch-action: none keeps a finger from scrolling",
	"focus": `wait for "mousedown"`, "focusin": `wait for "mousedown"`,
	"mouseup": `wait for "click"`, "pointerup": `wait for "click"`,
	"pagehide": "AskBeforeLeaving makes the browser ask", "visibilitychange": "AskBeforeLeaving makes the browser ask",
}

// wrongPrevent says why an action can't prevent anything, or "".
func wrongPrevent(on string) string {
	if slices.Contains(prevented, on) {
		return ""
	}
	why := `at "` + on + `", there is nothing that Prevent could stop`
	if instead[on] != "" {
		why += ": " + instead[on]
	}
	return why
}

// elementEvents are those that only reach the element to which they happen.
var elementEvents = strings.Fields(`
	beforetoggle canplay canplaythrough close cuechange durationchange emptied encrypted
	ended invalid loadeddata loadedmetadata mouseenter mouseleave pause play playing
	pointerenter pointerleave ratechange seeked seeking stalled suspend timeupdate toggle
	volumechange waiting waitingforkey`)

// windowEvents are those that never reach an element.
var windowEvents = strings.Fields(`
	afterprint appinstalled beforeinstallprompt beforeprint devicemotion deviceorientation
	deviceorientationabsolute freeze gamepadconnected gamepaddisconnected hashchange
	languagechange offline online orientationchange pagehide pagereveal pageshow pageswap
	popstate prerenderingchange readystatechange rejectionhandled resume storage
	unhandledrejection visibilitychange`)

// wrongPlace says why an action never hears of an event, or "". It listens on an
// element, on a form, or on the window.
func wrongPlace(on string, element, form bool) string {
	switch {
	case on == "beforeunload":
		return "page code is too late for this event. AskBeforeLeaving says beforehand whether the browser asks"
	case on == "unload":
		return `browsers don't send "unload" any more when they keep the page for Back. Wait for "pagehide"`
	case on == "DOMContentLoaded":
		return "this event can be over when page code starts. Open runs as soon as the page is there"
	case form && on == "focus", form && on == "blur":
		return `the form doesn't hear of "` + on + `" in its fields. Wait for "` + map[string]string{"focus": "focusin", "blur": "focusout"}[on] + `"`
	case !element && slices.Contains(elementEvents, on):
		return `"` + on + `" only reaches the element itself, so the action needs its ID`
	case (element || form) && slices.Contains(windowEvents, on):
		return `"` + on + `" only reaches the window, so the action must not have an ID or a Form`
	}
	return ""
}

// wrongEvent says what is wrong with a name for On, or "".
func wrongEvent(on string) string {
	for _, name := range events {
		if on == name {
			return ""
		}
	}
	meant := nearest(on, events)
	if name, ok := strings.CutPrefix(strings.ToLower(on), "on"); ok && nearest(name, events) != "" {
		meant = nearest(name, events)
	}
	return `no browser has an event "` + on + `".` + perhaps(meant) + " If another script sends it, the action needs Custom: true"
}

// wrongCondition says what is wrong with a condition for Match, or "".
func wrongCondition(text string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(text)), "@media") {
		return `leave out "@media" and what stands behind the condition, such as "(max-width: 600px)"`
	}
	for part := range strings.SplitSeq(strings.ToLower(text), ",") {
		words := strings.Fields(part)
		if len(words) == 2 && (words[0] == "not" || words[0] == "only") {
			words = words[1:]
		}
		switch {
		case len(words) == 1 && slices.Contains([]string{"all", "print", "screen"}, words[0]):
		case !strings.Contains(part, "("):
			return `a condition stands in brackets, such as "(max-width: 600px)"`
		case strings.Count(part, "(") != strings.Count(part, ")"):
			return "a bracket is missing in this condition"
		}
	}
	return ""
}

// elsewhere reports whether an address leads to another website, or to none at all, as
// "mailto:" does.
func elsewhere(address string) bool {
	scheme, _, ok := strings.Cut(address, ":")
	return strings.HasPrefix(address, "//") || ok && !strings.ContainsAny(scheme, "/?#")
}

// methods are those of requests, in small letters.
var methods = strings.Fields("get head post put patch delete options query copy lock mkcol move propfind proppatch report search unlock")

// forbidden are headers that a browser sends by itself, and silently leaves out
// when a page sets them, from https://fetch.spec.whatwg.org/#forbidden-request-header.
var forbidden = strings.Fields(`accept-charset accept-encoding access-control-request-headers
	access-control-request-method access-control-request-private-network connection
	content-length cookie cookie2 date dnt expect host keep-alive origin referer
	set-cookie te trailer transfer-encoding upgrade via`)

// isToken reports whether a name can be that of a header or a cookie.
func isToken(name string) bool {
	return name != "" && !strings.ContainsFunc(name, func(r rune) bool {
		return !(r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("!#$%&'*+-.^_`|~", r)))
	})
}

// attributes are those that the property of an element with another name sets.
var attributes = map[string]string{"classname": "class", "htmlfor": "for", "httpequiv": "http-equiv", "acceptcharset": "accept-charset"}

// switches are the attributes that are on as soon as they are there, whatever
// they say.
var switches = strings.Fields(`allowfullscreen async autofocus autoplay checked controls default
	defer disabled formnovalidate hidden inert ismap itemscope loop multiple muted nomodule
	novalidate open playsinline readonly required reversed selected`)

func perhaps(meant string) string {
	if meant == "" {
		return ""
	}
	return ` Is it "` + meant + `"?`
}

// nearest returns the name that someone most likely meant, or "" if none is close.
func nearest(wrong string, names []string) string {
	wrong = strings.ToLower(wrong)
	least, best := 3, ""
	for _, name := range names {
		if d := distance(wrong, strings.ToLower(name)); d < least && 2*d < len(name) {
			least, best = d, name
		}
	}
	return best
}

// distance counts the letters that have to be put in, taken out or changed to
// make one text from the other.
func distance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := range len(a) {
		diagonal := row[0]
		row[0] = i + 1
		for j := range len(b) {
			change := diagonal
			if a[i] != b[j] {
				change++
			}
			diagonal = row[j+1]
			row[j+1] = min(change, row[j]+1, diagonal+1)
		}
	}
	return row[len(b)]
}
