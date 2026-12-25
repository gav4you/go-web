// The browser adapter of package media. The browser downloads, decodes and
// shows video and sound. The page's preload="none" keeps it from fetching any
// of it before Play.
export default ({ find, fire }) => {
	// What page code hears about, and the other signs that something happens.
	const names = { playing: "playing", pause: "paused", timeupdate: "time", seeked: "seeked", ended: "ended", progress: "", seeking: "", waiting: "" };
	const tell = (v, name, at, x) => fire(name, { ID: v.id, Num: Math.round(at * 1000), ...x });

	// Where a file is damaged, browsers may jump to its end and say that it is
	// over. But a position can't move faster than the clock, and not at all while
	// the video waits. So page code only hears of an end that can be true, and
	// otherwise where the file broke.
	const places = new WeakMap();
	const broken = (v, Body, at = places.get(v).at) => tell(v, "broken", at, { OK: false, Body });

	// A browser can wait without an end: for a server that says nothing more, or,
	// as Safari does, because of a damaged file. So a video that wants to go on
	// counts as broken after 15 seconds in which nothing happened.
	const watch = (v) => {
		const place = places.get(v);
		clearTimeout(place.timer);
		place.timer = setTimeout(() => v.paused || v.ended || (v.readyState > 2 && !place.held) || broken(v, "nothing arrives"), 15000);
	};

	// Safari lets the clock of a WebM file run on when its data is late, with a
	// frozen picture and no sound. Moved back to the end of the data, it waits.
	// Other browsers wait by themselves, and some only guess where their data ends,
	// so this also looks whether anything new was decoded.
	const late = (v, type) => {
		const place = places.get(v);
		const decoded = (v.getVideoPlaybackQuality?.().totalVideoFrames ?? 0) + (v.webkitAudioDecodedByteCount ?? 0);
		if (decoded != place.decoded || type != "timeupdate") Object.assign(place, { decoded, moving: v.currentTime });
		let end = Infinity;
		for (let i = 0; i < v.buffered.length; i++) if (v.buffered.start(i) <= v.currentTime) end = v.buffered.end(i);
		if (end > place.held || v.currentTime < place.held) place.held = 0;
		if (v.paused || v.seeking || !decoded || v.currentTime < Math.max(place.moving + 0.2, end + 0.1) || !(end + 1 < v.duration)) return false;
		v.currentTime = end + 0.01;
		place.held = end;
		return true;
	};
	const follow = ({ target: v, type }) => {
		const place = places.get(v);
		if (late(v, type)) return;
		if (!place.held) watch(v);
		if (type != "progress") {
			const at = v.currentTime;
			const now = performance.now();
			const played = place.since && (now - place.since) * v.playbackRate; // milliseconds
			if (v.ended && type != "seeking" && (at - place.at) * 1000 > played + 1000) return broken(v, "the file is damaged");
			Object.assign(place, { at, since: ["seeking", "waiting", "pause"].includes(type) ? 0 : now });
		}
		if (names[type]) tell(v, names[type], v.currentTime);
	};

	// player finds a video or sound, and follows it from the first time on.
	const player = (id) => {
		const v = find(id);
		if (!places.has(v)) {
			places.set(v, { at: v.currentTime, since: 0, held: 0 });
			for (const type in names) v.addEventListener(type, follow);
			v.addEventListener("error", () => broken(v, v.error?.message || "the file is damaged", v.currentTime));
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
			Object.assign(places.get(v), { at: 0, since: 0, held: 0, lang: "" });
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
			v.play().catch((x) => {
				// AbortError only says that something else came first, such as Pause.
				if (x.name != "AbortError") fire(x.name == "NotAllowedError" ? "refused" : "broken", { ID: e.ID, OK: false, Body: x.message });
			});
			watch(v);
		},
		"media.pause": (e) => player(e.ID).pause(),
		"media.seek": (e) => {
			const v = player(e.ID);
			const seek = () => {
				if (Math.abs(v.currentTime * 1000 - e.Num) > 1) v.currentTime = e.Num / 1000;
			};
			// Before the length is known, not every browser remembers a position. The
			// last one that was asked for runs last.
			if (v.readyState) seek();
			else v.addEventListener("loadedmetadata", seek, { once: true });
		},
		"media.captions": (e) => {
			const v = player(e.ID);
			places.get(v).lang = e.Text;
			for (const t of v.textTracks) t.mode = t.language == e.Text ? "showing" : "disabled";
		},
	};
};
