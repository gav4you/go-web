// The browser adapter of package web. It is the only code of a page that
// touches the document, storage, timers, the network and other modules. goweb
// puts it into the opening module without these comments.
//
// A page only gets the parts that it uses. Those between "goweb:if" and
// "goweb:end" are left out unless page code can ask for one of the operations
// that stand there. "on:click" stands for an action that waits for this event,
// "on:drag" for one that waits for any part of dragging and dropping, "form" for
// one that waits for a form, "native" for one whose form or link the browser may
// take itself, "prevent" for one with Prevent, "together" for one with keys that
// are pressed together, "editable" for one that can hear of a text that somebody
// writes into the page, "links" for one with Links, "event:Files" for page code
// that looks at this field of a web.Event, "start:Address" for an Open function
// that looks at the address, "saved" for one that looks at what was stored before,
// "late" for code that is downloaded after the opening, "loose" for texts with
// bytes that are no character, and "throws" for a panic with a value that something
// could recover: its text is only asked for when nothing did.
//
// The page object p comes from translated Go code:
//
//	state, browser  the page's state and its web.Browser
//	event()         an empty web.Event, with the fields that page code looks at
//	list(array)     a slice of Go, if page code looks at Files
//	take()          the requests that page code made, as an Array of web.Effect
//	start           runs the start-up code of the Go packages
//	open, loading   the functions of the same name in the web.Page
//	actions         [name, function or feature, event, id, keys, is], one per
//	                action, see listen
//	adapters        the adapters that came with the opening module
//	shared          what on-demand modules need from the opening module
//
// Two JSON elements in the page belong to it. "goweb-data" is the page's own
// data and reaches Open as it is. "goweb" holds key, the name to save under, and
// modules, which has the address and the digest of each feature. Package pages
// writes both.
//
// Handlers run one at a time, in the order of their events. The requests of a
// handler are carried out in order before the next one runs. When a handler
// fails, or the start of the page, the page stops, because its state can't be
// trusted any more: it shows the element "goweb-stopped" and leaves later events
// to the browser, except forms that only page code can send. A request that is on
// its way goes on, because it may save someone's work. The element "goweb-waiting"
// is for the time before this code is here, and goes away when it starts.
//
// Old libraries on the same page change some of the browser's own functions. So
// Array.from, reduce, the entries of a list, startsWith with a second argument,
// Date.parse, Event, remove for an element without a place, and JSON.stringify
// for lists don't stand here or in the runtime of package emit.
export default (p) => {
	let config;
	const actions = new Map(p.actions.map((a) => [a[0], a]));
	//goweb:if late
	const features = new Map();
	//goweb:end
	//goweb:if late html work
	// A page can demand that addresses of scripts, and HTML, come from a policy with a
	// name.
	let policy;
	try {
		policy = trustedTypes.createPolicy("goweb", {
			createScriptURL: (x) => x,
			//goweb:if html
			createHTML: (x) => x,
			//goweb:end
		});
	} catch {
		// This browser doesn't know that, or the page forbids this name.
	}
	//goweb:end
	//goweb:if fetch put post postform send stream upload listen read after frame cancel match visible copy work canvas.file canvas.measure device.locate device.follow device.allowed device.notify device.share device.pasted device.hear socket.open
	const pending = new Map();
	//goweb:end
	// On the maker's own computer, another file looks at each step. See package build.
	let steps;
	const queue = [];
	let running = false;
	let stopped = false;
	// Says that another page has taken its place.
	let gone = false;
	// Its listeners end then, so that nothing keeps its variables.
	const end = new AbortController();
	const attach = (target, on, f, capture) => target.addEventListener(on, f, { capture, signal: end.signal });

	//goweb:if frame
	// The times of the last picture that each action has seen, and of the page's start.
	const pictures = {};
	let started;
	//goweb:end

	//goweb:if late fetch put post postform send stream upload listen open push replace work
	// An address is meant for the folder of this page. A script that puts the next
	// page into the document can change the browser's own address before that. Page
	// code can do so, too, but its later modules stay where they are.
	const home = document.baseURI;
	let base = home;
	const full = (address, from = base) => {
		try {
			const url = new URL(address, from);
			// The page's own address can begin with a name and a password. Browsers know them
			// by then, and refuse a request that has them in its address.
			if (url.origin == location.origin) url.username = url.password = "";
			return url.href;
		} catch {
			return address;
		}
	};
	//goweb:end

	// Only whole characters come in, and only whole ones go out, see loose.go in package emit.
	const text = (s) => (s.toWellFormed ? s.toWellFormed() : new TextDecoder("utf-8", { ignoreBOM: true }).decode(new TextEncoder().encode(s)));

	const find = (id) => {
		const e = document.getElementById(id);
		if (!e) throw Error("the page has no element " + id);
		return e;
	};

	const run = (job, name) => {
		if (stopped) return;
		queue.push([job, name]);
		if (running) return;
		running = true;
		while (queue.length && !stopped) {
			try {
				queue.shift()[0]();
			} catch (e) {
				stopped = true;
				//goweb:if throws
				e.say?.();
				// A deferred call can fail on the way of another mistake.
				for (let c = e; (c = c.cause); e.message += `, after: ${c.message}`) c.say?.();
				//goweb:end
				// Thrown once more, so that it counts as an error of the page and those who
				// collect such errors hear of it. Firefox names the script that made the error,
				// which can be another one, so package pages looks at this.
				document.goweb.error = e;
				setTimeout(() => {
					throw e;
				});
				if (!gone) document.getElementById("goweb-stopped")?.removeAttribute("hidden");
				//goweb:if work
				jobs.forEach((stop) => stop());
				//goweb:end
			}
		}
		running = false;
	};

	//goweb:if turns
	// The goroutines of the page ask for this when one that had to wait can go on.
	p.turn.go = () => run(() => step(null, "goroutines"));
	//goweb:end

	// step runs one function of the page and carries out what it asks for.
	const step = (f, name, x) => {
		//goweb:if turns
		p.turn(f, p.state, p.browser, x);
		//goweb:end
		//goweb:if !turns
		f(p.state, p.browser, x);
		//goweb:end
		const list = p.take();
		if (config.trace) dispatchEvent(new CustomEvent("goweb", { detail: [name, x, list, p.state] }));
		steps?.push([name, list]);
		//goweb:if push
		// What is carried out before the push can already make the page shorter.
		if (list.some((e) => e.Op == "push")) tops[spot] = wanted ?? scrollY;
		//goweb:end
		for (const e of list) {
			//goweb:if save forget cookie put post postform send
			// The document belongs to the next page by then.
			if (gone && !/^(save|forget|cookie|put|post|postform|send|fire)$/.test(e.Op)) continue;
			//goweb:end
			//goweb:if focus
			//goweb:if scroll
			// Firefox shows a text field once more, a moment after it has got the focus.
			e.how = { preventScroll: list.slice(list.indexOf(e)).some((x) => x.Op == "scroll" && x.On) };
			//goweb:end
			//goweb:end
			try {
				//goweb:if loose
				e.ID = text(e.ID);
				e.Name = text(e.Name);
				e.Text = text(e.Text);
				//goweb:end
				if (!effects[e.Op]) throw Error("no adapter for " + e.Op);
				// A number beyond 2^53 is a BigInt in translated code.
				e.Num = Number(e.Num);
				effects[e.Op](e);
			} catch (x) {
				// The function has already returned, so its line isn't in the message. Nobody
				// may write into the message of an error that comes from the browser.
				if (x instanceof Error) Object.defineProperty(x, "message", { value: `${x.message}. The action ${name} asked for this` });
				throw x;
			}
		}
		//goweb:if push
		settle();
		//goweb:end
	};

	//goweb:if fetch put post postform send stream upload listen read after frame cancel fire match measure visible copy work canvas.file canvas.measure device.locate device.follow device.allowed device.notify device.share device.pasted device.hear socket.open
	// known stops the page when page code names an action that doesn't exist.
	const known = (name) => {
		if (!actions.has(name)) throw Error("the page has no action " + name);
	};
	//goweb:end

	// fire runs an action, now or when its code has arrived. What an adapter tells
	// is ignored when the page has no action for it.
	const fire = (name, x) =>
		run(() => {
			const a = actions.get(name);
			if (!a) return;
			const event = Object.assign(p.event(), { Name: name, OK: true, Time: Date.now() }, x);
			//goweb:if late
			if (typeof a[1] == "string") return wait(a[1], event);
			//goweb:end
			step(a[1], name, event);
		}, name);

	//goweb:if native
	// The browser sends a form itself, as it does without page code. forms holds the
	// last form of each action, with the button that was pressed. A link that page
	// code answers stands there, too.
	const forms = new Map();
	let native = false;
	const submit = ([form, button]) => {
		native = true;
		form.requestSubmit(button?.form == form ? button : null);
		native = false;
	};
	//goweb:end

	//goweb:if late work
	// status asks the server about a file that didn't come. The browser doesn't say whether
	// the server is there and still has it. Some servers send their first page for a file that
	// they don't have. And with a route for GET alone, some say that a file is missing when
	// they are asked with HEAD.
	const status = (address) =>
		new Promise((yes) => {
			setTimeout(yes, 3000, 0);
			fetch(full(address, home), { cache: "no-store" }).then((r) => yes(/html/.test(r.headers.get("content-type")) && r.ok ? 404 : r.status), () => yes(0));
		});
	//goweb:end

	//goweb:if late
	const loading = (f, x) => p.loading && step(p.loading, "loading", { Feature: f.name, Slow: f.slow, Failed: false, Gone: false, Reason: "", ...x });

	// wait runs an action of a feature once its code is here.
	const wait = (name, event) => {
		const f = features.get(name) || features.set(name, { name, waiting: [], tries: 0, slow: false }).get(name);
		if (f.actions) return step(f.actions[event.Name], event.Name, event);
		f.waiting.push(event);
		loading(f);
		if (!f.busy) load(f);
	};

	// load downloads the code of a feature. A script element does that, because every
	// browser checks its digest, and import gives the same module then. One that
	// failed keeps failing under the same address in some browsers, and some keep a
	// wrong answer until the next visit, so another attempt uses a new address.
	// Nothing is repeated without an event.
	const load = async (f) => {
		const [address, integrity] = config.modules[f.name];
		const url = new URL(full(address, home));
		if (f.tries++) url.searchParams.set("retry", Date.now());
		const script = document.createElement("script");
		f.busy = true;
		const slow = setTimeout(() => {
			f.slow = true;
			run(() => f.waiting.length && loading(f));
		}, 4000);
		const limit = Error("no reply in time");
		let timer;
		const after = (ms) => new Promise((_, no) => (timer = setTimeout(no, ms, limit)));
		const late = after(20000);
		let tell;
		try {
			const checked = new Promise((yes, no) => {
				const nonce = document.getElementById("goweb-code")?.nonce || "";
				Object.assign(script, { type: "module", integrity, nonce, src: policy ? policy.createScriptURL(url) : url, fetchPriority: "high", onload: yes });
				script.onerror = () => no(Error("the download failed"));
				document.head.append(script);
			});
			await Promise.race([checked, late]);
			const module = (await Promise.race([import(url), late])).default(p.shared);
			add(module.adapters);
			f.actions = module.actions;
			tell = () => {
				for (const x of f.waiting.splice(0)) fire(x.Name, x);
			};
		} catch (e) {
			const got = e == limit ? 0 : await status(address);
			tell = () => {
				const waiting = f.waiting.splice(0);
				if (!waiting.length) return;
				//goweb:if native
				const form = waiting.map((x) => forms.get(x.Name)).find((x) => x?.[0].requestSubmit);
				if (form && got) return submit(form);
				//goweb:end
				loading(f, { Failed: true, Gone: got == 404 || got == 410, Reason: e.message });
			};
		}
		clearTimeout(slow);
		clearTimeout(timer);
		script.remove();
		// Before the page hears of it, because Loading can ask for the code once more.
		f.busy = f.slow = false;
		run(tell);
	};
	//goweb:end

	//goweb:if fetch put post postform send stream upload after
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

	//goweb:if fetch put post postform send stream upload listen read after frame cancel match visible copy work canvas.file canvas.measure device.locate device.follow device.allowed device.notify device.share device.pasted device.hear socket.open
	// hold remembers how to stop something that will fire an action later. The
	// function it returns says whether that is still wanted, once.
	const hold = (name, stop) => {
		known(name);
		const set = pending.get(name) || pending.set(name, new Set()).get(name);
		set.add(stop);
		return () => set.delete(stop);
	};
	//goweb:if listen visible
	// same finds what waits already for this action and the same place.
	const same = (name, from) => [...(pending.get(name) || [])].find((x) => x.from == from);
	//goweb:end

	const drop = (name) => {
		const set = pending.get(name) || [];
		pending.delete(name);
		for (const stop of set) {
			set.delete(stop);
			stop();
		}
		for (let i = queue.length; i--; ) if (queue[i][1] == name) queue.splice(i, 1);
		//goweb:if late
		for (const f of features.values()) f.waiting = f.waiting.filter((x) => x.Name != name);
		//goweb:end
	};
	//goweb:end

	//goweb:if work
	// As many jobs run at once as the computer has processors, without the one that the page
	// needs to answer clicks. The others wait in line.
	let free = Math.max(1, (navigator.hardwareConcurrency || 2) - 1);
	const line = [];
	// jobs has how to end those that run or wait, and programs the code of each job.
	const jobs = new Set();
	const programs = {};
	// program downloads the code of a job. A worker has no digest to check, so this asks for
	// the file first, and the browser keeps it. When it doesn't come and the server has it,
	// this asks once more. After that, the next job tries again, see load.
	const program = (name) => {
		const [address, integrity] = config.modules[":job/" + name] || [];
		if (!address) throw Error("the page has no job " + name);
		const it = (programs[name] = programs[name] || { url: new URL(full(address, home)) });
		const late = "no reply in time";
		const ask = (again) =>
			new Promise((yes, no) => {
				setTimeout(no, 20000, late);
				fetch(it.url, { integrity }).then((r) => r.text()).then(yes, no);
			}).catch(async (x) => {
				const got = x == late ? 0 : await status(address);
				it.url.searchParams.set("retry", Date.now());
				if (again && got == 200) return ask();
				it.code = undefined;
				throw { Status: got < 400 ? 0 : got, Body: x == late ? late : "the download failed" };
			});
		if (!it.code) {
			it.code = ask(true);
			it.code.catch(() => {});
		}
		return it;
	};
	//goweb:end

	//goweb:if event:Address event:HTML listen
	// near takes the name of this website out of an address.
	const near = (address) => (address.startsWith(location.origin + "/") ? address.slice(location.origin.length) : address);
	//goweb:end

	//goweb:if start:Address event:Address
	//goweb:if start:Address on:popstate on:hashchange links
	// A name and a password can stand in front of the name of the website.
	const path = ({ pathname, search, hash }) => pathname + search + hash;
	//goweb:end
	//goweb:end

	//goweb:if push replace
	// wish is an address that the page should have, and whether Back leads to the one
	// before. A browser refuses it when a page has changed its address some 100 times
	// within seconds, and most of them do that silently. So this looks whether it is
	// there, tries again after a second, and only keeps the newest one.
	let wish;
	// spot is the number of the entry in the browser's history. It stands in the state
	// of that entry, behind the name of the page, see start.js. What Turbo and HTMX have
	// there goes along, so that they know the entry for one of theirs.
	let spot = history.state?.goweb?.[1] || Math.random();
	const change = () => {
		if (!wish || gone) return;
		const [to, push] = wish;
		const { pathname } = location;
		const state = (n) => ({ ...history.state, goweb: [document.goweb.page, n, Math.random()] });
		const next = state(push ? Math.random() : spot);
		try {
			if (push && !history.state?.goweb) history.replaceState(state(spot), "");
			history[push ? "pushState" : "replaceState"](next, "", to);
		} catch {
			// Safari says it aloud.
		}
		if (history.state?.goweb?.[2] != next.goweb[2]) return setTimeout(change, 1000);
		wish = undefined;
		base = document.baseURI;
		document.goweb.moved();
		//goweb:if push
		if (!push) return;
		spot = next.goweb[1];
		wanted = undefined;
		if (location.pathname != pathname) scrollTo({ top: 0, behavior: "instant" });
		//goweb:end
	};
	const move = (e) => {
		let to;
		try {
			to = new URL(e.Name, /^([?#]|$)/.test(e.Name) ? location.href : base);
		} catch {
			// This isn't an address.
			return;
		}
		if (to.origin != location.origin) return;
		// Without anything behind them, the signs would stay.
		if (!to.search) to.search = "";
		if (!to.hash) to.hash = "";
		const waits = wish;
		wish = to.href != location.href && [to.href, e.Op == "push" || waits?.[1]];
		if (!waits) change();
	};
	attach(window, "popstate", ({ state }) => {
		wish = undefined;
		if (state?.turbo || state?.htmx) return;
		// Then nobody else shows what belongs to this address.
		if (stopped && state?.goweb) return location.reload();
		base = document.baseURI;
		//goweb:if push
		spot = state?.goweb?.[1] || Math.random();
		wanted = tops[spot];
		//goweb:end
	}, true);
	//goweb:end

	//goweb:if push
	// After Back, a browser scrolls to where somebody was, but not if the page only gets
	// long enough later, such as with the answer to a request. tops has the places by the
	// number of the entry, and wanted is the one to which this still has to scroll. asked
	// counts the requests without an answer: what they bring can stand above that place,
	// and then a browser moves along with what it shows.
	const tops = {};
	let wanted;
	let asked = 0;
	const settle = () => {
		const { scrollHeight, clientHeight } = document.scrollingElement || document.documentElement;
		if (!(wanted <= scrollHeight - clientHeight)) return;
		scrollTo({ top: wanted, behavior: "instant" });
		if (!asked) wanted = undefined;
	};
	attach(window, "scroll", () => wanted ?? (tops[spot] = scrollY));
	for (const on of ["wheel", "touchstart", "mousedown", "keydown"]) attach(window, on, () => (wanted = undefined), true);
	const longer = new ResizeObserver(settle);
	longer.observe(document.documentElement);
	end.signal.addEventListener("abort", () => longer.disconnect());
	//goweb:end

	//goweb:if upload
	// carry is fetch for what takes a while. Only the older way to ask a server tells how much
	// has gone out.
	const carry = (gone) => (address, { method, headers, body, credentials, signal }) =>
		new Promise((done, fail) => {
			const x = new XMLHttpRequest();
			let last;
			x.open(method, address);
			new Headers(headers).forEach((value, name) => x.setRequestHeader(name, value));
			x.withCredentials = credentials == "include";
			x.responseType = "blob";
			x.upload.onprogress = ({ loaded, total }) => {
				const now = `${Math.floor((100 * loaded) / (total || loaded || 1))}`;
				if (now != last) gone((last = now));
			};
			x.onerror = x.onabort = () => fail(Error("the server didn't get it, or didn't answer"));
			x.onload = () => {
				const { status, response, responseURL: value } = x;
				const headers = x.getAllResponseHeaders().split("\r\n").filter(Boolean).map((line) => line.split(/: ?(.*)/, 2));
				done(Object.defineProperty(new Response([204, 205, 304].includes(status) ? null : response, { status, headers }), "url", { value }));
			};
			signal.addEventListener("abort", () => x.abort());
			x.send(body);
		});
	//goweb:end

	//goweb:if fetch put post postform send stream upload
	const request = (e, init, done, address = full(e.Name)) => {
		const abort = new AbortController();
		const wanted = hold(e.ID, () => abort.abort());
		let slow = false;
		const expire = () => {
			slow = true;
			abort.abort();
		};
		let stop = later(expire, e.Num);
		//goweb:if stream
		// Nobody reads on when the next page is in this document.
		if (e.Op == "stream") end.signal.addEventListener("abort", () => abort.abort());
		//goweb:end
		//goweb:if push
		asked++;
		//goweb:end
		const reply = (x) => {
			stop();
			//goweb:if push
			asked--;
			//goweb:end
			done?.();
			if (wanted()) fire(e.ID, { ID: e.Name, ...x });
		};
		let ask = fetch;
		//goweb:if upload
		if (e.Op == "upload") ask = carry((Value) => {
			if (abort.signal.aborted) return;
			stop();
			stop = later(expire, e.Num);
			fire(e.ID, { ID: e.Name, Value, Part: true });
		});
		//goweb:end
		ask(address, { ...init, signal: abort.signal })
			.then(async (r) => {
				// When the connection breaks, Firefox 79 can make up a number, such as 0 or 58560.
				if (r.status < 200 || r.status > 999) throw Error("no reply");
				const x = { OK: r.ok, Status: r.status };
				//goweb:if event:Header
				// A map of Go is a Map here.
				x.Header = new Map(r.headers);
				//goweb:end
				//goweb:if event:Address
				x.Address = near(r.url);
				//goweb:end
				//goweb:if event:HTML
				// The address of a file that somebody chose begins with blob:.
				x.HTML = near(r.url) != r.url && /^text\/html\b/i.test(r.headers.get("content-type"));
				//goweb:end
				//goweb:if stream
				if (e.Op == "stream" && r.ok) {
					let Body = "";
					await parts(e, r, (s) => {
						stop();
						stop = later(expire, e.Num);
						Body += s;
						if (s && !abort.signal.aborted) fire(e.ID, { ID: e.Name, ...x, Body, Part: true });
					});
					x.Body = Body;
				} else
				//goweb:end
				x.Body = text(await r.text());
				reply(x);
			})
			.catch((x) => reply({ OK: false, Body: slow ? "no reply in time" : x.message }));
	};
	//goweb:end

	//goweb:if stream listen
	// parts reads a reply while it comes. It takes the letters that are complete, and ends
	// when the reply does. The file that names usual mistakes looks at what comes.
	const parts = async (e, r, take) => {
		const tell = (Text, On) => steps?.push([e.ID, [{ Op: e.Op + " part", ID: e.ID, Name: e.Name, Text, On }]]);
		const decoder = new TextDecoder();
		const reader = r.body?.getReader();
		tell("");
		for (let part; reader && !(part = await reader.read()).done; ) {
			const s = decoder.decode(part.value, { stream: true });
			tell(s);
			take(s);
		}
		tell("", true);
		take(decoder.decode());
	};
	//goweb:end

	//goweb:if listen
	// news reads the events of a server out of a text that comes in pieces, as in
	// https://html.spec.whatwg.org/multipage/server-sent-events.html. found gets the lines
	// of each one, by the name in front of the colon.
	const news = (found) => {
		let rest = "";
		let cut = false;
		let block = {};
		return (s) => {
			// The two signs at the end of a line can come one after the other.
			if (cut && s[0] == "\n") s = s.slice(1);
			cut = s.endsWith("\r");
			const lines = s.split(/\r\n?|\n/);
			lines[0] = rest + lines[0];
			rest = lines.pop();
			for (const line of lines) {
				const [, name, value] = /^([^:]*):? ?([^]*)$/.exec(line);
				if (!line) {
					found(block);
					block = {};
				} else block[name] = name == "data" && "data" in block ? block.data + "\n" + value : value;
			}
		};
	};
	//goweb:end

	//goweb:if put post postform send stream upload
	// A request with keepalive goes on when the page is closed. Browsers allow that
	// for 64 KB at a time, all requests together, and refuse what is more. A reply that
	// comes in parts is for somebody who reads it, so its server hears when they leave.
	let kept = 0;
	const send = (e, init, size = new Blob([String(init.body)]).size + 1000) => {
		//goweb:if stream
		if (e.Op == "stream") return request(e, init);
		//goweb:end
		//goweb:if upload
		if (e.Op == "upload") return request(e, init);
		//goweb:end
		const keepalive = kept + size < 65000;
		if (keepalive) kept += size;
		request(e, { ...init, keepalive }, () => keepalive && (kept -= size));
	};
	//goweb:end

	//goweb:if put post
	const json = (e, method) => send(e, { method, body: e.Text, headers: { "Content-Type": "application/json" } });
	//goweb:end

	//goweb:if postform send stream upload
	// encoded writes the fields of a web.Form as the browser would.
	const encoded = (form) => new URLSearchParams(Object.entries(form || {}).flatMap(([name, list]) => (list || []).map((x) => [name, x])));
	//goweb:end

	//goweb:if event:Files read
	// Page code only gets an address for each file. A file keeps the first one.
	const files = new Map();
	const file = (address) => {
		if (files.has(address)) return files.get(address);
		throw Error("the page doesn't have this file any more");
	};
	//goweb:end

	//goweb:if event:Files
	const addresses = new WeakMap();
	const describe = (list, Field) =>
		[...list].map((f) => {
			const Address = addresses.get(f) || URL.createObjectURL(f);
			addresses.set(f, Address);
			files.set(Address, f);
			return { Field: text(Field || "file"), Name: text(f.webkitRelativePath || f.name), Type: f.type, Size: f.size, Time: f.lastModified, Address };
		});
	// An old page in this document must not keep them.
	end.signal.addEventListener("abort", () => files.forEach((_, address) => URL.revokeObjectURL(address)));
	//goweb:end

	//goweb:if form
	// Browsers before 2023 leave out the button that was pressed, and Firefox before
	// 2021 gives a text for a field without a file.
	const probe = document.createElement("form");
	probe.appendChild(document.createElement("button")).name = "a";
	Object.assign(probe.appendChild(document.createElement("input")), { type: "file", name: "b" });
	const example = new FormData(probe, probe.firstChild);
	const complete = example.has("a");
	const wrong = example.get("b") === "" ? "input[type=file]" : "none";

	// fields reads a form the way the browser would send it, without files.
	const fields = (form, button) => {
		const Fields = Object.create(null);
		const lines = (s) => text(s).replace(/\r\n?|\n/g, "\r\n");
		// There, a hidden field takes the place of the button.
		const field = document.createElement("input");
		if (!complete && button?.name && button.type != "image") {
			for (const [name, value] of [["type", "hidden"], ["name", button.name], ["value", button.value], ["form", button.getAttribute("form")]]) if (value != null) field.setAttribute(name, value);
			button.before(field);
		}
		const data = new FormData(form, button);
		field.parentNode?.removeChild(field);
		const empty = [...document.querySelectorAll(wrong)].filter((x) => x.form == form).map((x) => x.name);
		for (const [name, value] of data) {
			if (typeof value == "string" && (value || !empty.includes(name))) (Fields[lines(name)] ||= []).push(lines(value));
		}
		const list = (name) => JSON.stringify(name) + ":[" + Fields[name].map((x) => JSON.stringify(x)) + "]";
		return `{"Fields":{${Object.keys(Fields).map(list)}}}`;
	};
	//goweb:end

	//goweb:if html move copy
	// keeping changes a part of the page. The focus stays in its field, or goes to the new
	// one with the same id.
	const keeping = (change) => {
		const had = document.activeElement;
		const { selectionStart: from, selectionEnd: to } = had || {};
		change();
		const now = had?.isConnected ? had : document.getElementById(had?.getAttribute("id"));
		if (!now) return;
		if (now != document.activeElement) {
			now.focus({ preventScroll: true });
			// Safari scrolls to it all the same, unless it knows already where that is.
			now.getBoundingClientRect();
		}
		// If nothing has moved the cursor, a letter that takes several keys stays unfinished.
		if (from == null || now.selectionStart == null || (now.selectionStart == from && now.selectionEnd == to)) return;
		now.setSelectionRange(from, to);
	};
	//goweb:end

	const effects = {
		// The same text again would make screen readers repeat it.
		text: (e) => {
			const x = find(e.ID);
			if (x.textContent != e.Text || x.firstElementChild) x.textContent = e.Text;
		},
		//goweb:if value
		value: (e) => {
			const x = find(e.ID);
			if (!("value" in x)) throw Error(`the element ${e.ID} has no value`);
			// A field for numbers says "" while a number isn't complete. Whoever is typing
			// it can go on, and otherwise the field is emptied.
			if (x.value == e.Text && !(x.validity?.badInput && x != document.activeElement)) return;
			const { value, selectionStart, selectionEnd } = x;
			x.value = e.Text;
			if (selectionStart == null || x != document.activeElement) return;
			// The browser moves the cursor to the end. It belongs before the same letters
			// as before, or else at the same place.
			const place = (at) => (x.value.endsWith(value.slice(at)) ? x.value.length - value.length + at : at);
			x.setSelectionRange(place(selectionStart), place(selectionEnd));
		},
		//goweb:end
		//goweb:if attr
		attr: (e) => {
			const x = find(e.ID);
			const name = e.Name.toLowerCase();
			if (name == "srcdoc" || (name.startsWith("on") && name in x)) throw Error(`page code can't set ${e.Name}, because that holds code`);
			// An address can come from a visitor, so it must not hold code, either.
			const code = /^(href|src|action|formaction|data|xlink:href)$/.test(name) && /^javascript:/i.test(e.Text.replace(/[\0- ]/g, ""));
			if (!e.On) x.removeAttribute(e.Name);
			// A page can have rules (Content-Security-Policy) that refuse this attribute.
			else if (name == "style" && x.style) x.style.cssText = e.Text;
			else x.setAttribute(e.Name, code ? "about:invalid" : e.Text);
			// As attributes, these only say how something starts. They no longer show once
			// someone has used it.
			if (/^(checked|selected|muted)$/.test(name) && name in x) x[name] = e.On;
			if (name == "value" && x.localName == "input" && x.type != "file") x.value = e.Text;
		},
		//goweb:end
		//goweb:if show
		// Parts of a picture (SVG) can't be hidden like other elements.
		show: (e) => {
			const x = find(e.ID);
			if ("hidden" in x) x.hidden = !e.On;
			else x.style.display = e.On ? "" : "none";
		},
		//goweb:end
		//goweb:if enable
		enable: (e) => {
			const x = find(e.ID);
			if (!("disabled" in x)) throw Error(`the element ${e.ID} can't be switched off`);
			x.disabled = !e.On;
		},
		//goweb:end
		//goweb:if focus
		focus: (e) => {
			const x = find(e.ID);
			x.focus(e.how);
			// Text such as a heading has to be told that it can have the focus. A link without an
			// address and a film without controls need that, too, although their tabIndex is 0.
			const plain = !x.hasAttribute("tabindex") && x.matches("a:not([href]), audio:not([controls]), video:not([controls])");
			if (x == document.activeElement || (x.tabIndex >= 0 && !plain)) return;
			x.tabIndex = -1;
			x.focus(e.how);
		},
		//goweb:end
		//goweb:if add empty
		add: (e) => {
			const to = find(e.ID);
			if (/^script$/i.test(e.Name)) throw Error("page code can't add a script");
			if (e.Text && document.getElementById(e.Text)) throw Error("the page already has an element " + e.Text);
			// Pictures (SVG) and formulas (MathML) have elements of their own.
			const w3 = "http://www.w3.org/";
			let space = to.localName == "foreignObject" ? w3 + "1999/xhtml" : to.namespaceURI;
			if (e.Name == "svg") space = w3 + "2000/svg";
			if (e.Name == "math") space = w3 + "1998/Math/MathML";
			const x = space.endsWith("xhtml") ? document.createElement(e.Name) : document.createElementNS(space, e.Name);
			if (e.Text) x.id = e.Text;
			to.append(x);
		},
		empty: (e) => (find(e.ID).textContent = ""),
		//goweb:end
		//goweb:if dialog
		dialog: (e) => {
			const x = find(e.ID);
			if (x.localName != "dialog") throw Error(`the element ${e.ID} is no <dialog>`);
			if (!e.On) return x.open && (x.close ? x.close() : x.removeAttribute("open"));
			// One that stands in the page already, or that this browser can't put in front.
			if (!x.showModal) x.setAttribute("open", "");
			else if (!x.open) {
				const before = document.activeElement;
				x.showModal();
				// Chrome 86 doesn't give the focus back.
				x.addEventListener("close", () => (x.contains(document.activeElement) || document.activeElement == document.body) && before?.focus?.(), { once: true });
			}
		},
		//goweb:end
		//goweb:if select
		select: (e) => {
			const x = find(e.ID);
			x.focus();
			if (x.select) x.select();
			else getSelection().selectAllChildren(x);
		},
		//goweb:end
		//goweb:if insert
		insert: (e) => {
			const x = find(e.ID);
			if (!("value" in x)) throw Error(`the element ${e.ID} has no value`);
			// A field for a mail address doesn't say where the cursor is.
			if (x.selectionStart == null) x.value += e.Text;
			else x.setRangeText(e.Text, x.selectionStart, x.selectionEnd, "end");
		},
		//goweb:end
		//goweb:if problem
		problem: (e) => {
			const x = find(e.ID);
			if (!x.setCustomValidity) throw Error(`the element ${e.ID} is no field`);
			x.setCustomValidity(e.Text);
			if (e.Text) x.reportValidity();
		},
		//goweb:end
		//goweb:if remove
		remove: (e) => find(e.ID).remove(),
		//goweb:end
		//goweb:if move
		move: (e) => {
			const x = find(e.ID);
			const before = e.Name ? find(e.Name) : null;
			const to = (before || x).parentNode;
			keeping(() => (to.moveBefore || to.insertBefore).call(to, x, before));
		},
		//goweb:end
		//goweb:if html
		// Nobody knows who wrote a text that this website doesn't call HTML.
		html: (e) => {
			const x = find(e.ID);
			const place = [, "beforeend", "afterbegin"][e.Num];
			const what = e.On && policy ? policy.createHTML(e.Text) : e.Text;
			keeping(() => {
				if (place) x[e.On ? "insertAdjacentHTML" : "insertAdjacentText"](place, what);
				else x[e.On ? "innerHTML" : "textContent"] = what;
			});
		},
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
		put: (e) => json(e, "PUT"),
		//goweb:end
		//goweb:if post
		post: (e) => json(e, "POST"),
		//goweb:end
		//goweb:if postform
		postform: (e) => send(e, { method: "POST", body: encoded(JSON.parse(e.Text)), headers: {} }),
		//goweb:end
		//goweb:if send stream upload
		// Nothing that a visitor wrote may stop the page here, so what the browser
		// refuses is a request without a reply.
		send: (e) => {
			known(e.ID);
			try {
				const { Method, Header, Body, Form, Files, BodyFile, Cookies } = JSON.parse(e.Text);
				const fields = encoded(Form);
				const headers = new Headers(Header || {});
				let body = Body || undefined;
				let size;
				if (body && !headers.has("Content-Type")) headers.set("Content-Type", "application/json");
				if (Form) body = fields;
				//goweb:if event:Files
				if (Files) {
					body = new FormData();
					fields.forEach((value, name) => body.append(name, value));
					for (const { Field, Name, Address } of Files) body.append(Field, file(Address), Name);
				}
				if (BodyFile.Address) body = file(BodyFile.Address);
				if (Files || BodyFile.Address) size = 1e9;
				// Only the browser knows what stands between the parts.
				if (Files) headers.delete("Content-Type");
				//goweb:end
				// The browser only does this for a few methods, and servers want capital letters.
				const method = (Method || (body ? "POST" : "GET")).toUpperCase();
				const init = { method, headers, body, credentials: Cookies ? "include" : "same-origin" };
				if (!/^(GET|HEAD)$/.test(method)) return send(e, init, size);
				let [address] = full(e.Name).split("#");
				if (Form) {
					init.body = undefined;
					if (`${fields}`) address += (address.includes("?") ? "&" : "?") + fields;
				}
				request(e, init, undefined, address);
			} catch (x) {
				fire(e.ID, { ID: e.Name, OK: false, Body: x.message });
			}
		},
		//goweb:end
		//goweb:if stream
		stream: (e) => effects.send(e),
		//goweb:end
		//goweb:if upload
		upload: (e) => effects.send(e),
		//goweb:end
		//goweb:if listen
		// Browsers have an EventSource for this. It gives up as soon as a server says 503,
		// can't say why, and may not notice for minutes that nobody is there any more.
		listen: (e) => {
			const address = full(e.Name);
			if (same(e.ID, address)) return;
			// open is there as long as there is a connection, or one is on its way.
			let open;
			let timer;
			// retry is how long the server wants it to wait before it asks again, and fails counts
			// the times that this didn't work. told is the status that page code knows of then.
			let retry = 1000;
			let fails = 0;
			let told;
			let last = "";
			// Many service workers keep every answer, also this one, and give it out again when the
			// server has ended it. again makes another address out of this one, which they don't know.
			let again = "";
			// Some servers send a line now and then only to say that they are still there. beat is
			// the longest time between two of them.
			let beat;
			let heard;
			let tick = Date.now();
			const close = () => {
				clearTimeout(timer);
				open?.abort();
				open = undefined;
			};
			const connect = async () => {
				if (stopped) return stop();
				close();
				tick = Date.now();
				beat = 0;
				const { signal } = (open = new AbortController());
				let failed = { Status: 0 };
				let beats = 0;
				let said;
				try {
					const headers = { Accept: "text/event-stream" };
					// Another website would have to allow this header first.
					if (last && near(address) != address) headers["Last-Event-ID"] = unescape(encodeURIComponent(last));
					const r = await fetch(address + again, { headers, cache: "no-store", signal });
					if (r.status == 204) {
						steps?.push([e.ID, []]);
						return stop();
					}
					const x = { Status: r.status };
					//goweb:if event:Header
					x.Header = new Map(r.headers);
					//goweb:end
					//goweb:if event:Address
					x.Address = near(r.url);
					//goweb:end
					failed = x;
					if (!r.ok) throw Error(text(await r.text()));
					const type = r.headers.get("content-type");
					if (!/^text\/event-stream\b/i.test(type)) throw Error("these are no events, because Content-Type is " + type);
					if (navigator.serviceWorker?.controller) {
						const first = !again;
						again = (address.includes("?") ? "&" : "?") + "retry=" + Date.now();
						// This one is from an earlier visit.
						if (first && Math.abs(Date.now() - new Date(r.headers.get("date") || NaN)) > 60000) return connect();
					}
					failed = told = undefined;
					fails = 0;
					const take = news((block) => {
						const { data, event = "", id } = block;
						if (id != null && !id.includes("\0")) last = id;
						if (/^\d+$/.test(block.retry)) retry = Math.min(block.retry, 1e9);
						if (data == null) {
							if (!("" in block)) return;
							if (++beats > 2) beat = Math.max(beat, heard - said);
							said = heard;
							return;
						}
						//goweb:if event:HTML
						x.HTML = near(r.url) != r.url && /html$/.test(event);
						//goweb:end
						if (!signal.aborted) fire(e.ID, { ID: e.Name, ...x, Value: event, Body: data });
					});
					await parts(e, r, (s) => {
						heard = Date.now();
						if (stopped) return stop();
						take(s);
					});
				} catch (why) {
					if (failed) failed.Body = why.message;
				}
				if (signal.aborted) return;
				open = undefined;
				// All pages lose their connections at once when a server starts anew.
				timer = setTimeout(connect, Math.max(retry, fails && Math.min(1000 * 2 ** fails, 30000)) * (0.5 + Math.random()));
				if (!failed) return;
				fails++;
				if (told === failed.Status) return;
				told = failed.Status;
				fire(e.ID, { ID: e.Name, OK: false, ...failed });
			};
			const seen = () => e.On || !document.hidden;
			const look = () => (seen() ? open || connect() : close());
			const anew = () => seen() && connect();
			const hears = Object.entries({ visibilitychange: look, pagehide: close, pageshow: look, online: anew });
			const stop = () => {
				wanted();
				close();
				clearInterval(check);
				for (const [on, f] of hears) removeEventListener(on, f);
			};
			stop.from = address;
			const wanted = hold(e.ID, stop);
			for (const [on, f] of hears) addEventListener(on, f);
			const check = setInterval(() => {
				const now = Date.now();
				// The computer has slept, or the server is silent for too long.
				if (now - tick > 120000 || (beat && open && now - heard > 3 * beat + 5000)) anew();
				tick = now;
			}, 5000);
			end.signal.addEventListener("abort", stop);
			look();
		},
		//goweb:end
		//goweb:if read
		read: (e) => {
			const wanted = hold(e.ID, () => {});
			const reply = (x) => wanted() && fire(e.ID, { ID: e.Name, ...x });
			// Whoever changes a file after choosing it makes it unreadable.
			Promise.resolve()
				.then(() => file(e.Name).text())
				.then((s) => reply({ Body: text(s) }), (x) => reply({ OK: false, Body: x.message }));
		},
		//goweb:end
		//goweb:if open
		open: (e) => {
			let to;
			try {
				to = new URL(full(e.Name));
			} catch {
				// This isn't an address.
				return;
			}
			// It can come from a visitor, so it must not hold code, nor lead to a file.
			if (/^https?:$/.test(to.protocol) && (e.On || to.origin == location.origin)) location.assign(to);
		},
		//goweb:end
		//goweb:if push replace
		push: move,
		replace: move,
		//goweb:end
		//goweb:if back
		back: () => history.back(),
		//goweb:end
		//goweb:if scroll
		scroll: (e) => {
			//goweb:if push
			wanted = undefined;
			//goweb:end
			if (e.ID) find(e.ID).scrollIntoView({ block: e.On ? "start" : "nearest" });
			else scrollTo(0, 0);
		},
		//goweb:end
		//goweb:if cookie
		cookie: (e) => {
			const cookie = e.Name + "=" + e.Text.replace(/[^!#$&-+\--:<-[\]-~]/gu, encodeURIComponent);
			const days = e.Num;
			try {
				// A browser would keep something else then, and Go wouldn't read it.
				if (!/^[!#-'*+\-.^-z|~\d]+$/i.test(e.Name)) throw Error(`a cookie can't be called "${e.Name}"`);
				document.cookie = cookie + "; path=/; SameSite=Lax" + (days ? "; max-age=" + Math.max(days, 0) * 86400 : "") + (location.protocol == "https:" ? "; Secure" : "");
				if (days < 0 || document.cookie.split("; ").includes(cookie)) return;
				throw Error("the browser refused the cookie " + e.Name);
			} catch (x) {
				fire("saved", { OK: false, Body: x.message });
			}
		},
		//goweb:end
		//goweb:if visible
		visible: (e) => {
			const from = e.On + e.Name;
			// The element can be another one with the same id by now.
			same(e.ID, from)?.();
			const watch = new IntersectionObserver((list) => {
				if (list.pop().isIntersecting != e.On || !wanted()) return;
				watch.disconnect();
				fire(e.ID, { ID: e.Name });
			});
			const stop = () => {
				wanted();
				watch.disconnect();
			};
			stop.from = from;
			const wanted = hold(e.ID, stop);
			watch.observe(find(e.Name));
		},
		//goweb:end
		//goweb:if copy
		copy: (e) => {
			const wanted = hold(e.ID, () => {});
			const reply = (x) => wanted() && fire(e.ID, x);
			let done;
			const put = (c) => {
				c.preventDefault();
				c.stopImmediatePropagation();
				c.clipboardData.setData("text/plain", e.Text);
				done = true;
			};
			// Without HTTPS, and in some apps that show websites, only the old way works.
			const old = () => {
				addEventListener("copy", put, true);
				document.execCommand("copy");
				// WebKit does nothing as long as nothing is selected.
				if (!done) keeping(() => {
					const all = getSelection();
					const before = all.rangeCount && all.getRangeAt(0);
					const x = document.createElement("span");
					x.textContent = "x";
					x.style.cssText = "-webkit-user-select: text; user-select: text";
					(document.querySelector("dialog[open]") || document.body).append(x);
					all.selectAllChildren(x);
					document.execCommand("copy");
					x.remove();
					all.removeAllRanges();
					if (before) all.addRange(before);
				});
				removeEventListener("copy", put, true);
				if (!done) throw Error("the browser refused to copy");
			};
			new Promise((yes) => yes(navigator.clipboard.writeText(e.Text))).catch(old).then(() => reply({}), (x) => reply({ OK: false, Body: x.message }));
		},
		//goweb:end
		//goweb:if work
		work: (e) => {
			const { ID, Name } = e;
			const abort = new AbortController();
			const { signal } = abort;
			const stop = () => abort.abort();
			const wanted = hold(ID, stop);
			program(Name);
			end.signal.addEventListener("abort", stop, { signal });
			jobs.add(stop);
			// start runs the program from an address, and gives what the job says last. It fails if
			// the browser doesn't start it.
			const start = (address, url) =>
				new Promise((yes, no) => {
					if (signal.aborted) return no();
					const worker = new Worker(policy ? policy.createScriptURL(address) : address, { name: Name });
					signal.addEventListener("abort", () => no(worker.terminate()));
					let up = false;
					setTimeout(() => up || no(worker.terminate()), 20000);
					worker.onerror = (x) => {
						x.preventDefault();
						up ? yes(["panic", x.message]) : no();
					};
					worker.onmessage = ({ data: [what, Body, stack] }) => {
						if (what == "up") {
							up = true;
							worker.postMessage(e.Text);
						} else if (what != "part") yes([what, Body, stack?.split(address).join(url)]);
						else if (!signal.aborted) fire(ID, { ID: Name, Status: 200, Body, Part: true });
					};
				});
			const work = async () => {
				let x;
				let panic;
				try {
					const { url, code } = program(Name);
					const text = await code;
					// Browsers only start a file of this website, and not always one with rules of its own.
					// A copy works, too, unless the rules of the page forbid it.
					const copy = () => {
						const address = URL.createObjectURL(new Blob([text], { type: "text/javascript" }));
						return start(address, url).finally(() => URL.revokeObjectURL(address));
					};
					const [what, Body, stack] = url.origin == origin ? await start(url, url).catch(copy) : await copy();
					if (what == "panic") panic = Object.assign(Error(Body), stack && { stack });
					x = { OK: what == "done", Status: 200, Body };
				} catch (why) {
					x = { OK: false, Status: 0, Body: "the browser didn't start the job", ...why };
				}
				stop();
				jobs.delete(stop);
				if (line.length) line.shift()();
				else free++;
				if (!wanted()) return;
				if (!panic) return fire(ID, { ID: Name, ...x });
				run(() => {
					throw panic;
				});
			};
			if (free > 0) {
				free--;
				work();
			} else line.push(work);
		},
		//goweb:end
		//goweb:if cancel
		cancel: (e) => {
			known(e.ID);
			drop(e.ID);
		},
		//goweb:end
		//goweb:if after
		after: (e) => {
			// The timer starts only if the page has the action.
			let stop;
			const wanted = hold(e.ID, () => stop());
			stop = later(() => wanted() && fire(e.ID, {}), e.Num);
		},
		//goweb:end
		//goweb:if frame
		frame: (e) => {
			let id;
			const wanted = hold(e.ID, () => cancelAnimationFrame(id));
			const next = () => {
				id = requestAnimationFrame((ms) => {
					// A browser's own clock can stand still while the computer sleeps.
					const now = Date.now();
					const from = now - performance.now();
					if (!(Math.abs(from - started) < 100)) started = from;
					// Firefox makes both clocks less exact, and no picture belongs to the future.
					const Time = Math.min(Math.round(started + ms), now);
					// In Chrome, the first two pictures of a page can have the same time. Page code
					// may divide by what has passed since the last one.
					if (Time == pictures[e.ID]) return next();
					if (!wanted()) return;
					pictures[e.ID] = Time;
					fire(e.ID, { Time });
				});
			};
			next();
		},
		//goweb:end
		//goweb:if fire
		fire: (e) => {
			known(e.ID);
			fire(e.ID, {});
		},
		//goweb:end
		//goweb:if ask
		ask: (e) => {
			asks = e.On;
			(asks ? addEventListener : removeEventListener)("beforeunload", ask);
		},
		//goweb:end
		//goweb:if match
		match: (e) => {
			const query = matchMedia(e.Name);
			const tell = () => fire(e.ID, { ID: e.Name, OK: query.matches });
			hold(e.ID, () => query.removeEventListener("change", tell));
			attach(query, "change", tell);
			tell();
		},
		//goweb:end
		//goweb:if measure
		measure: (e) => {
			known(e.ID);
			const x = document.getElementById(e.Name);
			const { left = 0, top = 0, width = 0, height = 0 } = x?.getBoundingClientRect() || {};
			fire(e.ID, { ID: e.Name, OK: !!x?.getClientRects().length, X: Math.round(left), Y: Math.round(top), Width: Math.round(width), Height: Math.round(height) });
		},
		//goweb:end
	};

	//goweb:if ask
	let asks = false;
	const ask = (e) => {
		e.preventDefault();
		// Browsers before 2023 only look at this.
		e.returnValue = "?";
	};
	// The next page in this document has nothing to ask.
	end.signal.addEventListener("abort", () => removeEventListener("beforeunload", ask));
	// Turbo and HTMX put the next page into this document, and then no browser asks. So
	// the browser has to follow the link itself.
	const follow = (e, to) => {
		if (!asks || !to) return;
		e.preventDefault();
		location.href = to;
	};
	attach(window, "turbo:before-visit", (e) => follow(e, e.detail.url));
	attach(window, "htmx:beforeRequest", (e) => follow(e, e.detail.boosted && e.target.href));
	//goweb:end

	// An adapter can put a function into leaving. When someone leaves the page, it
	// runs before the page's own action for that.
	const leaving = [];
	attach(window, "pagehide", () => leaving.forEach((f) => f()));

	const add = (list) => {
		for (const make of list)
			Object.assign(effects, make({
				find, fire, text, leaving,
				//goweb:if canvas.draw canvas.add canvas.file canvas.measure rich.edit device.awake
				attach,
				//goweb:end
				//goweb:if canvas.file canvas.measure device.locate device.follow device.allowed device.notify device.share device.pasted device.hear socket.open
				hold,
				//goweb:end
				//goweb:if device.follow device.awake device.hear socket.open
				// Another page can take the place of this one, and its libraries stay. Then this runs.
				over: (f) => end.signal.addEventListener("abort", f),
				//goweb:end
				//goweb:if canvas.file
				//goweb:if event:Files
				keep: (x) => p.list(describe([x], "")),
				//goweb:end
				//goweb:end
			}));
	};

	//goweb:if on:keydown on:keyup
	// uses says whether an element needs a key itself, such as a field all letters.
	const uses = (t, key, e) => {
		const kind = t.localName == "input" ? t.type : t.localName;
		//goweb:if together
		if (e.ctrlKey || e.metaKey || e.altKey) {
			if (key.endsWith("+Enter")) return kind == "a" && t.href;
			if (!t.isContentEditable && !/^(text(area)?|search|url|tel|password|email|number)$/.test(kind)) return false;
			// On a Mac, letters with Alt are others.
			const other = e.key.length == 1 && !key.endsWith("+" + e.key.toLowerCase());
			return e.ctrlKey || e.metaKey ? /\+([acvxyz]|Arrow.*|Home|End|Backspace|Delete|Insert)$/.test(key) : other || /\+(Arrow.*|Backspace|Delete)$/.test(key);
		}
		key = key.replace("Shift+", "");
		//goweb:end
		const press = /^(Space|Enter)$/.test(key);
		const move = /^(Arrow|Home$|End$|Page)/.test(key);
		if (/^(button|submit|reset|image|file|color|checkbox|summary)$/.test(kind)) return press;
		if (/^(radio|range)$/.test(kind)) return press || move;
		if (/^(a|area)$/.test(kind)) return t.href && key == "Enter";
		// Enter would send the form.
		if (t.localName == "input" && key == "Enter") return t.form;
		return (/^(input|textarea|select)$/.test(t.localName) || t.isContentEditable) && (press || move || key.length == 1 || /^(Backspace|Delete)$/.test(key));
	};
	//goweb:end

	//goweb:if on:click on:submit on:keydown on:pagehide
	const heard = [];
	//goweb:end

	//goweb:if on:input on:change
	let restored = false;
	//goweb:end

	//goweb:if event:X event:Y event:Width event:Height on:resize
	// where says how far something is from the upper left corner of an element or of the
	// window, and how large that is, or how far it is scrolled and can go.
	const where = (on, here, e) => {
		// This is the body on a page without <!doctype html>.
		const root = document.scrollingElement || document.documentElement;
		const all = here == window;
		const box = all ? root : here;
		let [x, y, width, height] = [0, 0, box.scrollWidth - box.clientWidth, box.scrollHeight - box.clientHeight];
		if (/^scroll/.test(on)) {
			// On pages from right to left, a browser counts below zero.
			[x, y] = all ? [Math.abs(scrollX), scrollY] : [Math.abs(here.scrollLeft), here.scrollTop];
			// At the end, a part of a pixel can be missing.
			if (width - x < 1) x = width;
			if (height - y < 1) y = height;
		} else {
			let r = all ? { left: 0, top: 0, width: root.clientWidth, height: root.clientHeight } : here.getBoundingClientRect();
			//goweb:if canvas.draw canvas.add
			// A drawing begins inside of the border and the padding.
			if (here.getContext) {
				const style = getComputedStyle(here);
				const edge = (side) => parseFloat(style["padding" + side]) + parseFloat(style[`border${side}Width`]);
				r = { left: r.left + edge("Left"), top: r.top + edge("Top"), width: r.width - edge("Left") - edge("Right"), height: r.height - edge("Top") - edge("Bottom") };
			}
			//goweb:end
			const { clientX = r.left, clientY = r.top } = e.changedTouches?.[0] || e;
			[x, y, width, height] = [clientX - r.left, clientY - r.top, r.width, r.height];
		}
		return { X: Math.round(x), Y: Math.round(y), Width: Math.round(width), Height: Math.round(height) };
	};
	//goweb:end

	//goweb:if on:drag on:paste
	// A script can send an event without any data.
	const plainText = (data) => text((data?.getData("text/plain") || "").replace(/\r\n?/g, "\n"));
	//goweb:end

	//goweb:if on:drag
	// dragged is the id of the element that somebody drags on this page.
	let dragged = "";
	attach(window, "dragstart", ({ target: t, dataTransfer }) => {
		dragged = (t.draggable && t.getAttribute("id")) || "";
		// Firefox only lets go of something that has data.
		if (!dataTransfer?.types.length) dataTransfer?.setData("text/x-goweb", "");
	}, true);
	attach(window, "dragend", () => (dragged = ""));
	//goweb:end

	//goweb:if on:drop
	// takes says that a field takes a text or a file itself.
	const holdsFiles = (e) => [...(e.dataTransfer?.types || [])].includes("Files");
	const takes = (e, t) => !dragged && (holdsFiles(e) ? t.type == "file" : t.isContentEditable || /^(text(area)?|search|url|tel|password|email|number)$/.test(t.type));
	//goweb:end

	//goweb:if on:click
	//goweb:if links prevent
	// answers says that page code can answer a link: nobody opens it in a new tab.
	const answers = (e, link) => !(native || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) && /^(_self)?$/i.test(link.getAttribute("target") || "");
	//goweb:end
	//goweb:end

	// places finds the elements again that actions listen on.
	const places = [];
	// listen turns a browser event into a web.Event. is has 1 for a form, 2 for one
	// that the browser may send itself, 4 for an element that can be missing, 8 for an
	// event that the browser must not react to, and 16 for links that page code answers.
	const listen = ([name, , on, id, keys, is]) => {
		if (!on) return;
		const form = is & 1;
		const plain = is & 2;
		//goweb:if on:storage
		// WebKit tells nothing to a page that has not used the storage itself.
		try {
			if (on == "storage") localStorage.length;
		} catch {}
		//goweb:end
		// A field can stand outside of its form.
		const far = form && on != "submit";
		let here = window;
		const hear = (e) => {
			try {
				read(e);
			} catch (x) {
				run(() => {
					throw x;
				});
			}
		};
		const read = (e) => {
			//goweb:if native
			if (plain && (native || stopped)) return;
			//goweb:end
			if (stopped && (gone || on != "submit")) return;
			const x = { ID: id || "" };
			let t = e.target;
			//goweb:if on:drag
			// In Firefox, this can be a text.
			if (t.nodeType == 3) t = t.parentNode;
			//goweb:end
			//goweb:if form
			if (far && t != here && (!here || (t.form || t.closest?.("form")) != here)) return;
			//goweb:end
			//goweb:if event:Target
			// The picture in a button is a part of that button.
			x.Target = (t.closest?.("button,a[href],summary") || t).closest?.("[id]")?.getAttribute("id") || "";
			//goweb:end
			//goweb:if on:drop
			// A field inside of the place takes a text or a file itself.
			if (on == "drop" && t != here && takes(e, t)) return;
			//goweb:end
			//goweb:if on:popstate
			// Turbo and HTMX load the page again when they know the entry.
			if (on == "popstate" && (e.state?.turbo || e.state?.htmx)) return;
			//goweb:if late
			// The same goes for the browser when the code of the action is gone.
			if (on == "popstate") forms.set(name, [{ requestSubmit: () => location.reload() }]);
			//goweb:end
			//goweb:end
			//goweb:if event:Address
			//goweb:if on:popstate on:hashchange
			if (/^(popstate|hashchange)$/.test(on)) x.Address = path(location);
			//goweb:end
			//goweb:end
			//goweb:if links
			if (is & 16) {
				const link = t.closest?.("a[href],area[href]");
				if (!link?.click) return;
				const page = (address) => address.split("#")[0];
				// The browser has followed an early click. A link to a place in the page scrolls
				// there, and links in pictures (SVG) have no address as others have.
				if (e.at || e.defaultPrevented || !link || !answers(e, link) || link.origin != location.origin || link.protocol != location.protocol) return;
				if (link.hasAttribute("download") || link.isContentEditable || (link.href.includes("#") && page(link.href) == page(location.href))) return;
				x.Address = path(link);
				forms.set(name, [{ requestSubmit: () => link.click() }]);
				e.preventDefault();
			}
			//goweb:end
			//goweb:if prevent
			if (is & 8) {
				//goweb:if on:click
				const link = on == "click" && t.closest?.("a[href],area[href]");
				if (link) {
					if (!answers(e, link)) return;
					// Links in pictures (SVG) have no click.
					if (link.click) {
						// The browser has followed it before this code was here.
						if (e.at && link.href.split("#")[0] != e.at) return;
						forms.set(name, [{ requestSubmit: () => link.click() }]);
					}
				}
				//goweb:end
				e.preventDefault();
			}
			//goweb:end
			//goweb:if event:X event:Y event:Width event:Height
			Object.assign(x, where(on, here, e));
			//goweb:end
			//goweb:if event:Ctrl event:Shift event:Alt
			Object.assign(x, { Ctrl: !!(e.ctrlKey || e.metaKey), Shift: !!e.shiftKey, Alt: !!e.altKey });
			//goweb:end
			//goweb:if event:Buttons
			x.Buttons = (/(up|click|menu)$/.test(on) ? [1, 4, 2, 8, 16][e.button] : e.buttons) || 0;
			//goweb:end
			//goweb:if on:pointermove
			// Whoever draws or pulls something can leave the element on the way. For a finger,
			// browsers do this by themselves.
			if (on == "pointerdown" && id && p.actions.some((a) => a[2] == "pointermove" && a[3] == id)) {
				try {
					t.setPointerCapture(e.pointerId);
				} catch {
					// A script has made this event.
				}
			}
			//goweb:end
			//goweb:if on:input on:change
			if (restored) x.Restored = true;
			//goweb:end
			//goweb:if on:storage
			if (on == "storage") {
				// Without a key, everything was removed at once.
				if (e.key != null && e.key != config.key) return;
				x.Value = text(e.newValue || "");
			} else
			//goweb:end
			//goweb:if on:keydown on:keyup
			if (on == "keydown" || on == "keyup") {
				// Chrome sends events without a key when it fills in a form. And while someone
				// writes Chinese or Japanese, the keys belong to the input method.
				if (!e.key || e.isComposing || e.keyCode == 229) return;
				x.Value = e.key == " " ? "Space" : text(e.key);
				if (keys) {
					let pressed = [];
					if (!e.ctrlKey && !e.metaKey && !e.altKey && !(e.shiftKey && x.Value.length > 1)) pressed = [x.Value];
					//goweb:if together
					// On Windows, AltGr is Ctrl and Alt, and types a sign.
					else if (!(e.ctrlKey && e.metaKey) && !e.getModifierState("AltGraph")) {
						const shift = e.shiftKey ? "Shift+" : "";
						const first = (e.ctrlKey || e.metaKey ? "Ctrl+" : "") + (e.altKey ? "Alt+" : "");
						// A letter goes by its key, also in alphabets that have others there.
						const { keyCode: n } = e;
						const letter = ((n > 64 && n < 91) || (n > 47 && n < 58) ? String.fromCharCode(n) : x.Value).toLowerCase();
						pressed = x.Value.length > 1 ? [first + shift + x.Value] : [first + x.Value, first + shift + letter];
					}
					//goweb:end
					const found = pressed.find((x) => keys.split(" ").includes(x));
					// There is no path when the event is over.
					const inner = e.composedPath()[0] || t;
					if (!found || (inner != here && uses(inner, found, e))) return;
					x.Value = found;
					e.preventDefault();
				}
			} else
			//goweb:end
			//goweb:if on:click
			if (on == "click") {
				const b = t.closest?.("[value]");
				if (b && (!id || here.contains(b))) Object.assign(x, { ID: b.id, Value: text(b.localName == "input" ? b.value : b.getAttribute("value")) });
			} else
			//goweb:end
			//goweb:if form
			if (form) {
				if (on == "submit") e.preventDefault();
				//goweb:if native
				if (plain) forms.set(name, [here, e.submitter]);
				//goweb:end
				// A field that is called id hides form.id.
				x.ID = t.getAttribute("id") || "";
				x.Value = fields(here, e.submitter);
			} else
			//goweb:end
			//goweb:if on:visibilitychange
			if (on == "visibilitychange") {
				x.Value = document.visibilityState;
			} else
			//goweb:end
			//goweb:if on:drag
			if (/^(drag|drop)/.test(on)) {
				x.Value = dragged || plainText(e.dataTransfer);
			} else
			//goweb:end
			//goweb:if on:paste
			if (on == "paste") {
				x.Value = plainText(e.clipboardData);
			} else
			//goweb:end
			//goweb:if on:wheel
			if (on == "wheel") {
				// In Firefox, this is a number of lines if nobody asks for the pixels first.
				const turned = e.deltaY || e.deltaX;
				x.Num = Math.round(turned * [1, 20, innerHeight][e.deltaMode]);
			} else
			//goweb:end
			//goweb:if on:toggle on:beforetoggle
			if (/toggle$/.test(on)) {
				x.OK = e.newState ? e.newState == "open" : t.open;
			} else
			//goweb:end
			//goweb:if on:close
			if (on == "close") {
				x.Value = text(t.returnValue || "");
			} else
			//goweb:end
			if (t.currentTime >= 0) {
				x.Num = Math.round(t.currentTime * 1000);
			} else if (typeof t.value == "string") {
				x.Value = text(t.value);
				x.OK = t.type == "checkbox" ? t.checked : !t.validity?.badInput;
			}
			//goweb:if editable
			// Browsers keep an empty line at the end of a text with contenteditable.
			else if (t.isContentEditable && /^(input|blur|focusout)$/.test(on)) x.Value = text(t.innerText.replace(/\n$/, ""));
			//goweb:end
			//goweb:if event:Files
			const from = form ? [...document.querySelectorAll("input[type=file]")].filter((x) => x.form == here && x.name) : t.files ? [t] : [];
			if (from.length) x.Files = p.list(from.flatMap((x) => (x.matches(":disabled") ? [] : describe(x.files, x.name))));
			//goweb:if on:drop on:paste
			if (/^(drop|paste)$/.test(on)) x.Files = p.list(describe((e.dataTransfer || e.clipboardData)?.files || [], ""));
			//goweb:end
			//goweb:end
			fire(name, x);
		};
		//goweb:if on:wheel on:touchstart on:touchmove
		// The browser scrolls without waiting for this code, unless that should be prevented.
		const passive = /^(wheel|touch)/.test(on) && !(is & 8);
		const attach = (target, on, f) => target.addEventListener(on, f, { passive, signal: end.signal });
		//goweb:end
		//goweb:if on:resize
		// Only a window tells its size itself. Without the frame, a browser complains when
		// the action changes the size once more.
		// The browser also tells of a part of a pixel, as when a canvas gets other pixels. An
		// action that draws anew for the same size would wipe out what somebody has just drawn.
		let told;
		const tell = () => {
			if (!here) return;
			const { Width, Height } = where(on, here, {});
			const size = Width + "x" + Height;
			if (size != told) hear({ target: here });
			told = size;
		};
		const sizes = on == "resize" && id && new ResizeObserver(() => requestAnimationFrame(tell));
		//goweb:end
		const place = () => {
			const x = document.getElementById(id);
			if (x == here) return;
			here?.removeEventListener(on, hear);
			here = x;
			if (!far && here) attach(here, on, hear);
			//goweb:if on:resize
			told = "";
			if (sizes) sizes.disconnect(), here && sizes.observe(here);
			//goweb:end
		};
		if (id) {
			place();
			if (!here && !(is & 4)) throw Error(`the page has no element ${id}, and the action ${name} isn't Optional`);
			//goweb:if form
			if (form && here && here.localName != "form") throw Error(`the element ${id} isn't a form, and the action ${name} needs one`);
			//goweb:end
			places.push(place);
		}
		if (far || !id) attach(id ? document : window, on, hear);
		//goweb:if on:click on:submit on:keydown on:pagehide
		if (/^(click|submit|keydown|pagehide)$/.test(on)) heard.push([on, () => (id ? here : document), hear]);
		//goweb:end
	};

	// What people did before this code was here. A script in the page has kept it,
	// see package pages.
	const early = [];

	//goweb:if on:input on:change
	// People can write into a field before this code is here. And after Back, or
	// when a page is loaded again, the browser fills in what was there. No event
	// tells of that, so the page's actions get one for each field that is not as
	// the page came: Firefox has filled them in by now, and Chrome does it between
	// the events "load" and "pageshow".
	const now = (x) => JSON.stringify([x.value, x.checked, [...(x.selectedOptions || [])].map((o) => o.index)]);
	const look = () => new Map([...document.querySelectorAll("input:not([type=image]),select,textarea")].map((x) => [x, now(x)]));

	// came says whether a field is as the page came. For most that is quick to see.
	// The others are compared with a copy, because the browser corrects what a page
	// says, such as a number that is none. Many copies take long.
	const came = (x) => {
		if (x.type == "select-one") {
			const list = [...x.options].map((o) => o.defaultSelected);
			if (x.selectedIndex == Math.max(list.lastIndexOf(true), x.size < 2 ? 0 : -1)) return true;
		} else if (x.options ? [...x.options].every((o) => o.selected == o.defaultSelected) : /^(checkbox|radio)$/.test(x.type) ? x.checked == x.defaultChecked : x.value == x.defaultValue) return true;
		const form = document.createElement("form");
		const copy = form.appendChild(x.cloneNode(true));
		form.reset();
		return now(x) == now(copy);
	};

	const changed = (x) => {
		// The one that is on now says it.
		if (x.type == "radio" && !x.checked) return;
		const seen = early.filter((e) => e.target == x);
		restored = !seen.length;
		for (const on of ["input", "change"]) if (restored || seen.some((e) => e.type == on)) x.dispatchEvent(new CustomEvent(on, { bubbles: true }));
		restored = false;
	};
	//goweb:end

	//goweb:if on:change
	//goweb:if value
	// Someone types into a field, page code writes into it, and then it is left:
	// WebKit doesn't tell that it has changed.
	let typed = false;
	let before;
	const settled = ({ target: t }) => {
		typed = false;
		before = t.value;
	};
	attach(window, "focusin", settled, true);
	attach(window, "change", settled, true);
	attach(window, "input", () => (typed = true), true);
	attach(window, "focusout", ({ target: t }) => {
		if (typed && t.value != before) t.dispatchEvent(new CustomEvent("change", { bubbles: true }));
	}, true);
	//goweb:end
	//goweb:end

	const open = () => {
		dispatchEvent(new CustomEvent("goweb-early", { detail: early }));
		config = JSON.parse(document.getElementById("goweb").textContent);
		// Visitors never come to these addresses, with a certificate or without one.
		if (config.hints && /^(127\.[\d.]+|\[::1\])$|(^|\.)(localhost|test)$/.test(location.hostname)) {
			steps = [];
			// The page works without them.
			import(config.hints).then((m) => m.default(p, steps), () => (steps = null));
		}
		add(p.adapters);
		p.start();
		p.actions.forEach(listen);
		//goweb:if on:drop
		// Something can only go where the page says so. And a file that misses the place would
		// open in the browser, and the page would be gone.
		const lets = (e) => {
			const { target: t, defaultPrevented } = e;
			const at = t.nodeType == 3 ? t.parentNode : t;
			if (!stopped && !defaultPrevented && !takes(e, at)) {
				const here = p.actions.some(([, , on, id]) => on == "drop" && (!id || document.getElementById(id)?.contains(at)));
				if (here || holdsFiles(e)) e.preventDefault();
				if (!here && holdsFiles(e)) e.dataTransfer.dropEffect = "none";
			}
			if (e.type == "drop") dragged = "";
		};
		for (const on of ["dragenter", "dragover", "drop"]) attach(window, on, lets);
		//goweb:end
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
		//goweb:if on:input on:change
		const written = [...look()].filter(([x]) => !came(x));
		let loaded = new Map();
		attach(window, "load", () => (loaded = look()));
		attach(window, "pageshow", () => {
			loaded.forEach((value, x) => value != now(x) && changed(x));
			loaded.clear();
		});
		//goweb:end
		const Visit = [...crypto.getRandomValues(new Uint8Array(9))].map((n) => (n % 36).toString(36)).join("");
		const start = { Data: document.getElementById("goweb-data").textContent, Saved, Blocked, Visit, Time: Date.now() };
		//goweb:if start:Address
		Object.assign(start, { Address: path(location), Site: location.origin });
		// Only the hints ask for this.
		p.opens = true;
		//goweb:end
		step(p.open, "open", start);
		//goweb:if on:input on:change
		// What Open wrote into a field is no news.
		for (const [x, value] of written) if (value == now(x)) changed(x);
		//goweb:end
	};
	const begin = () => {
		run(open);
		//goweb:if on:click on:submit on:keydown
		for (const e of early) {
			// It can be switched off since the last press.
			if ((e.submitter || e.target).closest?.(":disabled")) continue;
			for (let x = e.target; x; x = x.parentNode) for (const [on, here, hear] of heard) if (on == e.type && here() == x) hear(e);
		}
		//goweb:end
		early.length = 0;
	};
	document.getElementById("goweb-waiting")?.remove();
	// Chrome can prepare a page that somebody may never open.
	if (document.prerendering) document.addEventListener("prerenderingchange", begin, { once: true });
	else begin();
	// Another script can put a new element in the place of an old one, or the next
	// page in the place of this one.
	return (here) => {
		if (here) return places.forEach((f) => f());
		gone = true;
		//goweb:if save forget cookie put post postform send
		// The browser says nothing then. But whoever leaves a page can still save.
		leaving.forEach((f) => f());
		//goweb:if on:pagehide
		for (const [on, , hear] of heard) if (on == "pagehide") hear({ target: document });
		//goweb:end
		//goweb:end
		stopped = true;
		end.abort();
	};
};
