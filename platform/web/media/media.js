// The browser adapter of package media. The browser downloads, decodes and
// shows video and sound. The page's preload="none" keeps it from fetching any
// of it before Play.
export default ({ find, fire, leaving }) => {
	// What page code hears about, and the other signs that something happens.
	const names = { playing: "playing", pause: "paused", timeupdate: "time", seeked: "seeked", ended: "ended", progress: "", seeking: "", waiting: "", play: "" };
	const tell = (v, name, at, x) => fire(name, { ID: v.id, Num: Math.round(at * 1000), ...x });

	// Where each video was last, and when. Where a file is damaged, browsers may
	// jump to its end and say that it is over. But a position can't move faster
	// than the clock, unless someone skips. So page code only hears of an end that
	// can be true, and otherwise where the file broke.
	const places = new Map();
	const start = { at: 0, from: 0, seen: -1, back: -1, asked: 0, until: 0, quiet: 0, since: 0, ahead: false, held: false, over: false, said: false, again: 0, missed: false, next: null, lang: "", wish: null, dead: false };
	// Browsers can say the same in several ways, such as with an event and with what
	// play returns. Page code hears the first one of each attempt.
	const broken = (v, Body, at = places.get(v).at) => {
		const place = places.get(v);
		if (place.dead) return;
		place.dead = true;
		tell(v, "broken", at, { OK: false, Body });
	};
	const far = (v) => {
		const { at, when } = places.get(v);
		return v.ended && (v.currentTime - at) * 1000 > (performance.now() - when) * v.playbackRate + 1000;
	};

	// A browser can wait without an end: for a server that says nothing more, or,
	// as Safari does, because of a damaged file. So a video that wants to go on
	// counts as broken after it stood still for 15 seconds and nothing arrived.
	const watch = (v) => {
		const place = places.get(v);
		clearTimeout(place.timer);
		place.timer = setTimeout(() => {
			if (v.paused) return;
			const at = v.currentTime;
			if (at == place.seen) {
				if (v.ended) return end(v);
				waits(v);
				Object.assign(place, { at, when: performance.now() });
				if (++place.quiet == 30) return broken(v, "nothing arrives");
				if (stuck(v)) return hold(v, at);
			}
			place.seen = at;
			watch(v);
		}, 500);
	};
	// After four seconds without another picture, page code hears that the video
	// waits. "missed" says that it has to hear "playing" next.
	const waits = (v) => {
		const place = places.get(v);
		if (place.missed || performance.now() - place.since < 4000) return;
		place.missed = true;
		tell(v, "waiting", v.currentTime);
	};
	// Safari may not say that a video is over when it played for the second time.
	const end = (v) => {
		const place = places.get(v);
		if (place.again && far(v)) return begin(v, place.from);
		const say = () => {
			follow({ target: v, type: "ended" });
			place.said = true;
		};
		v.addEventListener("pause", say, { once: true });
		v.pause();
	};

	const play = (v) =>
		v.play().catch((x) => {
			// AbortError only says that something else came first, such as Pause.
			const at = places.get(v).wish ?? v.currentTime;
			if (x.name == "NotAllowedError") tell(v, "refused", at, { OK: false, Body: x.message });
			else if (x.name != "AbortError") broken(v, x.message, at);
		});

	// Two browsers don't wait for late data as they should. So the adapter pauses
	// the video until there is more, someone skips, or 15 seconds have passed. Page
	// code doesn't hear of that pause.
	const reach = (v) => {
		let end = Infinity;
		for (let i = 0; i < v.buffered.length; i++) if (v.buffered.start(i) <= v.currentTime) end = v.buffered.end(i);
		return end;
	};
	const same = (v, at) => Math.abs(at - places.get(v).back) < 0.5;
	const hold = (v, at) => {
		const place = places.get(v);
		let end = reach(v);
		let since = performance.now();
		const enough = Math.min(end + 2, same(v, at) ? Infinity : at + 10, v.duration - 1);
		const more = () => {
			if (!place.held) return;
			waits(v);
			const now = reach(v);
			if (now > end) [end, since] = [now, performance.now()];
			if (performance.now() - since > 15000) broken(v, "nothing arrives");
			else if (now >= enough || Math.abs(v.currentTime - at) > 1) play(v);
			else return (place.timer = setTimeout(more, 250));
			place.held = false;
		};
		clearTimeout(place.timer);
		place.timer = setTimeout(more, 250);
		place.held = true;
		place.ahead = false;
		place.back = at;
		v.pause();
		v.currentTime = at - 0.1;
		return true;
	};
	// Safari lets the clock of a WebM file run on, with a frozen picture and no
	// sound. Browsers that wait by themselves may only guess where their data ends.
	// They show new pictures after it, or were sent there.
	const late = (v) => {
		const place = places.get(v);
		const end = reach(v);
		if (v.paused || v.seeking || end < place.from || v.currentTime < end + 0.1 || !(end + 1 < v.duration)) return (place.ahead = false);
		if (place.ahead) return hold(v, end);
		place.ahead = true;
		v.requestVideoFrameCallback?.(() => (place.ahead = false));
	};
	// WebKit on Linux stands still without saying "waiting", and leaves out as much
	// when the data comes. It also guesses how much it has, and can be far off. If
	// it stands still again after a pause, only more data than that helps.
	const stuck = (v) => {
		const { at, from } = places.get(v);
		return !v.seeking && (same(v, at) ? reach(v) + 1 < v.duration : at > from + 0.5);
	};

	// A video that was over and starts again can still say that it is at its end:
	// Safari when it has to play while it goes back, and WebKit on Linux for a
	// moment after it went back. It may also stop because of that. So until it has
	// played for a second, "again" counts how often it was started, an end that
	// can't be true starts it once more, and page code hears nothing of it.
	const begin = (v, at) => {
		const place = places.get(v);
		clearTimeout(place.timer);
		clearTimeout(place.stop);
		if (++place.again > 6) return broken(v, "the file is damaged");
		const go = () => {
			clearTimeout(timer);
			v.removeEventListener("seeked", go);
			if (place.next != go) return;
			Object.assign(place, { next: null, when: performance.now() });
			play(v);
			watch(v);
		};
		const timer = setTimeout(go, 1000);
		const now = performance.now();
		Object.assign(place, { next: go, over: false, from: at, at, when: now, since: now });
		v.addEventListener("seeked", go);
		if (!v.seeking || v.currentTime != at) v.currentTime = at;
	};
	// soon looks again after a while, because a browser may go on by itself.
	const soon = (v, timer, wait, f) => {
		const place = places.get(v);
		clearTimeout(place[timer]);
		place[timer] = setTimeout(() => (v.ended ? begin(v, place.from) : f()), wait);
	};

	const follow = ({ target: v, type }) => {
		const place = places.get(v);
		place.quiet = 0;
		if (type == "progress") return;
		// Someone pressed Play.
		if (type == "playing") place.held = false;
		if (type == "playing" || type == "seeking") place.dead = false;
		if (place.held && type == "pause") return;
		const at = v.currentTime;
		const now = performance.now();
		// The browser's own controls start it, too.
		if (type == "play" && place.over) Object.assign(place, { over: false, again: 1, from: v.ended ? 0 : at, at: v.ended ? 0 : at, when: now });
		if (place.again) {
			// Someone skips to the end.
			if (type == "seeking" && v.ended) place.again = 0;
			else if (type == "ended" && (!v.ended || far(v))) return begin(v, place.from);
			else if (far(v)) {
				place.missed ||= type == "playing";
				return soon(v, "timer", 1000, () => watch(v));
			} else if (type == "pause" && !v.ended) {
				// Someone paused it, or "ended" comes next. Others, such as "seeked", may
				// come in between.
				return soon(v, "stop", 100, () => {
					place.again = 0;
					if (v.paused) follow({ target: v, type });
				});
			} else if (type == "timeupdate" && !v.paused && at > place.from + 1) place.again = 0;
		}
		if (type == "timeupdate" && !place.held && late(v)) return;
		if (type == "play" || type == "seeking") place.said = false;
		// Page code knows, or it was moved since.
		if (type == "ended" && (place.said || !v.ended)) return;
		// WebKit on Linux may go to the beginning or the end at once when page code asks
		// for a place in the damaged part.
		if (now < place.until && (at < 1 || v.ended) && Math.abs(at - place.asked) > 1) return broken(v, "the file is damaged", place.asked);
		if (far(v) && type != "seeking") return broken(v, "the file is damaged");
		if (type == "ended") Object.assign(place, { over: true, again: 0 });
		const moves = type == "timeupdate" && at != place.at && !v.paused;
		if (type != "timeupdate") place.from = at;
		if (type == "play" || (at != place.at && !place.held)) place.since = now;
		Object.assign(place, { at, seen: at, when: now });
		if (!place.held) watch(v);
		if (moves && place.missed) tell(v, "playing", at);
		if (moves || type == "playing" || type == "pause" || type == "ended") place.missed = false;
		if (names[type]) tell(v, names[type], at);
	};

	// Browsers say four times a second where a video is, and less often when they
	// are busy. When someone leaves the page, page code hears the exact place first.
	leaving.push(() => places.forEach((_, v) => v.paused || follow({ target: v, type: "timeupdate" })));

	const seek = (v, at, near) => {
		if (Math.abs(v.currentTime - at) <= near) return;
		// Some servers can't send a part of a file. Then a video can't skip.
		const can = [...Array(v.seekable.length).keys()].some((i) => v.seekable.start(i) <= at && at <= v.seekable.end(i));
		const when = performance.now();
		Object.assign(places.get(v), { at, when, since: when, asked: at, until: can ? when + 250 : 0 });
		v.currentTime = at;
	};
	const showing = (v) => [...v.textTracks].find((t) => t.mode == "showing")?.language ?? "";

	// player finds a video or sound, and follows it from the first time on.
	const player = (id) => {
		const v = find(id);
		if (!places.has(v)) {
			const now = performance.now();
			places.set(v, { ...start, at: v.currentTime, when: now, since: now });
			for (const type in names) v.addEventListener(type, follow);
			// The browser tries one file after the other, and only the <source> hears that
			// its file doesn't work. If a file breaks while it plays, Firefox does the
			// same, and would start the next one from the beginning.
			v.addEventListener("error", ({ target: s }) => {
				const { at } = places.get(v);
				// After an error, WebKit on Linux no longer knows where the video was.
				if (s == v) broken(v, v.error?.message || "the file is damaged", v.currentTime || at);
				else if (s.localName == "source" && at) broken(v, "the file is damaged");
				else if (s == [...v.querySelectorAll("source")].pop()) broken(v, "no file can be played");
			}, true);
			// Before the length is known, not every browser remembers a position. The
			// last one that was asked for counts. WebKit may play a little by then.
			v.addEventListener("loadedmetadata", () => {
				const place = places.get(v);
				const at = place.wish;
				place.wish = null;
				if (at != null) seek(v, at, 0.3);
			});
			// The browser's own controls switch captions, too, and a phone does it
			// because of its settings.
			v.textTracks.addEventListener("change", () => {
				const Value = showing(v);
				const place = places.get(v);
				if (v.textTracks.length && Value != place.lang) fire("captioned", { ID: v.id, Value: (place.lang = Value) });
			});
		}
		return v;
	};

	return {
		"media.load": (e) => {
			const v = player(e.ID);
			clearTimeout(places.get(v).timer);
			clearTimeout(places.get(v).stop);
			const now = performance.now();
			Object.assign(places.get(v), start, { when: now, since: now, lang: showing(v) });
			v.load();
		},
		"media.play": (e) => {
			const v = player(e.ID);
			const place = places.get(v);
			place.held = place.dead = false;
			// It is about to start.
			if (place.next) return;
			place.again = 0;
			if (v.ended || (place.over && v.seeking)) return begin(v, v.ended ? 0 : v.currentTime);
			play(v);
			watch(v);
		},
		"media.pause": (e) => {
			const v = player(e.ID);
			const place = places.get(v);
			const lost = place.again && far(v);
			if (place.held || place.next || lost) tell(v, "paused", lost ? place.from : v.currentTime);
			Object.assign(place, { held: false, next: null, again: 0 });
			v.pause();
			if (lost) v.currentTime = place.from;
		},
		"media.seek": (e) => {
			const v = player(e.ID);
			const at = e.Num / 1000;
			places.get(v).dead = false;
			if (v.readyState) seek(v, at, 0.001);
			else places.get(v).wish = at;
		},
		"media.captions": (e) => {
			const v = player(e.ID);
			places.get(v).lang = e.Text;
			for (const t of v.textTracks) t.mode = t.language == e.Text ? "showing" : "disabled";
		},
	};
};
