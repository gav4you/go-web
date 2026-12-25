// The browser adapter of package web. It is the only code of a page that
// touches the document, storage, timers, the network and other modules. goweb
// puts it into the opening module without these comments.
//
// A page only gets the parts that it uses. Those between "goweb:if" and
// "goweb:end" are left out unless page code can ask for one of the operations
// that stand there. "on:click" stands for an action that waits for this event,
// "form" for one that waits for a form, "saved" for an Open function that looks
// at what was stored before, and "late" for code that is downloaded after the
// opening.
//
// The page object p comes from translated Go code:
//
//	state, browser  the page's state and its web.Browser
//	event()         an empty web.Event
//	take()          the requests that page code made, as an Array of web.Effect
//	open, loading   the functions of the same name in the web.Page
//	actions         [name, function or feature, event, id, keys, form], one per
//	                action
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
	//goweb:if late
	const features = {};
	//goweb:end
	//goweb:if fetch put post postform after cancel
	const pending = new Map();
	//goweb:end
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
				//goweb:if fetch put post postform after cancel
				for (const name of pending.keys()) drop(name);
				//goweb:end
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
			//goweb:if late
			if (typeof a[1] == "string") return wait(a[1], event);
			//goweb:end
			step(a[1], name, event);
		});

	//goweb:if late
	// wait runs an action of a feature once its code is here.
	const wait = (name, event) => {
		const f = (features[name] ||= { name, waiting: [], tries: 0 });
		if (f.actions) return step(f.actions[event.Name], event.Name, event);
		f.waiting.push(event);
		if (p.loading) step(p.loading, "loading", { Feature: name, Failed: false, Reason: "" });
		if (!f.busy) load(f);
	};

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
	//goweb:end

	//goweb:if fetch put post postform after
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
	//goweb:end

	//goweb:if fetch put post postform after cancel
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
		//goweb:if late
		for (const f of Object.values(features)) f.waiting = f.waiting.filter((x) => x.Name != name);
		//goweb:end
	};
	//goweb:end

	//goweb:if fetch put post postform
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
	//goweb:end

	//goweb:if put post postform
	// A request with keepalive goes on when the page is closed. Browsers allow
	// that up to 64 KB.
	const send = (e, method, body = e.Text) =>
		request(e, { method, body, keepalive: e.Text.length < 2e4, headers: body == e.Text ? { "Content-Type": "application/json" } : {} });
	//goweb:end

	//goweb:if form
	// fields reads a form the way the browser would send it, without files.
	const fields = (form, button) => {
		const Fields = Object.create(null);
		const lines = (s) => text(s).replace(/\r\n?|\n/g, "\r\n");
		for (const [name, value] of new FormData(form, button)) {
			if (typeof value == "string") (Fields[lines(name)] ||= []).push(lines(value));
		}
		return JSON.stringify({ Fields });
	};
	//goweb:end

	const effects = {
		// The same text again would make screen readers repeat it.
		text: (e) => {
			const x = find(e.ID);
			if (x.textContent != e.Text) x.textContent = e.Text;
		},
		//goweb:if value
		value: (e) => (find(e.ID).value = e.Text),
		//goweb:end
		attr: (e) => (e.On ? find(e.ID).setAttribute(e.Name, e.Text) : find(e.ID).removeAttribute(e.Name)),
		show: (e) => (find(e.ID).hidden = !e.On),
		enable: (e) => (find(e.ID).disabled = !e.On),
		//goweb:if focus
		focus: (e) => find(e.ID).focus(),
		//goweb:end
		//goweb:if add empty
		add: (e) => (find(e.ID).appendChild(document.createElement(e.Name)).id = e.Text),
		empty: (e) => find(e.ID).replaceChildren(),
		//goweb:end
		//goweb:if save forget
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
		//goweb:end
		//goweb:if fetch
		fetch: (e) => request(e, e.On ? { cache: "reload" } : {}),
		//goweb:end
		//goweb:if put
		put: (e) => send(e, "PUT"),
		//goweb:end
		//goweb:if post
		post: (e) => send(e, "POST"),
		//goweb:end
		//goweb:if postform
		postform: (e) => send(e, "POST", new URLSearchParams(Object.entries(JSON.parse(e.Text)).flatMap(([name, list]) => (list || []).map((x) => [name, x])))),
		//goweb:end
		//goweb:if cancel
		cancel: (e) => drop(e.ID),
		//goweb:end
		//goweb:if after
		after: (e) => {
			const wanted = hold(e.ID, later(() => wanted() && fire(e.ID, {}), e.Num));
		},
		//goweb:end
		fire: (e) => fire(e.ID, {}),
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
	for (const [name, , on, id, keys, form] of p.actions) {
		if (!on) continue;
		const here = id ? find(id) : window;
		here.addEventListener(on, (e) => {
			const x = { ID: id || "" };
			const t = e.target;
			//goweb:if on:storage
			if (on == "storage") {
				if (e.key != config.key) return;
				x.Value = text(e.newValue || "");
			} else
			//goweb:end
			//goweb:if on:keydown on:keyup
			if (e.key) {
				x.Value = e.key == " " ? "Space" : text(e.key);
				if (keys) {
					if (e.ctrlKey || e.metaKey || e.altKey || !keys.split(" ").includes(x.Value)) return;
					e.preventDefault();
				}
			} else
			//goweb:end
			//goweb:if on:click
			if (on == "click") {
				const b = t.closest("[value]");
				if (b) Object.assign(x, { ID: b.id, Value: String(b.value) }); // that of an <li> is a number
			} else
			//goweb:end
			//goweb:if form
			if (form) {
				if (on == "submit") e.preventDefault();
				x.ID = t.id;
				x.Value = fields(here, e.submitter);
			} else
			//goweb:end
			//goweb:if on:visibilitychange
			if (on == "visibilitychange") {
				x.Value = document.visibilityState;
			} else
			//goweb:end
			if (t.currentTime >= 0) {
				x.Num = Math.round(t.currentTime * 1000);
			} else if (typeof t.value == "string") {
				x.Value = text(t.value);
				if (t.type == "checkbox") x.OK = t.checked;
			}
			fire(name, x);
		});
	}

	let Saved = "";
	let Blocked = false;
	//goweb:if saved
	// Storage can be missing, switched off or full.
	try {
		localStorage.setItem("goweb?", "");
		localStorage.removeItem("goweb?");
		Saved = text(localStorage.getItem(config.key) || "");
	} catch {
		Blocked = true;
	}
	//goweb:end
	const Visit = [...crypto.getRandomValues(new Uint8Array(9))].map((n) => (n % 36).toString(36)).join("");
	run(() => step(p.open, "open", { Data: document.getElementById("goweb-data").textContent, Saved, Blocked, Visit }));
};
