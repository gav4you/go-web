// The browser adapter of package device. Each part stands for itself, and a page only gets
// those that it uses.
export default ({ find, fire, text, attach, hold, over }) => {
	//goweb:if device.locate device.follow device.allowed device.notify device.share device.pasted
	// no says why something didn't work. A browser has many names for that.
	const no = (x) => ({ OK: false, Body: x && (x.code == 1 || /NotAllowed|Security|Abort/.test(x.name)) ? "refused" : "unavailable" });
	//goweb:end
	//goweb:if device.locate device.allowed device.share device.pasted
	// once waits for the answer to a question.
	const once = (e, ask, says) => {
		const wanted = hold(e.ID, () => {});
		const answer = (x) => wanted() && fire(e.ID, x);
		new Promise((yes) => yes(ask())).then((x) => answer(says(x)), (x) => answer(no(x)));
	};
	//goweb:end
	//goweb:if device.follow device.hear
	// until goes on until page code cancels it. start returns how to end it.
	const until = (e, start) => {
		let on = true;
		let end = () => {};
		const stop = () => {
			on = false;
			end();
		};
		hold(e.ID, stop);
		over(stop);
		end = start((x) => on && fire(e.ID, x));
	};
	//goweb:end
	//goweb:if device.locate device.follow
	const place = ({ coords: { latitude, longitude, accuracy } }) => ({ Value: `${latitude} ${longitude} ${Math.round(accuracy)}` });
	//goweb:end
	//goweb:if device.awake
	let awake = false;
	let lock;
	const wake = () => {
		if (!awake || document.visibilityState != "visible") return;
		// The browser ends it when nobody sees the page, so this asks again afterwards.
		new Promise((yes) => yes(navigator.wakeLock.request("screen"))).then(
			(x) => {
				lock?.release();
				lock = x;
				if (!awake) x.release();
			},
			() => {},
		);
	};
	//goweb:end

	return {
		//goweb:if device.locate
		"device.locate": (e) => once(e, () => new Promise((yes, no) => navigator.geolocation.getCurrentPosition(yes, no, { enableHighAccuracy: true, timeout: e.Num, maximumAge: 60000 })), place),
		//goweb:end
		//goweb:if device.follow
		"device.follow": (e) =>
			until(e, (tell) => {
				const all = navigator.geolocation;
				if (!all) return tell(no()), () => {};
				const id = all.watchPosition((x) => tell(place(x)), (x) => tell(no(x)), { enableHighAccuracy: true });
				return () => all.clearWatch(id);
			}),
		//goweb:end
		//goweb:if device.allowed
		"device.allowed": (e) => once(e, () => Notification.requestPermission(), (x) => (x == "granted" ? {} : { OK: false, Body: "refused" })),
		//goweb:end
		//goweb:if device.notify
		"device.notify": (e) => {
			let x;
			const wanted = hold(e.ID, () => x?.close());
			const answer = (y) => wanted() && fire(e.ID, y);
			try {
				if (Notification.permission != "granted") return answer({ OK: false, Body: "refused" });
				x = new Notification(e.Name, { body: e.Text, tag: "goweb " + e.ID });
			} catch (y) {
				return answer(no(y));
			}
			x.onerror = () => answer(no());
			x.onclick = () => {
				focus();
				x.close();
				answer({});
			};
		},
		//goweb:end
		//goweb:if device.share
		"device.share": (e) =>
			once(
				e,
				() => {
					const [address, ...words] = e.Text.split("\0");
					return navigator.share({ title: e.Name, text: words.join("\0"), url: new URL(address, location.href).href });
				},
				() => ({}),
			),
		//goweb:end
		//goweb:if device.pasted
		"device.pasted": (e) => once(e, () => navigator.clipboard.readText(), (x) => ({ Value: text(x).replace(/\r\n?/g, "\n") })),
		//goweb:end
		//goweb:if device.print
		"device.print": () => print(),
		//goweb:end
		//goweb:if device.full
		"device.full": (e) => {
			const x = find(e.ID);
			const now = document.fullscreenElement || document.webkitFullscreenElement;
			const how = e.On ? now != x && (x.requestFullscreen || x.webkitRequestFullscreen || x.webkitEnterFullscreen) : now == x && (document.exitFullscreen || document.webkitExitFullscreen);
			if (how) Promise.resolve(how.call(e.On ? x : document)).catch(() => {});
		},
		//goweb:end
		//goweb:if device.awake
		"device.awake": (e) => {
			if (lock === undefined) {
				lock = null;
				attach(document, "visibilitychange", wake);
				over(() => {
					awake = false;
					lock?.release();
				});
			}
			awake = e.On;
			if (awake) wake();
			else lock?.release();
		},
		//goweb:end
		//goweb:if device.save
		"device.save": (e) => {
			const a = document.createElement("a");
			a.href = URL.createObjectURL(new Blob([e.Text], { type: "application/octet-stream" }));
			a.download = e.Name;
			a.click();
			// Some browsers only begin later to read it.
			setTimeout(() => URL.revokeObjectURL(a.href), 60000);
		},
		//goweb:end
		//goweb:if device.tell
		"device.tell": (e) => {
			if (!globalThis.BroadcastChannel) return;
			const all = new BroadcastChannel("goweb " + e.Name);
			all.postMessage(e.Text);
			all.close();
		},
		//goweb:end
		//goweb:if device.hear
		"device.hear": (e) =>
			until(e, (tell) => {
				if (!globalThis.BroadcastChannel) return () => {};
				const all = new BroadcastChannel("goweb " + e.Name);
				all.onmessage = ({ data }) => tell({ Value: text(String(data)) });
				return () => all.close();
			}),
		//goweb:end
	};
};
