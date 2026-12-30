package emit

import (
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
	if before, _, ok := strings.Cut(key, "+"); ok && before != "" {
		return `"` + key + `" isn't one key, and keys that are pressed together with Ctrl or Alt don't count here`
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
