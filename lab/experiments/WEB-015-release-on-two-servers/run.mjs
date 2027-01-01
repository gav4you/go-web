// Lets visitors open a page while its new version is on one of two servers, and says what they see. Others come when
// all servers have the new version, but nginx stands in front and still remembers what the old one said. It ends with 3
// when the browser isn't here.
//
//	node run.mjs SITES.json chrome|firefox [PROGRAM]
//
// It prints JSON with an answer for each visitor.
import { spawn } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { dirname, join } from "node:path";
import { chrome, Missing, sleep } from "../WEB-002-ordinary-pages/chrome.mjs";
import { share } from "../WEB-002-ordinary-pages/share.mjs";
import { webdriver } from "../WEB-002-ordinary-pages/webdriver.mjs";

const [, , sitesFile, kind, path] = process.argv;
const { old, fresh, visitors } = JSON.parse(readFileSync(sitesFile, "utf8"));

// The same page by hand. Its files have the version in their names, too, and the new server also has the old ones.
const byHand = (site, version, versions) => {
	site["/hand"] = `<!doctype html><html lang="en"><meta charset="utf-8"><title>Shop</title><link rel="stylesheet" href="/style.css">
<button id="count">One more</button> <span id="number"></span><button id="send">Order</button><p id="status"></p>
<script type="module" src="/hand/page-${version}.js"></script>`;
	for (const v of versions) {
		site[`/hand/page-${v}.js`] = `let n = 0;
document.getElementById("count").onclick = () => (document.getElementById("number").textContent = ++n);
document.getElementById("send").onclick = () => import("/hand/send-${v}.js").then((m) => m.send());`;
		site[`/hand/send-${v}.js`] = `export const send = () => (document.getElementById("status").textContent = "Done");`;
	}
};
byHand(old, 1, [1]);
byHand(fresh, 2, [1, 2]);

// chance gives a number from 0 to 1 that depends on nothing but its arguments, so that every run asks the same.
const chance = (...parts) => {
	let h = 2166136261;
	for (const c of parts.join("/")) h = Math.imul(h ^ c.charCodeAt(0), 16777619);
	for (const s of [15, 13, 16]) h = Math.imul(h ^ (h >>> s), 2246822519);
	return (h >>> 0) / 4294967296;
};

let visitor; // who is there now, and how often they asked for each file
let release; // or the files that somebody has asked for since the release began
const kinds = { js: "text/javascript", css: "text/css", json: "application/json" };
const server = createServer((request, response) => {
	const { pathname } = new URL(request.url, "http://localhost");
	const file = /^\/(static|hand)\/./.test(pathname);
	let site;
	if (release) {
		// Every server has the new version. Only the first question for each file still came to an old one.
		site = file && !release.has(pathname) ? old : fresh;
		release.add(pathname);
	} else {
		const n = (visitor.asked[pathname] = (visitor.asked[pathname] || 0) + 1);
		site = chance(visitor.number, visitor.part, pathname.replace(/[0-9a-f]{16}/, ""), n) < visitor.part ? fresh : old;
	}
	const body = site[pathname];
	// What the platform's server says about how long a file can be kept, and about one that isn't there. A server for
	// files that somebody writes by hand says nothing about the second.
	const missing = pathname.startsWith("/static/") ? fresh.missing : "";
	const rule = !file || !release ? "no-store" : body == undefined ? missing : fresh.found;
	response.writeHead(body == undefined ? 404 : 200, {
		"Content-Type": `${body == undefined ? "text/plain" : kinds[pathname.split(".")[1]] || "text/html"}; charset=utf-8`,
		...(rule && { "Cache-Control": rule }),
	});
	response.end(body ?? "404 page not found");
});

