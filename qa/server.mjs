// A web server for the tests. It serves a directory the way GitHub Pages does,
// or stands in front of another server. It writes down every request, and a test
// can make any of them slow, wrong or lost.
import http from "node:http";
import { createHash } from "node:crypto";
import { readFileSync, statSync } from "node:fs";
import { extname, join } from "node:path";
import { gunzipSync, gzipSync } from "node:zlib";

const types = {
	".html": "text/html; charset=utf-8",
	".js": "application/javascript; charset=utf-8",
	".css": "text/css; charset=utf-8",
	".json": "application/json; charset=utf-8",
	".vtt": "text/vtt; charset=utf-8",
	".svg": "image/svg+xml",
	".png": "image/png",
	".ttf": "font/ttf",
	".webp": "image/webp",
	".webm": "video/webm",
	".mp4": "video/mp4",
};

/** The servers that run, by their origin. */
export const sites = new Map();

export const sleep = (ms) => new Promise((done) => setTimeout(done, ms));

/**
 * Starts a server on a free port.
 *
 * fault(entry) may return {wait, status, lose, change, headers, page, stop, cut, hold, live} for
 * a request: wait is a promise or a number of milliseconds, status replaces the
 * answer by an error, lose is "request" or "answer" and closes the connection
 * before or after the request is handled, change is a function that alters the
 * body, headers go with the answer, and page is the HTML of a page that comes instead, also as an error with a status. Bytes of the file from number stop on are sent when the promise hold
 * is kept. At byte number cut the connection closes then.
 * live is a function that gets the response, and answers when and how it likes.
 *
 * delay is the time before each answer in milliseconds, and rate the number of
 * bytes per second that all answers share. extra holds pages and other files by
 * their path. inject lists scripts that go into every page that the browser opens,
 * and not into one that a script asks for, before anything else in it, and evaluates allows them to run text as code there. With a nonce, the
 * pages come with a Content-Security-Policy that only trusts scripts that have it.
 */
