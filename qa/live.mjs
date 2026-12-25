// Checks the site at the address where people find it, or a folder before it is
// published there.
//
//	node live.mjs --manifest FILE --url https://name.github.io/
//	node live.mjs --manifest FILE --dir FOLDER
//
// FILE is the manifest that goweb export wrote next to the site, and FOLDER holds
// what GitHub Pages serves below the name of the repository. WebAssembly is taken
// away before the pages run, and they may only ask for files of the release.
import { createHash } from "node:crypto";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { parseArgs } from "node:util";
import { eventually, is, launch, match, ok, pause, platform, plays, run, says, Test, until } from "./lib.mjs";
import { serve } from "./server.mjs";

const { values: flags } = parseArgs({
	options: {
		browser: { type: "string", default: "chromium" },
		manifest: { type: "string" },
		url: { type: "string" },
		dir: { type: "string" },
		out: { type: "string", default: join(platform, "out", "live") },
	},
});
const manifest = JSON.parse(readFileSync(flags.manifest));
const out = resolve(flags.out);
mkdirSync(out, { recursive: true });
const replay = join(out, process.platform == "win32" ? "replay.exe" : "replay");
await run("go", "build", "-o", replay, "./internal/replay");
const t = new Test({ browser: await launch(flags.browser), name: flags.browser, out, replay });
const [top] = /^\/([^/]+\/)?/.exec(manifest.base);
const origin = flags.dir ? (await serve({ dir: resolve(flags.dir), base: top })).origin : new URL(flags.url).origin;
const base = origin + manifest.base;

const kinds = { css: "text/css", html: "text/html", js: "text/javascript", json: "application/json", mp4: "video/mp4", svg: "image/svg+xml", vtt: "text/vtt", webm: "video/webm", webp: "image/webp" };
// Keys and tokens of well-known services, private keys, folders of the computer
// that built the site, and mail addresses.
const secret = /gh[pousr]_\w{30}|github_pat_\w{20}|AKIA[0-9A-Z]{16}|xox[abpr]-\w{8}|sk-[\w-]{20}|-----BEGIN|\/(home|Users|workspace|root)\/|[A-Z]:\\\\|\w@[\w-]+\.\w/;

const files = async () => {
	const headers = new Set();
	let bytes = 0;
	await Promise.all(
		manifest.files.map(async (file) => {
			const answer = await fetch(origin + file.url);
			ok(answer.ok, `${file.url}: HTTP ${answer.status}`);
			const body = Buffer.from(await answer.arrayBuffer());
			is(createHash("sha256").update(body).digest("hex"), file.sha256, "the digest of " + file.url);
			const kind = file.url.split(".").at(-1);
			const type = answer.headers.get("content-type")?.replace("application/javascript", "text/javascript");
			match(type, RegExp("^" + (kinds[kind] ?? "text/html").replace("+", "\\+")), "the type of " + file.url);
			if (!/video|image\/webp/.test(type)) ok(!secret.test(body), "something private in " + file.url);
			headers.add(answer.headers.get("cache-control"));
			bytes += body.length;
		}),
	);
	return { release: manifest.release, files: manifest.files.length, bytes, cache: [...headers] };
};

/** A browser profile that records every step of the pages, and what they ask for. */
const watched = async () => {
	const asked = [];
	const context = await t.profile({ record: true, scripts: [() => delete globalThis.WebAssembly] });
	context.on("request", (r) => /^http/.test(r.url()) && asked.push(r.method() + " " + r.url()));
	// Pages only report their steps when they are told to.
	const page = (url) => url.href.startsWith(base) && url.pathname.endsWith("/");
	await context.route(page, async (route) => {
		const response = await route.fetch();
		const body = (await response.text()).replace('id="goweb">{', 'id="goweb">{"trace":true,');
		return route.fulfill({ response, body });
	});
	return { context, asked };
};

const search = async () => {
	const { context, asked } = await watched();
	const page = await t.page(context, base);
	is(await page.evaluate(() => typeof WebAssembly), "undefined", "WebAssembly");
	// Control: a page that needs it would fail here.
	is(await page.evaluate(() => WebAssembly.instantiate(Uint8Array.of(0, 97, 115, 109, 1, 0, 0, 0)).then(() => "runs")).catch(() => "fails"), "fails", "a program in WebAssembly");
	const before = asked.length;
	await page.locator("#query").pressSequentially("moon", { delay: 30 });
	await says(page, "count", /^\d+ courses?$/);
	const first = asked.slice(before);
	for (const [query, lang] of [["mo", ""], ["", "he"], ["גשר", "he"], ["גשר", "en"], ["SOUND", ""], ["nothing like this", ""], ["", ""], ["why", "en"]]) {
		await page.fill("#query", query);
		await page.selectOption("#lang", lang);
	}
	const steps = await page.evaluate(() => globalThis.gowebSteps);
	await t.replay(t.save("search", { page: "home", steps }));
	await page.click("#link-0");
	await until(page, "opening the course", () => document.getElementById("play"));
	return { steps: steps.length, first: first.map((x) => x.slice(4 + base.length)), asked };
};

const lesson = async () => {
	const { context, asked } = await watched();
	let page = await t.page(context, base + "course/1/");
	await page.click("#play");
	await plays(page, 2.2);
	await pause(page);
	const one = t.save("first-visit", { page: "lesson", steps: await page.evaluate(() => globalThis.gowebSteps) });
	await page.reload();
	await says(page, "play", /^Continue from 0:0[2-9]$/);
	await page.click("#play");
	await plays(page, 2.5);
	const two = t.save("second-visit", { page: "lesson", steps: await page.evaluate(() => globalThis.gowebSteps) });
	await t.replay(one, two);
	page = await t.page(context, base + "course/2/");
	return { title: await page.title(), asked };
};

const missing = async () => {
	const page = await (await t.profile()).newPage();
	const answer = await page.goto(base + "course/12345/");
	is(answer.status(), 404, "the status of an address that doesn't exist");
	await page.click("main a");
	await until(page, "opening the home page", () => document.getElementById("query"));
	is(await page.url(), base, "the way back");
	return {};
};

// A new release can take a while to reach every server of GitHub Pages.
const release = async () => (await (await fetch(base + "release.json?" + Math.random())).json().catch(() => ({}))).release;
await eventually(`release ${manifest.release} at ${base}`, async () => (await release()) == manifest.release, flags.dir ? 1000 : 300000);

const known = new Set(manifest.files.flatMap(({ url }) => [origin + url, origin + url.replace(/index\.html$/, "")]));
const report = { url: base, browser: `${flags.browser} ${t.world.browser.version()}`, date: new Date().toISOString(), checks: {} };
let failed = 0;
await Promise.all(
	Object.entries({ files, search, lesson, missing }).map(async ([name, check]) => {
		try {
			const { asked, ...notes } = await check();
			const strange = (asked ?? []).filter((x) => !x.startsWith("GET ") || !known.has(x.slice(4)));
			is(strange, [], "requests for something else");
			report.checks[name] = { result: "passed", ...notes };
		} catch (e) {
			failed++;
			report.checks[name] = { result: "failed", why: e.message.slice(0, 1500) };
		}
		console.log(name, JSON.stringify(report.checks[name]));
	}),
);
writeFileSync(join(out, "live.json"), JSON.stringify(report, null, "\t") + "\n");
await t.end();
await t.world.browser.close();
process.exit(failed ? 1 : 0);
