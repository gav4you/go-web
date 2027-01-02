// The file for Page.Offline. A page loads it as a script, and the browser starts it once
// more beside the pages in its folder, as their service worker. There it keeps these pages
// and their files, and gives them out when the server can't be reached.
if (self.document) {
	const { src } = document.currentScript;
	const at = location.href;
	const tell = (text) => console.warn("goweb: " + text);
	const no = (why) => tell("this page won't open without a connection: " + why);
	const { offline } = document.documentElement.dataset;
	if (offline) tell("the server can't be reached, so this is the page as it was at " + offline);
	const start = async () => {
		const workers = navigator.serviceWorker;
		if (!workers) return no(self.isSecureContext ? "this window has no service workers" : "browsers only keep pages whose address begins with https:// or http://localhost");
		if (!at.startsWith(new URL(".", src).href)) return no(`only pages in the folder of ${src}, and below it, can be kept`);
		// The newest one first. It takes the place of the others, and then these never answer.
		const all = (it) => [it?.installing, it?.waiting, it?.active].filter((x) => x);
		const own = ({ scriptURL }) => scriptURL.split("?")[0] == src.split("?")[0];
		// There is one worker for a folder. Another one may do more than this one, or it is this
		// one with an older name, which leaves in a moment.
		let other;
		for (let i = 0; i < 4; i++) {
			const there = all(await workers.getRegistration());
			other = !there.some(own) && there[0];
			if (!other) break;
			await new Promise((done) => setTimeout(done, 500));
		}
		if (other) return no(`the service worker ${other.scriptURL} looks after it`);
		let address = src;
		try {
			address = trustedTypes.createPolicy("goweb-offline", { createScriptURL: (x) => x }).createScriptURL(src);
		} catch (e) {}
		// Among several tabs, WebKit doesn't tell each of them of the worker, or that it's activated.
		// Such a tab still knows who looks after it.
		const keeper = () => [workers.controller].find((x) => x && own(x) && x.state == "activated");
		// When one with another name has just left, Chrome takes it back and puts this one beside it.
		const mine = await workers.register(address);
		// In Firefox, a page can hear of it a moment before it knows the worker.
		for (let i = 0; i < 50 && !all(mine)[0]; i++) await new Promise((done) => setTimeout(done, 100));
		let worker = all(mine)[0] || keeper();
		const say = (it) => it && [it.installing?.state, it.waiting?.state, it.active?.state, it.active?.scriptURL];
		const t0 = performance.now();
		const diag = async () => {
			const ready = await Promise.race([workers.ready, new Promise((done) => setTimeout(() => done(), 300))]);
			const g = await workers.getRegistration();
			const names = await caches.keys();
			tell("DIAG " + JSON.stringify([Math.round(performance.now() - t0), worker?.state, say(mine), g == mine, say(g), (await workers.getRegistrations()).length, say(ready), workers.controller?.scriptURL, workers.controller?.state, names, document.visibilityState]));
		};
		workers.addEventListener("controllerchange", () => tell("DIAG change " + Math.round(performance.now() - t0) + workers.controller?.state));
		if (!worker) {
			for (let i = 0; i < 6; i++) await diag(), await new Promise((done) => setTimeout(done, 2000));
			await mine.update().then(() => tell("DIAG updated"), (e) => tell("DIAG update " + e));
			await diag();
			const more = await workers.register(address);
			tell("DIAG more " + JSON.stringify(say(more)));
			for (let i = 0; i < 3; i++) await diag(), await new Promise((done) => setTimeout(done, 2000));
			return no("DIAG the browser doesn't start the service worker that looks after it");
		}
		let timer;
		await new Promise((done, fail) => {
			const look = () => {
				if (/^activat/.test(worker.state)) done();
				if (worker.state == "redundant") fail(`its service worker doesn't start. Does ${src} have a Content-Security-Policy that forbids requests?`);
			};
			worker.addEventListener("statechange", look);
			look();
			timer = setInterval(() => {
				const it = keeper();
				diag();
				if (it) done((worker = it));
			}, 5000);
		}).finally(() => clearInterval(timer));
		const page = document.getElementById("goweb");
		const code = page ? [[page.dataset.code], ...Object.values(JSON.parse(page.textContent).modules)].map(([address, digest]) => [new URL(address, document.baseURI).href, digest]) : [];
		// The digest of the first file stands in its element.
		for (const { src, integrity } of document.scripts) if (page && src == code[0][0]) code[0][1] = integrity;
		// Firefox doesn't tell of pictures and style sheets that it still has from another page.
		// No browser says for every file what has asked for it.
		const files = [
			...[...document.images].filter((x) => x.complete).map((x) => ({ name: x.currentSrc })),
			...[...document.styleSheets].map((x) => ({ name: x.href || "" })),
			...performance.getEntriesByType("resource").filter(({ name, initiatorType: by }) => /^(link|script|css|img|image)$/.test(by) || /\.(m?js|svg|ico|[ot]tf|woff2?)\b/.test(name)),
		];
		const { port1, port2 } = new MessageChannel();
		port1.onmessage = ({ data }) => data && no(data);
		worker.postMessage([at, code, files.map(({ name }) => name.split("#")[0])], [port2]);
	};
	const begin = () => start().catch(no);
	if (document.readyState == "complete") begin();
	else addEventListener("load", begin);
} else {
	// One store for the pages, and one for their files.
	const names = ["pages", "files"].map((of) => `goweb-offline-${of} ${registration.scope}`);
	const most = 50;
	const minute = 60000;
	const day = 1440 * minute;
	const age = ({ headers }) => Date.now() - headers.get("goweb-time");
	const open = () => Promise.all(names.map((name) => caches.open(name)));
	const find = (i, address) => caches.match(address, { cacheName: names[i] }).catch(() => {});
	// The name of a file with page code holds its digest, so the file never changes.
	const fixed = /-[0-9a-f]{16}\.js$/;
	const mine = (text) => (/<script[^>]* id=["']?goweb-offline\b[^>]*/.exec(text) || [""])[0].includes(location.pathname.split("/").pop());
	// A server that has too much to do, or is broken, says nothing about a page.
	const silent = ({ status }) => status == 429 || status > 499;
	const isJS = /^(text|application)\/(x-)?javascript/;
	const kinds = /^(text\/css|image\/|font\/|application\/(x-)?font|(text|application)\/(x-)?javascript)/;
	const own = (address) => address.startsWith(location.origin + "/");
	// What the browser has of a file, without a request.
	const cached = (address) => fetch(address, { cache: "only-if-cached", mode: "same-origin" });
	// marks has what a server says about the version of a file.
	const marks = ({ headers }) => "" + ["etag", "last-modified", "content-length"].map((name) => headers.get(name));

	// against says why an answer can't be kept.
	const against = ({ type, ok, status, headers }, kinds) => {
		const says = (name) => `the server says "${name}: ${headers.get(name)}"`;
		if (type == "opaqueredirect") return "the server sends the browser to another address";
		if (!ok) return "the server's answer is " + status;
		if (/no-store|private/i.test(headers.get("Cache-Control"))) return says("Cache-Control");
		return kinds.test(headers.get("Content-Type")) ? "" : says("Content-Type");
	};
	const pack = (body, { headers }, more) => new Response(body, { headers: [...[...headers].filter(([name]) => name != "vary"), ["goweb-time", Date.now()], more] });

	// keep keeps a page and its files, and says why if it can't. Everybody can get what it
	// keeps, because it asks for the page and for its files without cookies.
	const keep = async ([at, code, files]) => {
		const anybody = { credentials: "omit", redirect: "manual" };
		const answer = await fetch(at, { ...anybody, cache: "no-store", headers: { Accept: "text/html" } }).catch(() => ({ status: 500 }));
		if (silent(answer)) return;
		const text = await answer.text();
		const [pages, store] = await open();
		const why = against(answer, /^text\/html/) || (mine(text) ? "" : "the server gives a page that doesn't have Offline");
		if (why) {
			await pages.delete(at);
			return "without cookies, " + why;
		}
		// The server may have a newer version by now. Then the next visit brings it.
		if (!code.every(([address]) => text.includes(address.split("/").pop()))) return;
		const digests = new Map(code);
		const list = new Set([...files.filter(own), ...digests.keys()]);
		// What the copy before has stays for a day, because a page doesn't always say it again.
		for (const address of (await find(0, at))?.headers.get("goweb-files").split(" ") ?? []) {
			const file = await find(1, address);
			if (file && !fixed.test(address) && age(file) < day) list.add(address);
		}
		// more adds what a page or a style sheet names, if the browser has it. Then a page has
		// needed it.
		const more = async (text, base) => {
			for (const [, x] of text.matchAll(/(?:url\(\s*["']?|@import\s+["']|\bsrc=["']?)([^"')\s>]+)/g)) {
				try {
					const { href } = new URL(x.split("#")[0].replace(/&amp;/g, "&"), base);
					if (!list.has(href) && own(href) && !against(await cached(href), kinds)) list.add(href);
				} catch (e) {}
			}
		};
		await more(text, at);
		const got = [];
		// What more adds to the list comes in this loop, too.
		for (const address of list) {
			let old = await find(1, address);
			const has = old?.headers.get("goweb-marks");
			// The page has just asked for its files. So the browser has the newest ones.
			if (!old || (!fixed.test(address) && (age(old) > day || (await cached(address).then(marks, () => has)) != has))) {
				// A cookie makes no difference to a file that never changes.
				const answer = await fetch(address, fixed.test(address) ? { integrity: digests.get(address) } : anybody).catch(() => ({ status: "missing or wrong" }));
				const why = against(answer, kinds);
				if (why && digests.has(address)) return `${why}, and the page needs ${address}`;
				if (why) {
					answer.body?.cancel();
					continue;
				}
				const body = await answer.arrayBuffer();
				old = pack(body, answer, ["goweb-marks", marks(answer)]);
				await store.put(address, old.clone());
			}
			got.push(address);
			if (/^text\/css/.test(old.headers.get("Content-Type"))) await more(await old.text(), address);
		}
		// Browsers take the attributes of a second html element into the first one.
		const marked = text.replace(/^[^]*?<!doctype[^>]*>|^/i, `$&<html data-offline="${new Date().toISOString()}">`);
		await pages.put(at, pack(marked, answer, ["goweb-files", got.join(" ")]));
	};

	// tidy takes away what no page needs any more, and the worker when nothing is left. me
	// is the window that has just had its page kept. Another one can have a page from before
	// a release, which may ask for more of its code, or is about to have its page kept.
	const tidy = async (me) => {
		const windows = await clients.matchAll({ type: "window", includeUncontrolled: true });
		const others = windows.some(({ id, frameType }) => id != me && frameType != "nested");
		const [pages, store] = await open();
		const kept = await Promise.all((await pages.keys()).map(async ({ url }) => [url, (await find(0, url)).headers]));
		kept.sort(([, a], [, b]) => b.get("goweb-time") - a.get("goweb-time"));
		for (const [url] of kept.splice(most)) await pages.delete(url);
		if (!kept.length) return me && others ? 0 : leave();
		const needed = kept.flatMap(([, headers]) => headers.get("goweb-files").split(" "));
		// A new file can be there for a page that comes next. Firefox 79 can run two of these
		// workers at the same time, and other browsers do so when the website has a newer one.
		for (const { url } of await store.keys()) if (!needed.includes(url) && !(others && fixed.test(url)) && age(await find(1, url)) > minute) await store.delete(url);
	};
	// A browser can stop the worker as soon as that has said goodbye, and take it back when
	// a page asks for it again. If it left twice, it could take away the next one.
	let left = false;
	const leave = async () => {
		if (left) return;
		left = true;
		await Promise.all(names.map((name) => caches.delete(name)));
		await registration.unregister();
	};

	// wanted asks whether the website still has this file.
	const wanted = async () => {
		const file = await fetch(location.href, { cache: "no-cache", redirect: "manual" });
		const { status } = file;
		return !(status == 404 || status == 410 || file.type == "opaqueredirect" || (file.ok && against(file, isJS)));
	};

	// look comes after each page that the server has given. answer is what it gave, if the
	// page is kept.
	const look = async (at, answer) => {
		if (answer) {
			if (silent(answer) || mine(await answer.text())) return;
			await (await open())[0].delete(at);
			await tidy();
		}
		if (!(await wanted())) await leave();
	};

	// One thing after the other, so that none takes away what another one is about to use.
	// When the worker has left, only a page brings it back, and only if the website wants it.
	let line = Promise.resolve();
	const next = (work, back) =>
		(line = line
			.then(async () => {
				if (left && back) left = !(await wanted());
				return left ? "" : work();
			})
			.catch((e) => e));

	// Where a policy forbids the requests of a worker, it would shut the website out. So it
	// has to reach its own file first.
	addEventListener("install", (e) => e.waitUntil(fetch(location.href).then(() => skipWaiting())));
	// Nothing waits for claim. In Firefox it waits for the jobs that a page has just begun, and
	// their code comes through this worker, but only when that is active.
	addEventListener("activate", () => clients.claim());
	addEventListener("message", (e) => {
		const [port] = e.ports;
		if (port) e.waitUntil(next(() => keep(e.data), true).then((why) => (port.postMessage(why ? "" + why : ""), next(() => tidy(e.source.id)))));
	});
	// The pages for which the browser has to ask for a name and a password. Firefox 162 and
	// Chrome 85 never do that behind a worker, so it sends them back, and steps aside then.
	const secret = new Set();
	// Whether the server couldn't be reached for the last page. Then the page's files don't wait
	// for it long: now and then, Safari only gives up after more than a minute.
	let gone = false;
	addEventListener("fetch", (e) => {
		const { request } = e;
		const { url, method, mode, destination } = request;
		if (method != "GET" || !own(url)) return;
		if (mode == "navigate") {
			if (secret.delete(url)) return;
			const copy = find(0, url);
			let then = () => {};
			const answer = fetch(request).then(
				async (answer) => {
					gone = false;
					const seen = (await copy) && answer.clone();
					then = () => next(() => look(url, seen));
					if (!answer.headers.has("WWW-Authenticate")) return answer;
					secret.add(url);
					return Response.redirect(url);
				},
				async (error) => ((gone = true), (await copy) || Promise.reject(error)),
			);
			e.respondWith(answer);
			e.waitUntil(answer.then(() => then(), () => {}));
		} else if (fixed.test(url)) e.respondWith(find(1, url).then((copy) => copy || fetch(request)));
		// Firefox 79 doesn't say that a picture in the element use is one.
		else if (/^(style|script|image|font)$/.test(destination) || mode == "same-origin") {
			const answer = fetch(request);
			const late = gone ? [new Promise((_, no) => setTimeout(no, 2000))] : [];
			e.respondWith(Promise.race([answer, ...late]).catch(async () => (await find(1, url)) || answer));
		}
	});
}