export async function serve({ dir, base = "/", to }) {
	const site = { dir, base, log: [], fault: undefined, delay: 0, rate: 0, maxAge: 600, extra: {} };
	const files = new Map();
	let free = 0; // when the connection can carry more

	const file = (path, accepts, scripts) => {
		if (site.extra[path]) {
			const type = types[extname(path) || ".html"];
			return { status: 200, type, body: Buffer.from(add(type == types[".html"] && scripts, site.extra[path])) };
		}
		if (!path.startsWith(base)) return { status: 404, type: "text/plain", body: Buffer.from("no site here") };
		let name = join(site.dir, path.slice(base.length));
		let status = 200;
		let found = statSync(name, { throwIfNoEntry: false });
		if (found?.isDirectory()) {
			if (!path.endsWith("/")) return { status: 301, to: path + "/", type: "text/html", body: Buffer.alloc(0) };
			name = join(name, "index.html");
			found = statSync(name, { throwIfNoEntry: false });
		}
		if (!found || path.split("/").some((part) => part.startsWith("."))) {
			status = 404;
			name = join(site.dir, "404.html");
			found = statSync(name, { throwIfNoEntry: false });
			if (!found) return { status, type: "text/plain", body: Buffer.from("not found") };
		}
		const inject = name.endsWith(".html") && scripts ? scripts : [];
		const key = name + found.mtimeMs + found.size + inject + site.nonce;
		if (!files.has(key)) {
			const body = Buffer.from(add(inject, readFileSync(name)));
			const type = types[extname(name)] ?? "application/octet-stream";
			files.set(key, { type, body, tag: createHash("sha256").update(body).digest("hex").slice(0, 20), zipped: /^(text|application)\/|svg/.test(type) && gzipSync(body, { level: 9 }) });
		}
		const { type, body, tag, zipped } = files.get(key);
		return zipped && accepts ? { status, type, body: zipped, tag: `"${tag}-gzip"`, encoding: "gzip" } : { status, type, body, tag: `"${tag}"` };
	};

	const allow = (policy) => (site.evaluates ? policy.replace("script-src", "script-src 'unsafe-eval'") : policy);
	const add = (scripts, page) => {
		const tag = site.nonce ? `<script nonce="${site.nonce}">` : "<script>";
		return scripts?.length ? allow(page.toString()).replace(/<head>|^/, (at) => at + scripts.map((s) => `${tag}${s}</script>`).join("")) : page;
	};

	/** Puts the scripts of a browser without a driver into the HTML of a page. */
	site.add = (page) => add(site.inject, page);

	const forward = (request, body, scripts) =>
		new Promise((done, fail) => {
			const { host, connection, ...headers } = request.headers;
			const inner = http.request(new URL(request.url, to), { method: request.method, headers: { ...headers, host } }, (answer) => {
				const parts = [];
				answer.on("data", (part) => parts.push(part));
				answer.on("end", () => {
					const { statusCode: status, headers } = answer;
					let body = Buffer.concat(parts);
					if (scripts && /html/.test(headers["content-type"])) {
						if (headers["content-encoding"]) body = gunzipSync(body);
						delete headers["content-encoding"];
						body = Buffer.from(add(scripts, body));
						const allowed = scripts.map((s) => `'sha256-${createHash("sha256").update(s).digest("base64")}'`);
						const policy = "content-security-policy";
						if (headers[policy]) headers[policy] = allow(headers[policy]).replace("script-src", ["script-src", ...allowed].join(" "));
					}
					done({ status, headers, type: headers["content-type"], body });
				});
			});
			inner.on("error", fail);
			inner.end(body);
		});

	const send = async (request, response, entry, answer, { headers: more, stop = Infinity, cut = Infinity, hold }) => {
		const { status, headers, type, tag, encoding } = answer;
		let { body } = answer;
		let first = 0; // the place of the body in the file
		const head = { ...headers };
		for (const name of ["connection", "transfer-encoding", "content-length"]) delete head[name];
		if (!headers) {
			head["Content-Type"] = type;
			// The next page may get other scripts, so the browser has to ask.
			const changes = site.inject && type == types[".html"];
			head["Cache-Control"] = site.maxAge && !changes ? "max-age=" + site.maxAge : "no-cache";
			head.Vary = "Accept-Encoding";
			if (site.nonce && type == types[".html"]) head["Content-Security-Policy"] = allow(`script-src 'nonce-${site.nonce}'`);
			if (tag) head.ETag = tag;
			if (encoding) head["Content-Encoding"] = encoding;
			if (answer.to) head.Location = answer.to;
			if (tag && status == 200 && request.headers["if-none-match"]?.replaceAll("W/", "").includes(tag)) {
				answer = { status: 304 };
				body = Buffer.alloc(0);
			} else if (/^(video|audio)\//.test(type) && status == 200) {
				head["Accept-Ranges"] = "bytes";
				const range = /^bytes=(\d+)-(\d*)$/.exec(request.headers.range ?? "");
				if (range && +range[1] < body.length) {
					const end = Math.min(range[2] ? +range[2] : Infinity, body.length - 1);
					head["Content-Range"] = `bytes ${range[1]}-${end}/${body.length}`;
					first = +range[1];
					body = body.subarray(first, end + 1);
					answer = { status: 206 };
				}
			}
		}
		Object.assign(head, more);
		head["Content-Length"] = body.length;
		if (answer.status == 304) delete head["Content-Length"];
		entry.status = answer.status;
		if (type) entry.type = type.split(";")[0];
		response.writeHead(answer.status, head);
		if (request.method == "HEAD") return response.end();
		const size = 16384;
		const halt = Math.max(0, Math.min(stop, cut) - first);
		for (let at = 0; !response.destroyed; ) {
			if (at == halt) {
				await hold;
				if (cut < stop) return response.destroy();
			}
			if (at >= body.length) break;
			const part = body.subarray(at, at < halt ? Math.min(at + size, halt) : at + size);
			at += part.length;
			if (site.rate) {
				free = Math.max(free, performance.now()) + (part.length / site.rate) * 1000;
				await sleep(free - performance.now());
			}
			const ready = response.write(part);
			entry.bytes += part.length;
			if (!ready) {
				await new Promise((done) => {
					const go = () => done(response.off("drain", go).off("close", go));
					response.on("drain", go).on("close", go);
				});
			}
		}
		response.end();
	};

	const server = http.createServer(async (request, response) => {
		const url = new URL(request.url, "http://test");
		const entry = { at: Math.round(performance.now()), method: request.method, path: url.pathname + url.search, status: 0, bytes: 0 };
		if (request.headers.range) entry.range = request.headers.range;
		site.log.push(entry);
		response.on("close", () => response.writableFinished || (entry.left = true)); // the browser hung up
		try {
			const parts = [];
			for await (const part of request) parts.push(part);
			const body = Buffer.concat(parts);
			if (body.length) Object.assign(entry, { sent: body.toString(), sentType: request.headers["content-type"] });
			const fault = site.fault?.(entry, request.headers) ?? {};
			if (site.delay) await sleep(site.delay);
			if (typeof fault.wait == "number") await sleep(fault.wait);
			else await fault.wait;
			if (fault.lose == "request") return response.destroy();
			if (fault.live) return await fault.live(response, request);
			const scripts = /application\/xml/.test(request.headers.accept) && site.inject;
			let answer = to ? await forward(request, body, scripts) : file(decodeURIComponent(url.pathname), !fault.change && /gzip/.test(request.headers["accept-encoding"]), scripts);
			if (fault.lose == "answer") return response.destroy();
			if (fault.status) answer = { status: fault.status, type: "text/plain", body: Buffer.from("made to fail") };
			if (fault.page) answer = { status: fault.status ?? 200, type: types[".html"], body: Buffer.from(scripts ? add(scripts, fault.page) : fault.page) };
			if (fault.change) {
				const { "content-encoding": zipped, ...headers } = answer.headers ?? {};
				answer = { ...answer, headers: answer.headers && headers, tag: undefined, body: fault.change(zipped ? gunzipSync(answer.body) : answer.body) };
			}
			await send(request, response, entry, answer, fault);
		} catch (e) {
			entry.error = e.message;
			response.destroy();
		}
	});
	// A check can take over connections for a WebSocket. See sockets.
	const open = new Set();
	server.on("upgrade", (request, socket) => {
		open.add(socket.on("close", () => open.delete(socket)).on("error", () => {}));
		if (site.socket) site.socket(request, socket);
		else socket.destroy();
	});
	await new Promise((done) => server.listen(0, "127.0.0.1", done));
	site.origin = "http://127.0.0.1:" + server.address().port;
	site.url = site.origin + base;
	sites.set(site.origin, site);
	site.close = () => {
		sites.delete(site.origin);
		server.close();
		server.closeAllConnections();
		for (const socket of open) socket.destroy();
	};
	return site;
}
