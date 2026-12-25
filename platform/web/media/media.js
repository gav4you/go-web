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
	const start = { at: 0, from: 0, seen: -1, back: -1, asked: 0, until: 0, quiet: 0, over: false, held: false, end: 0, next: null, lang: "" };
	const broken = (v, Body, at = places.get(v).at) => tell(v, "broken", at, { OK: false, Body });

	// A browser can wait without an end: for a server that says nothing more, or,
	// as Safari does, because of a damaged file. So a video that wants to go on
	// counts as broken after it stood still for 15 seconds and nothing arrived.
	const watch = (v) => {
		const place = places.get(v);
		clearTimeout(place.timer);
		place.timer = setTimeout(() => {
			if (v.ended && place.end > 1) return back(v);
			if (v.paused || v.ended) return;
			const at = v.currentTime;
			if (at == place.seen) {
				Object.assign(place, { at, when: performance.now() });
				if (++place.quiet == 30) return broken(v, "nothing arrives");
				if (stuck(v)) return hold(v, at);
			}
			place.seen = at;
			watch(v);
		}, 500);
	};

	const play = (v) =>
		v.play().catch((x) => {
			// AbortError only says that something else came first, such as Pause.
			if (x.name != "AbortError") fire(x.name == "NotAllowedError" ? "refused" : "broken", { ID: v.id, OK: false, Body: x.message });
		});

	// Two browsers don't wait for late data as they should. So the adapter pauses
	// the video until there is more, someone skips, or 15 seconds have passed. Page
	// code doesn't hear of that pause.
	const reach = (v) => {
		let end = Infinity;
		for (let i = 0; i < v.buffered.length; i++) if (v.buffered.start(i) <= v.currentTime) end = v.buffered.end(i);
		return end;
	};
	const again = (v, at) => Math.abs(at - places.get(v).back) < 0.5;
	const hold = (v, at) => {
		const place = places.get(v);
		let end = reach(v);
		let since = performance.now();
		const enough = Math.min(end + 2, again(v, at) ? Infinity : at + 10, v.duration - 1);
		const more = () => {
			if (!place.held) return;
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
		place.over = false;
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
		if (v.paused || v.seeking || end < place.from || v.currentTime < end + 0.1 || !(end + 1 < v.duration)) return (place.over = false);
		if (place.over) return hold(v, end);
		place.over = true;
		v.requestVideoFrameCallback?.(() => (place.over = false));
	};
	// WebKit on Linux stands still without saying "waiting", and leaves out as much
	// when the data comes. It also guesses how much it has, and can be far off. If
	// it stands still again after a pause, only more data than that helps.
	const stuck = (v) => {
		const { at, from } = places.get(v);
		return !v.seeking && (again(v, at) ? reach(v) + 1 < v.duration : at > from + 0.5);
	};
	// If a video has to play while it still goes back from its end, Safari may stay
	// where it is, or say at once that it is over again. So the adapter starts it
	// when it is there.
	const restart = (v, at = v.currentTime) => {
		const place = places.get(v);
		const go = () => {
			clearTimeout(timer);
			v.removeEventListener("seeked", go);
			if (place.next != go) return;
			place.next = null;
			play(v);
			watch(v);
		};
		const timer = setTimeout(go, 1000);
		place.next = go;
		v.addEventListener("seeked", go);
		if (at != v.currentTime) v.currentTime = at;
	};
	// The browser's own controls don't wait for that. Then the adapter starts the
	// video again: at once if Safari says that it is over, and otherwise after a
	// second, because sometimes Safari goes on by itself.
	const back = (v, wait = 1000) => {
		const place = places.get(v);
		clearTimeout(place.timer);
		place.timer = setTimeout(() => {
			if (!v.ended) return watch(v);
			if (place.end++ > 4) return broken(v, "the file is damaged");
			restart(v, place.from);
		}, wait);
	};
	const follow = ({ target: v, type }) => {
		const place = places.get(v);
		place.quiet = 0;
		if (type == "progress") return;
		if (type == "playing") place.held = false; // someone pressed Play
		if (type == "play" && place.end) place.end = 2;
		const at = v.currentTime;
		const now = performance.now();
		const jumped = v.ended && (at - place.at) * 1000 > (now - place.when) * v.playbackRate + 1000;
		if (jumped && place.end > 1) return back(v, type == "ended" ? 0 : 1000);
		if (place.held ? type == "pause" : type == "timeupdate" && late(v)) return;
		if (type == "ended" && !v.ended) return; // it was moved since
		// WebKit on Linux may go to the beginning or the end at once when page code asks
		// for a place in the damaged part.
		if (now < place.until && (at < 1 || v.ended) && Math.abs(at - place.asked) > 1) return broken(v, "the file is damaged", place.asked);
		if (jumped && type != "seeking") return broken(v, "the file is damaged");
		if (v.ended) place.end = 1;
		else if (type == "timeupdate" && !v.paused && at > place.from + 1) place.end = 0;
		if (type != "timeupdate") place.from = at;
		Object.assign(place, { at, seen: at, when: now });
		if (!place.held) watch(v);
		if (names[type]) tell(v, names[type], at);
	};

	// Browsers say four times a second where a video is, and less often when they
	// are busy. When someone leaves the page, page code hears the exact place first.
	leaving.push(() => places.forEach((_, v) => v.paused || follow({ target: v, type: "timeupdate" })));

	// player finds a video or sound, and follows it from the first time on.
	const player = (id) => {
		const v = find(id);
		if (!places.has(v)) {
			places.set(v, { ...start, at: v.currentTime, when: performance.now() });
			for (const type in names) v.addEventListener(type, follow);
			// After an error, WebKit on Linux no longer knows where the video was.
			v.addEventListener("error", () => broken(v, v.error?.message || "the file is damaged", v.currentTime || places.get(v).at));
			// The browser's own controls switch captions, too, and a phone does it
			// because of its settings.
			v.textTracks.addEventListener("change", () => {
				const Value = [...v.textTracks].find((t) => t.mode == "showing")?.language ?? "";
				const place = places.get(v);
				if (v.textTracks.length && Value != place.lang) fire("captioned", { ID: v.id, Value: (place.lang = Value) });
			});
		}
		return v;
	};

	return {
		"media.load": (e) => {
			const v = player(e.ID);
			Object.assign(places.get(v), start, { when: performance.now() });
			// The browser tries one file after the other, and only the <source> hears that
			// its file doesn't work. If a file breaks while it plays, Firefox does the
			// same, and would start the next one from the beginning.
			const files = v.querySelectorAll("source");
			files.forEach((s, i) =>
				s.addEventListener("error", () => {
					if (places.get(v).at) broken(v, "the file is damaged");
					else if (i == files.length - 1) broken(v, "no file can be played");
				}),
			);
			v.load();
		},
		"media.play": (e) => {
			const v = player(e.ID);
			const place = places.get(v);
			place.held = false;
			if (place.end && (v.ended || v.seeking)) return restart(v, v.ended ? 0 : undefined);
			play(v);
			watch(v);
		},
		"media.pause": (e) => {
			const v = player(e.ID);
			const place = places.get(v);
			if (place.held || place.next) tell(v, "paused", v.currentTime);
			Object.assign(place, { held: false, next: null });
			v.pause();
		},
		"media.seek": (e) => {
			const v = player(e.ID);
			const at = e.Num / 1000;
			const seek = (near) => {
				if (Math.abs(v.currentTime - at) <= near) return;
				// Some servers can't send a part of a file. Then a video can't skip.
				const can = [...Array(v.seekable.length).keys()].some((i) => v.seekable.start(i) <= at && at <= v.seekable.end(i));
				const when = performance.now();
				Object.assign(places.get(v), { at, when, asked: at, until: can ? when + 250 : 0 });
				v.currentTime = at;
			};
			// Before the length is known, not every browser remembers a position. The
			// last one that was asked for runs last. WebKit may play a little by then.
			if (v.readyState) seek(0.001);
			else v.addEventListener("loadedmetadata", () => seek(0.3), { once: true });
		},
		"media.captions": (e) => {
			const v = player(e.ID);
			places.get(v).lang = e.Text;
			for (const t of v.textTracks) t.mode = t.language == e.Text ? "showing" : "disabled";
		},
	};
};
