// The browser adapter of package media. The browser downloads, decodes and
// shows video and sound. The page's preload="none" keeps it from fetching any
// of it before Play.
export default ({ find, fire }) => {
	// Where a file is damaged, browsers may jump to its end and say that it is
	// over. But a position can't move faster than the clock, and not at all while
	// the video waits. So page code only hears of an end that can be true, and
	// otherwise where the file broke.
	const places = new WeakMap();
	const broken = (v, body) => fire("broken", { ID: v.id, OK: false, Num: Math.round(places.get(v).at * 1000), Body: body });
	const follow = (x) => {
		const v = x.target;
		const place = places.get(v);
		if (!place) return;
		const now = performance.now();
		const played = place.since && (now - place.since) * v.playbackRate; // milliseconds
		if (v.ended && x.type != "seeking" && (v.currentTime - place.at) * 1000 > played + 1000) {
			x.stopImmediatePropagation();
			broken(v, "the file is damaged");
		} else Object.assign(place, { at: v.currentTime, since: ["seeking", "waiting", "pause"].includes(x.type) ? 0 : now });
	};
	for (const kind of ["seeking", "seeked", "waiting", "playing", "timeupdate", "pause", "ended"]) addEventListener(kind, follow, true);

	return {
		"media.load": (e) => {
			const v = find(e.ID);
			places.set(v, { at: 0, since: 0 });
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
		"media.play": (e) =>
			find(e.ID)
				.play()
				.catch((x) => {
					// AbortError only says that something else came first, such as Pause.
					if (x.name != "AbortError") fire(x.name == "NotAllowedError" ? "refused" : "broken", { ID: e.ID, OK: false, Body: x.message });
				}),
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
			for (const t of find(e.ID).textTracks) t.mode = t.language == e.Text ? "showing" : "disabled";
		},
	};
};
