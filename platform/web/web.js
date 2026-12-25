// The browser adapter of package web. It is the only code of a page that
// touches the document, storage, timers, the network and other modules. goweb
// puts it into the opening module without these comments.
//
// The page object p comes from translated Go code:
//
//	state, browser  the page's state and its web.Browser
//	event()         an empty web.Event
//	take()          the requests that page code made, as an Array of web.Effect
//	open, loading   the functions of the same name in the web.Page
//	actions         [name, function or feature, event, id, keys], one per action
//	adapters        the adapters that came with the opening module
//	shared          what on-demand modules need from the opening module
//
// Two JSON elements in the page belong to it. "goweb-data" is the page's own
// data and reaches Open as it is. "goweb" holds key, the name to save under, and
// modules, which gives each feature its address. If there are any, the page has
// an import map with their digests. Tags in package emit writes all of them.
//
// Handlers run one at a time, in the order of their events. The requests of a
// handler are carried out in order before the next one runs. When a handler
// fails, the page stops, because its state can't be trusted any more: it shows
// the element "goweb-stopped" and ignores later events.
export default (p) => {
	const config = JSON.parse(document.getElementById("goweb").textContent);
	const actions = new Map(p.actions.map((a) => [a[0], a]));
	const features = {};
	const pending = new Map();
	const queue = [];
	let running = false;
	let stopped = false;

	// Go strings hold whole characters only.
	const text = (s) => (s.toWellFormed ? s.toWellFormed() : new TextDecoder().decode(new TextEncoder().encode(s)));

	const find = (id) => {
		const e = document.getElementById(id);
		if (!e) throw Error("the page has no element " + id);
		return e;
	};

	const run = (job) => {
		queue.push(job);
		if (running) return;
		running = true;
		while (queue.length && !stopped) {
			try {
				queue.shift()();
			} catch (e) {
				stopped = true;
				console.error(e);
				for (const name of pending.keys()) drop(name);
				document.getElementById("goweb-stopped")?.removeAttribute("hidden");
			}
		}
		running = false;
	};

	// step runs one function of the page and carries out what it asks for.
	const step = (f, name, x) => {
		f(p.state, p.browser, x);
		const list = p.take();
		if (config.trace) dispatchEvent(new CustomEvent("goweb", { detail: [name, x, list, p.state] }));
		for (const e of list) {
			if (!effects[e.Op]) throw Error("no adapter for " + e.Op);
			e.Num = Number(e.Num); // more than 2^53 is a BigInt in translated code
			effects[e.Op](e);
		}
	};

	// fire runs an action, now or when its code has arrived.
	const fire = (name, x) =>
		run(() => {
			const a = actions.get(name);
			if (!a) return;
			const event = Object.assign(p.event(), { Name: name, OK: true }, x);
			if (typeof a[1] != "string") return step(a[1], name, event);
			const f = (features[a[1]] ||= { name: a[1], waiting: [], tries: 0 });
			if (f.actions) return step(f.actions[name], name, event);
			f.waiting.push(event);
			if (p.loading) step(p.loading, "loading", { Feature: f.name, Failed: false, Reason: "" });
			if (!f.busy) load(f);
		});

	// load downloads the code of a feature. The browser checks its digest: Safari
	// with the import map, and others also with modulepreload. A module that
	// failed keeps failing under the same address in some browsers, so another
	// attempt uses a new one. The import map doesn't know that address, so then
	// fetch checks it first. Nothing is repeated without an event.
	const load = async (f) => {
		const address = config.modules[f.name];
		const url = new URL(address + (f.tries ? "?retry=" + f.tries : ""), document.baseURI).href;
		const integrity = JSON.parse(document.querySelector("script[type=importmap]").textContent).integrity[address];
		f.busy = true;
		let timer;
		try {
			const late = new Promise((_, no) => (timer = setTimeout(no, 20000, Error("no reply in time"))));
			if (f.tries++) await Promise.race([fetch(url, { integrity }), late]);
			const link = document.createElement("link");
			const checked =
				link.relList.supports("modulepreload") &&
				new Promise((yes, no) => {
					link.rel = "modulepreload";
					link.integrity = integrity;
					link.href = url;
					link.onload = yes;
					link.onerror = () => no(Error("the download failed"));
					document.head.append(link);
				});
			await Promise.race([checked, late]);
			const module = (await Promise.race([import(url), late])).default(p.shared);
			add(module.adapters);
			f.actions = module.actions;
			run(() => {
				for (const x of f.waiting.splice(0)) fire(x.Name, x);
			});
		} catch (e) {
			run(() => {
				if (f.waiting.splice(0).length && p.loading) step(p.loading, "loading", { Feature: f.name, Failed: true, Reason: e.message });
			});
		}
		clearTimeout(timer);
		f.busy = false;
	};

	// later runs f after some milliseconds, and returns how to stop that. A browser
	// counts up to 2^31-1 of them, about 25 days, and runs anything later at once.
	const later = (f, ms) => {
		let timer;
		const wait = () => {
			const now = Math.min(ms, 2 ** 31 - 1);
			ms -= now;
			timer = setTimeout(ms ? wait : f, now);
		};
		wait();
		return () => clearTimeout(timer);
	};

	// hold remembers how to stop something that will fire an action later. The
	// function it returns says whether that is still wanted, once.
	const hold = (name, stop) => {
		const set = pending.get(name) || pending.set(name, new Set()).get(name);
		set.add(stop);
		return () => set.delete(stop);
	};

	const drop = (name) => {
		const set = pending.get(name) || [];
		pending.delete(name);
		for (const stop of set) {
			set.delete(stop);
			stop();
		}
		for (const f of Object.values(features)) f.waiting = f.waiting.filter((x) => x.Name != name);
	};

	const request = (e, init) => {
		const abort = new AbortController();
		const wanted = hold(e.ID, () => abort.abort());
		let slow = false;
		const stop = later(() => {
			slow = true;
			abort.abort();
		}, e.Num);
		const reply = (x) => {
			stop();
			if (wanted()) fire(e.ID, x);
		};
		fetch(e.Name, { ...init, signal: abort.signal })
			.then(async (r) => reply({ OK: r.ok, Status: r.status, Body: text(await r.text()) }))
			.catch((x) => reply({ OK: false, Body: slow ? "no reply in time" : x.message }));
	};

	const effects = {
		// The same text again would make screen readers repeat it.
		text: (e) => {
			const x = find(e.ID);
			if (x.textContent != e.Text) x.textContent = e.Text;
		},
		value: (e) => (find(e.ID).value = e.Text),
		attr: (e) => (e.On ? find(e.ID).setAttribute(e.Name, e.Text) : find(e.ID).removeAttribute(e.Name)),
		show: (e) => (find(e.ID).hidden = !e.On),
		enable: (e) => (find(e.ID).disabled = !e.On),
		focus: (e) => find(e.ID).focus(),
		add: (e) => (find(e.ID).appendChild(document.createElement(e.Name)).id = e.Text),
		empty: (e) => find(e.ID).replaceChildren(),
		save: (e) => {
			try {
				localStorage.setItem(config.key, e.Text);
			} catch (x) {
				fire("saved", { OK: false, Body: x.message });
			}
		},
		forget: () => {
			try {
				localStorage.removeItem(config.key);
			} catch {}
		},
		fetch: (e) => request(e, e.On ? { cache: "reload" } : {}),
		put: (e) => request(e, { method: "PUT", keepalive: true, body: e.Text, headers: { "Content-Type": "application/json" } }),
		cancel: (e) => drop(e.ID),
		fire: (e) => fire(e.ID, {}),
		after: (e) => {
			const wanted = hold(e.ID, later(() => wanted() && fire(e.ID, {}), e.Num));
		},
	};

	// An adapter can put a function into leaving. When someone leaves the page, it
	// runs before the page's own action for that.
	const leaving = [];
	addEventListener("pagehide", () => leaving.forEach((f) => f()));

	const add = (list) => {
		for (const make of list) Object.assign(effects, make({ find, fire, text, leaving }));
	};
	add(p.adapters);

	// listen turns a browser event into a web.Event.
	for (const [name, , on, id, keys] of p.actions) {
		if (!on) continue;
		(id ? find(id) : window).addEventListener(on, (e) => {
			const x = { ID: id || "" };
			const t = e.target;
			if (on == "storage") {
				if (e.key != config.key) return;
				x.Value = text(e.newValue || "");
			} else if (e.key) {
				x.Value = e.key == " " ? "Space" : text(e.key);
				if (keys) {
					if (e.ctrlKey || e.metaKey || e.altKey || !keys.split(" ").includes(x.Value)) return;
					e.preventDefault();
				}
			} else if (on == "click") {
				const b = t.closest("[value]");
				if (b) Object.assign(x, { ID: b.id, Value: String(b.value) }); // that of an <li> is a number
			} else if (on == "submit") {
				e.preventDefault();
			} else if (on == "visibilitychange") {
				x.Value = document.visibilityState;
			} else if (t.currentTime >= 0) {
				x.Num = Math.round(t.currentTime * 1000);
			} else if (typeof t.value == "string") {
				x.Value = text(t.value);
				if (t.type == "checkbox") x.OK = t.checked;
			}
			fire(name, x);
		});
	}

	// Storage can be missing, switched off or full.
	let Saved = "";
	let Blocked = false;
	try {
		localStorage.setItem("goweb?", "");
		localStorage.removeItem("goweb?");
		Saved = text(localStorage.getItem(config.key) || "");
	} catch {
		Blocked = true;
	}
	const Visit = [...crypto.getRandomValues(new Uint8Array(9))].map((n) => (n % 36).toString(36)).join("");
	run(() => step(p.open, "open", { Data: document.getElementById("goweb-data").textContent, Saved, Blocked, Visit }));
};
