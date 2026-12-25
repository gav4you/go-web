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
	// counts as broken after 15 seconds in which nothing happened. And WebKit on
	// Linux can say that it plays while it stands still for lack of data, and then
	// it leaves out what comes late. Sent to the same place again, it waits.
	const watch = (v, again) => {
		const place = places.get(v);
		clearTimeout(place.timer);
		place.timer = setTimeout(
			() => {
				if (v.paused || v.ended) return;
				if (!again) {
					if (v.readyState > 2 && place.at > place.from && v.currentTime == place.at) v.currentTime = place.at;
					watch(v, true);
				} else if (v.readyState < 3) broken(v, "nothing arrives");
			},
			again ? 14000 : 1000,
		);
	};

	const play = (v) =>
		v.play().catch((x) => {
			// AbortError only says that something else came first, such as Pause.
			if (x.name != "AbortError") fire(x.name == "NotAllowedError" ? "refused" : "broken", { ID: v.id, OK: false, Body: x.message });
		});

	// Safari lets the clock of a WebM file run on when its data is late, with a
	// frozen picture and no sound. So the video pauses at the end of its data until
	// there is more, or for 15 seconds, and page code doesn't hear of that pause.
	// Browsers that wait by themselves may only guess where their data ends. They
	// show new pictures after it, or were sent there.
	const reach = (v) => {
		let end = Infinity;
		for (let i = 0; i < v.buffered.length; i++) if (v.buffered.start(i) <= v.currentTime) end = v.buffered.end(i);
		return end;
	};
	const late = (v) => {
		const place = places.get(v);
		const end = reach(v);
		if (v.paused || v.seeking || end < place.from || v.currentTime < end + 0.1 || !(end + 1 < v.duration)) return (place.over = false);
		if (place.over) return hold(v, end);
		place.over = true;
		v.requestVideoFrameCallback?.(() => (place.over = false));
	};
	const hold = (v, end) => {
		const place = places.get(v);
		let since = performance.now();
		const more = () => {
			if (!place.held) return;
			const now = reach(v);
			if (now > end) [end, since] = [now, performance.now()];
			if (performance.now() - since > 15000) broken(v, "nothing arrives");
			else if (now > v.currentTime + 2 || now + 1 > v.duration) play(v);
			else return (place.timer = setTimeout(more, 250));
			place.held = false;
		};
		clearTimeout(place.timer);
		place.timer = setTimeout(more, 250);
		place.held = true;
		place.over = false;
		v.pause();
		v.currentTime = end - 0.1;
		return true;
	};
	const follow = ({ target: v, type }) => {
		const place = places.get(v);
		if (type == "playing") place.held = false; // someone pressed Play
		if (place.held ? type == "pause" : type == "timeupdate" && late(v)) return;
		if (!place.held) watch(v);
		if (type != "progress") {
			const at = v.currentTime;
			const now = performance.now();
			const played = place.since && (now - place.since) * v.playbackRate; // milliseconds
			if (v.ended && type != "seeking" && (at - place.at) * 1000 > played + 1000) return broken(v, "the file is damaged");
			if (type != "timeupdate") place.from = at;
			Object.assign(place, { at, since: ["seeking", "waiting", "pause"].includes(type) ? 0 : now });
		}
		if (names[type]) tell(v, names[type], v.currentTime);
	};

	// player finds a video or sound, and follows it from the first time on.
	const player = (id) => {
		const v = find(id);
		if (!places.has(v)) {
			places.set(v, { at: v.currentTime, from: 0, since: 0 });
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
			Object.assign(places.get(v), { at: 0, from: 0, since: 0, held: false, lang: "" });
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
			places.get(v).held = false;
			play(v);
			watch(v);
		},
		"media.pause": (e) => {
			const v = player(e.ID);
			const place = places.get(v);
			if (place.held) tell(v, "paused", v.currentTime);
			place.held = false;
			v.pause();
		},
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