// front starts nginx in front of the server. It keeps the files, as the services do that give out websites from
// computers all over the world. How long is from the example in its manual, for the directive proxy_cache_valid. Some
// services leave out what stands behind the ? of an address, such as CloudFront with its policy CachingOptimized.
const front = async (to, remembers) => {
	const spare = createServer();
	const port = await new Promise((yes) => spare.listen(0, "127.0.0.1", () => yes(spare.address().port)));
	await new Promise((yes) => spare.close(yes));
	const dir = mkdtempSync(join(dirname(sitesFile), "nginx-"));
	writeFileSync(join(dir, "nginx.conf"), `daemon off;
master_process off;
pid nginx.pid;
events {}
http {
	access_log off;
	client_body_temp_path body;
	fastcgi_temp_path fastcgi;
	proxy_temp_path proxy;
	scgi_temp_path scgi;
	uwsgi_temp_path uwsgi;
	proxy_cache_path cache keys_zone=files:1m;
	server {
		listen 127.0.0.1:${port};
		location / {
			proxy_pass http://127.0.0.1:${to};
			proxy_cache files;
			proxy_cache_key $scheme$proxy_host${remembers == "all" ? "$request_uri" : "$uri"};
			proxy_cache_valid 200 302 10m;
			proxy_cache_valid 404      1m;
		}
	}
}
`);
	const child = spawn("nginx", ["-e", "stderr", "-p", dir, "-c", join(dir, "nginx.conf")], { stdio: ["ignore", "ignore", "inherit"] });
	process.on("exit", () => child.kill());
	const failed = new Promise((_, no) => {
		child.on("error", no);
		child.on("exit", (status) => no(Error("nginx ended with " + status)));
	});
	const url = `http://127.0.0.1:${port}/`;
	const answers = async () => {
		for (const end = Date.now() + 10000; Date.now() < end; await sleep(50)) if (await fetch(url).then((r) => r.ok, () => false)) return;
		throw Error("nginx doesn't answer");
	};
	await Promise.race([answers(), failed]);
	failed.catch(() => {});
	return { url, stop: () => child.kill() };
};

// seen is what somebody sees: the message that a part is missing, or what the page's code says.
const seen = `(() => {
	for (const id of ["goweb-waiting", "goweb-stopped"]) {
		const e = document.getElementById(id);
		if (e && e.offsetHeight > 9 && getComputedStyle(e).visibility == "visible") return "Sorry";
	}
	return document.getElementById("status")?.textContent || "";
})()`;

// look waits for the page to work or to say that something is wrong.
const look = async (t, works, seconds) => {
	for (const end = Date.now() + seconds * 1000; Date.now() < end; await sleep(30)) {
		const text = String(await t.run(seen).catch(() => ""));
		if (text.startsWith("Sorry")) return "told";
		if (await works(text)) return "works";
	}
	return "SILENT";
};

const visit = async ({ number, part, page, behind }, address = server.url) => {
	visitor = { number, part, asked: {} };
	const hand = page == "/hand";
	const t = await browser.tab();
	const open = async () => {
		await t.start(address + page.slice(1));
		await t.until("location.href != 'about:blank' && document.readyState == 'complete'", 10000);
	};
	const opens = async () => {
		await t.run("document.getElementById('count')?.click()").catch(() => {});
		return Number(await t.run("document.getElementById('number')?.textContent").catch(() => "")) > 0;
	};
	const press = () => t.run("document.getElementById('send').click()");
	const answer = { part, page, behind };
	await open();
	answer.opened = await look(t, opens, hand ? 2 : 25);
	// It takes a minute until nginx forgets what the old server said, and nobody waits for that here.
	if (behind && answer.opened != "works") return await t.close(), answer;
	// Whoever reads that a part is missing loads the page again.
	for (answer.loads = 1; answer.loads < 30 && !(await opens()); answer.loads++) await open(), await look(t, opens, hand ? 2 : 25);
	await press();
	answer.sent = await look(t, async (text) => text.startsWith("Done"), hand ? 1 : 25);
	for (answer.presses = 1; answer.presses < 30 && !String(await t.run(seen)).startsWith("Done"); answer.presses++) await press(), await look(t, async (text) => text.startsWith("Done"), 1);
	await t.close();
	return answer;
};

// after lets ten visitors come one after the other when a release is over.
const after = async ({ page, behind }) => {
	const visits = [];
	release = new Set();
	try {
		const service = await front(server.address().port, behind);
		for (let number = 1; number <= 10; number++) visits.push(await visit({ number, part: 1, page, behind }, service.url));
		service.stop();
	} catch (e) {
		if (e.code != "ENOENT" || process.env.CI) throw e; // otherwise, nginx isn't here
	}
	release = undefined;
	return visits;
};

let browser;
const start = async () => {
	await new Promise((yes) => server.listen(0, "127.0.0.1", yes));
	server.url = `http://127.0.0.1:${server.address().port}/`;
	browser = await (kind == "chrome" ? chrome(path) : webdriver(kind, path));
	return { name: browser.name, answer: (item) => (item.behind ? after(item) : visit(item)), close: () => browser.close() };
};

const list = [{ page: "/", behind: "all" }, { page: "/", behind: "path" }, { page: "/hand", behind: "all" }];
for (const part of [0, 0.25, 0.5, 0.75, 1]) for (const page of ["/", "/hand"]) for (let number = 1; number <= (part % 1 ? visitors : 5); number++) list.push({ number, part, page });
const { name, answers } = await share(list, 8, start).catch((e) => {
	if (!(e instanceof Missing)) throw e;
	console.log(e.message);
	process.exit(3);
});
// Without the callback, the end of a long text can get lost.
process.stdout.write(JSON.stringify({ name, answers: answers.flat() }), () => process.exit(0));
