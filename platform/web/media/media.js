// The browser adapter of package media. The browser downloads, decodes and
// shows video and sound. The page's preload="none" keeps it from fetching any
// of it before Play.
export default ({ find, fire }) => {
	// Where a file is damaged, browsers may jump to its end and say that it is
	// over. But a position can't move faster than the clock, and not at all while
	// the video waits. So page code only hears of an end that can be true, and
	// otherwise where the file broke.
	const places = new WeakMap();
	const placeOf = (v) => {
		if (!places.has(v)) {
			places.set(v, { at: v.currentTime, since: 0 });
			// The browser's own controls switch captions, too, and a phone does it
			// because of its settings.
			v.textTracks.addEventListener("change", () => {
				const Value = [...v.textTracks].find((t) => t.mode == "showing")?.language ?? "";
				const place = places.get(v);
				if (v.textTracks.length && Value != place.lang) fire("captioned", { ID: v.id, Value: (place.lang = Value) });
			});
		}
		return places.get(v);
	};
	const broken = (v, body) => fire("broken", { ID: v.id, OK: false, Num: Math.round(places.get(v).at * 1000), Body: body });
	// A browser can wait without an end: for a server that says nothing more, or,
	// as Safari does, because of a damaged file. So a video that wants to go on
	// counts as broken after 15 seconds in which nothing happened.
	const watch = (v) => {
		const place = placeOf(v);
		clearTimeout(place.timer);
		place.timer = setTimeout(() => v.paused || v.ended || v.readyState > 2 || broken(v, "nothing arrives"), 15000);
	};
	const follow = (x) => {
		const v = x.target;
		const place = places.get(v);
		if (!place) return;
		watch(v);
		if (x.type == "progress") return;
		const now = performance.now();
		const played = place.since && (now - place.since) * v.playbackRate; // milliseconds
		if (v.ended && x.type != "seeking" && (v.currentTime - place.at) * 1000 > played + 1000) {
			x.stopImmediatePropagation();
			broken(v, "the file is damaged");
		} else Object.assign(place, { at: v.currentTime, since: ["seeking", "waiting", "pause"].includes(x.type) ? 0 : now });
	};
	for (const kind of ["progress", "seeking", "seeked", "waiting", "playing", "timeupdate", "pause", "ended"]) addEventListener(kind, follow, true);

	return {
		"media.load": (e) => {
			const v = find(e.ID);
			Object.assign(placeOf(v), { at: 0, since: 0, lang: "" });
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
			const v = find(e.ID);
			v.play().catch((x) => {
				// AbortError only says that something else came first, such as Pause.
				if (x.name != "AbortError") fire(x.name == "NotAllowedError" ? "refused" : "broken", { ID: e.ID, OK: false, Body: x.message });
			});
			watch(v);
		},
		"media.pause": (e) => find(e.ID).pause(),
		"media.seek": (e) => {
			const v = find(e.ID);
			const seek = () => {
				if (Math.abs(v.currentTime * 1000 - e.Num) > 1) v.currentTime = e.Num / 1000;
			};
			// Before the length is known, not every browser remembers a position. The
			// last one that was asked for runs last.
			if (v.readyState) seek();
			else v.addEventListener("loadedmetadata", seek, { once: true });
		},
		"media.captions": (e) => {
			const v = find(e.ID);
			placeOf(v).lang = e.Text;
			for (const t of v.textTracks) t.mode = t.language == e.Text ? "showing" : "disabled";
		},
	};
};
