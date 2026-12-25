// The browser adapter of package media. The browser downloads, decodes and
// shows video and sound. The page's preload="none" keeps it from fetching any
// of it before Play.
export default ({ find, fire }) => ({
	"media.load": (e) => {
		const v = find(e.ID);
		// The browser tries one file after the other. If none works, only the last
		// <source> hears of it.
		v.querySelector("source:last-of-type")?.addEventListener("error", () => fire("broken", { ID: e.ID, OK: false, Body: "no file can be played" }));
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
});
