// Pages that open without a connection, see Page.Offline in package pages.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { isDeepStrictEqual } from "node:util";
import { eventually, is, match, sleep, until } from "../lib.mjs";
import { block } from "./canvas.mjs";

const style = "@font-face { font-family: Block; src: url(/block.ttf); } body { outline: 2px solid rgb(1, 2, 3); background-image: url(/back.svg); font-family: Block; }";
const picture = (size) => `<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}"/>`;

const sprite = '<svg xmlns="http://www.w3.org/2000/svg"><rect id="a" width="9" height="9"/></svg>';

/** The HTML of a small page, with a style sheet and pictures. */
const html = (site, name, title = "") =>
	readFileSync(join(site.dir, "parts", name, "index.html"), "utf8")
		.replace("Translation checks", title)
		.replace("</title>", '</title>\n<link rel="stylesheet" href="/shop.css">')
		.replace('<p id="out"', '<img id="logo" src="/logo.svg" alt=""><svg width="9" height="9"><use id="sprite" href="/sprite.svg#a"/></svg>\n<p id="out"');
const failed = "<!doctype html><title>made to fail</title>";
const without = (page) => page.replace(/<script async id="goweb-offline".*<\/script>/, "");

/** A website with a page in the folder shop. While site.gone is true, nobody can reach
 * it, and a question for site.still gets no answer at all. site.answers can answer something
 * else, as fault in server.mjs. */
const shop = async (t, title = "one") => {
	const site = await t.site("conform", { base: "/" });
	const other = await t.site("conform", { base: "/" });
	other.extra["/"] = "<!doctype html><title>Another website</title>";
	site.away = other.url;
	site.other = other;
	site.maxAge = 0;
	Object.assign(site.extra, { "/shop.css": style, "/block.ttf": block, "/back.svg": picture(5), "/logo.svg": picture(17), "/sprite.svg": sprite, "/shop/": html(site, "Kept", title) });
	site.fault = (entry, headers) => {
		entry.cookie = headers.cookie;
		entry.referer = headers.referer;
		entry.for = headers["sec-fetch-dest"];
		// Only the worker asks this way.
		entry.copies = headers.accept == "text/html";
		if (site.gone) return entry.path == site.still ? { wait: new Promise(() => {}) } : { lose: "request" };
		// A browser without a driver needs its script in the copy, too.
		if (entry.copies) headers.accept += ",application/xml";
		return site.answers?.(entry, headers);
	};
	return site;
};

/** Writes down what the worker answers when it has done its work for the page. */
const hears = () => {
	globalThis.heard = [];
	const Channel = MessageChannel;
	globalThis.MessageChannel = function () {
		const channel = new Channel();
		channel.port1.addEventListener("message", (e) => heard.push(e.data));
		return channel;
	};
};
const profile = (t, more) => t.profile({ scripts: [hears], keeps: true, ...more }); // WebKit forgets what it keeps otherwise
/** Whether the browser asks the server again for a file that it may have. */
const forgets = (t) => /^(webkit|safari)$/.test(t.world.name);
const runs = (page) => until(page, "the page's code", () => document.getElementById("goweb")?.dataset.run != undefined);
/** Opens an address of the website, and comes from another website. */
const visit = async (page, site, path = "shop/") => {
	// Chrome on a slow phone can still be on its way to its own page for an error from before.
	await page.goto(site.away).catch((e) => (/chrome-error/.test(e.message) ? page.goto(site.away) : Promise.reject(e)));
	await page.goto(site.url + path);
};
/** Does the same, and waits until the worker has kept the page. Returns what it said. */
const visited = async (page, site, path) => {
	await visit(page, site, path);
	await until(page, "the worker's answer", () => heard.length > 0);
	return page.evaluate(() => heard.join("|"));
};
/** What the browser keeps of this website: the addresses of pages and of files, and
 * whether there is a worker. An empty store is nothing: Chrome 85 opens one again that has
 * gone, for what it has made of a script from it. */
const state = (page) =>
	page.evaluate(async () => {
		const addresses = async (of) => {
			const list = [];
			for (const name of await caches.keys()) if (name.startsWith("goweb-offline-" + of)) for (const { url } of await (await caches.open(name)).keys()) list.push(url.slice(location.origin.length));
			return list.sort();
		};
		return { pages: await addresses("pages"), files: await addresses("files"), worker: !!(await navigator.serviceWorker.getRegistration()) };
	});
/** Makes all that the browser keeps some hours older. */
const later = (page, hours = 1) =>
	page.evaluate(async (hours) => {
		for (const name of await caches.keys()) {
			const store = await caches.open(name);
			for (const request of await store.keys()) {
				const kept = await store.match(request);
				if (!kept) continue; // the worker has just taken it away
				const headers = new Headers(kept.headers);
				headers.set("goweb-time", headers.get("goweb-time") - hours * 3600000);
				await store.put(request, new Response(await kept.blob(), { headers }));
			}
		}
	}, hours);
/** Waits up to ten seconds until the browser keeps what it should. of picks something out
 * of its state. */
const keeps = async (page, want, what, of = (kept) => kept) => {
	let now;
	for (const end = performance.now() + 10000; ; await sleep(50)) {
		now = of(await state(page));
		if (isDeepStrictEqual(now, want) || performance.now() > end) return is(now, want, what);
	}
};
const sums = (page) => until(page, "the result of the job", () => document.getElementById("out").textContent == "799980000");
const nothing = { pages: [], files: [], worker: false };
const fixed = /-[0-9a-f]{16}\.js$/;
const code = ["page", "page-constructor", "page-twin", "page-twin"];
/** The names of files, without the digests in them. */
const names = (files) => files.map((file) => file.split("?")[0].split("/").pop().replace(fixed, "")).sort();
/** Uses all of the code that comes later. */
const works = async (page) => {
	for (const [id, says] of [["#button", "one: the first twin"], ["#press", "two: the second twin"], ["#none", "three: constructor"]]) {
		await page.click(id);
		await until(page, says, (says) => document.getElementById("out").textContent.includes(says), says);
	}
};
/** What somebody sees of a page: its title, style, pictures and font, and whether it says
 * that it's a copy. */
const looks = (page) =>
	page.evaluate(async () => [
		document.title,
		getComputedStyle(document.body).outlineColor,
		document.getElementById("logo").naturalWidth,
		document.getElementById("sprite").getBoundingClientRect().width,
		await (async () => {
			const t = performance.now();
			let why = "none";
			const got = await document.fonts.load("20px Block").catch((e) => ((why = String(e)), []));
			if (got.length) return got.length;
			const at = performance.now() - t;
			const kept = [];
			for (const name of await caches.keys()) for (const r of await (await caches.open(name)).keys()) kept.push(r.url);
			const first = await fetch("/block.ttf").then((r) => r.status, String);
			await new Promise((done) => setTimeout(done, 3000));
			const later = (await document.fonts.load("20px Block").catch((e) => String(e))).length;
			return [why, at, [...document.fonts].map((x) => x.status), kept, first, later, performance.getEntriesByType("resource").map((x) => [x.name, x.startTime, x.duration])];
		})(),
		!!document.documentElement.dataset.offline,
	]);
const like = (title, copy, width = 17) => [title, "rgb(1, 2, 3)", width, 9, 1, copy];
const pictures = ["back.svg", "block.ttf", "logo.svg", "sprite.svg"];

// What stands behind script-src 'nonce-…', and whether a worker may start.
const rules = [
	["", false],
	["'self'", true],
	["'strict-dynamic'", true],
	["; worker-src 'self'", true],
	["; worker-src 'none'", false],
	["'self'; require-trusted-types-for 'script'; trusted-types goweb goweb-first goweb-offline", true],
	["'self'; require-trusted-types-for 'script'; trusted-types goweb goweb-first", false],
];

// What stands before the title of a page.
const beginnings = {
	"an ordinary page": '<!doctype html>\n<html lang="de" class="a b">\n<head>\n<meta charset="utf-8">\n',
	"a page without elements for its parts": "<!DOCTYPE html>\n<meta charset=utf-8>\n",
	"a page that begins with a comment": '<!-- <html> -->\n<!-- and more -->\n<!DocType HTML>\n<!-- one more --><html lang="fr"><head>',
	"a page with an old doctype": '<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd">\n<html xmlns="http://www.w3.org/1999/xhtml">\n<head>',
	"a page without a doctype": '<html lang="en">\n<head>\n',
	"a page with comments for old browsers": '<!doctype html>\n<!--[if IE 8]><html class="ie" lang="en"><![endif]-->\n<!--[if !IE]><!--><html class="no-ie" lang="en"><!--<![endif]-->\n<head>',
};

export default [
	{
		id: "offline-open",
		area: "Delivery",
		name: "Whoever has opened a page once can open it again without a connection, with its style, pictures and all of its code, and then with a connection as it is now",
		run: async (t) => {
			const site = await shop(t);
			const page = await (await profile(t)).newPage();
			is(await visited(page, site), "", "what speaks against keeping the page");
			is(await page.evaluate(() => qa.problems), [], "the console");
			const kept = await state(page);
			is([kept.pages, names(kept.files), kept.worker], [["/shop/"], [...pictures, "offline.js", ...code, "shop.css"].sort(), true], "what the browser keeps");
			site.gone = true;
			site.log.length = 0;
			await visit(page, site, "shop/#here");
			await runs(page);
			await works(page);
			is(await looks(page), like("one", true), "the page without a connection");
			match(await page.evaluate(() => document.documentElement.dataset.offline), /^20\d\d-\d\d-\d\dT[\d:.]+Z$/, "the time of the copy");
			is(site.log.filter((e) => fixed.test(e.path)).length, 0, "requests for files that never change");
			const [says, time] = await page.evaluate(() => [qa.problems.filter((x) => x.startsWith("goweb: ")), document.documentElement.dataset.offline]);
			is(says, ["goweb: the server can't be reached, so this is the page as it was at " + time], "the console of a copy");

			site.gone = false;
			site.extra["/shop/"] = html(site, "Kept", "two");
			site.log.length = 0;
			is(await visited(page, site), "", "what speaks against keeping the page");
			// WebKit often has nothing on the disk here, so the server hears each question for the browser's own file.
			const most = forgets(t) ? 2 : 1;
			for (const file of [...pictures, "shop.css"]) is(site.log.filter((e) => e.path == "/" + file).length <= most, true, `whether the worker leaves ${file} alone, because it has that already`);
			is(site.log.filter((e) => fixed.test(e.path)).length, 0, "requests for page code that the browser keeps");
			is(await looks(page), like("two", false), "the page with a connection");
			site.gone = true;
			await visit(page, site);
			is(await looks(page), like("two", true), "the page without a connection, after the second visit");
			// In Safari, a question to a server that's gone sometimes has no answer for more than a minute.
			site.still = "/block.ttf";
			await visit(page, site);
			is(await looks(page), like("two", true), "the page without a connection, when nobody says so for its font");
			site.still = undefined;

			// A page that isn't kept gets its code as before, and at the first try.
			site.gone = false;
			site.log.length = 0;
			await visit(page, site, "parts/Elements/");
			await runs(page);
			is(site.log.filter(({ path }) => /\.js\?/.test(path)).length, 0, "requests for page code that are made once more");

			// Jobs run beside the page, from a file of their own.
			site.gone = false;
			site.extra["/shop/job/"] = html(site, "KeptJob", "job");
			is(await visited(page, site, "shop/job/"), "", "what speaks against keeping a page with a job");
			await sums(page); // when a page is left while its jobs begin, Firefox 79 never finishes the next one
			site.gone = true;
			await visit(page, site, "shop/job/");
			await sums(page);

			// A page without page code only has the script, and that can come late.
			site.gone = false;
			site.extra["/shop/plain/"] = '<!doctype html>\n<title>plain</title>\n<link rel="stylesheet" href="/shop.css">\n<script async id="goweb-offline" src="/offline.js"></script>';
			is(await visited(page, site, "shop/plain/"), "", "what speaks against keeping a page without page code");
			site.gone = true;
			await visit(page, site, "shop/plain/");
			is(await page.evaluate(() => [document.title, getComputedStyle(document.body).outlineColor, !!document.documentElement.dataset.offline]), ["plain", "rgb(1, 2, 3)", true], "a page without page code, without a connection");
		},
	},
	{
		id: "offline-first",
		area: "Delivery",
		name: "On the first visit, the service worker and a job of the page begin at the same time, and none waits for the other",
		run: async (t) => {
			// In Firefox, both waited for a minute in one of ten visits.
			const page = await (await profile(t)).newPage();
			for (let i = 0; i < 20; i++) {
				const site = await shop(t);
				site.extra["/shop/"] = html(site, "KeptJob", "job");
				is(await visited(page, site), "", "what speaks against keeping the page");
				await sums(page);
			}
		},
	},
	{
		id: "offline-html",
		area: "Delivery",
		name: `The copy of a page says so in its html element, and looks the same otherwise, in ${Object.keys(beginnings).length} ways to begin a page`,
		run: async (t) => {
			const page = await (await profile(t)).newPage();
			const site = await shop(t);
			// The script of the second and third is as minifiers and other templates write it.
			const seen = () =>
				page.evaluate(() => {
					const { dataset, attributes, children } = document.documentElement;
					return [document.compatMode, [...attributes].filter(({ name }) => name != "data-offline").map(({ name, value }) => name + "=" + value).sort(), [...children].map((x) => x.localName), !!dataset.offline, document.title];
				});
			const ordinary = site.extra["/shop/"];
			for (const [i, [what, begins]] of Object.entries(beginnings).entries()) {
				site.gone = false;
				const script = ['id="goweb-offline" src="/offline.js"', "id=goweb-offline src=/offline.js", "src='/offline.js' id='goweb-offline'"];
				site.extra["/shop/"] = ordinary.replace(/^[^]*?<title>/, () => begins + "<title>").replace(script[0], script[i % 3]);
				is(await visited(page, site), "", "what speaks against keeping " + what);
				const [mode, attributes, children, copy, title] = await seen();
				// Without such a driver, the scripts of the test stand before the doctype.
				if (page.waitForEvent) is(mode, /without a doctype/.test(what) ? "BackCompat" : "CSS1Compat", "the mode of " + what);
				site.gone = true;
				await visit(page, site);
				is([await seen(), copy], [[mode, attributes, children, true, title], false], "the copy of " + what);
			}
		},
	},
	{
		id: "offline-tabs",
		area: "Delivery",
		name: "Pages that open in several tabs at the same time are all kept, also next to one that can't be, and what one tab leaves behind goes when the others are closed",
		run: async (t) => {
			for (let round = 0; round < 3; round++) {
				const site = await shop(t);
				site.extra["/shop/two/"] = html(site, "KeptNew", "two");
				site.extra["/shop/three/"] = html(site, "Kept", "three");
				site.answers = ({ path }) => path == "/shop/three/" && { headers: { "Cache-Control": "no-store" } };
				const context = await profile(t);
				const tabs = [];
				for (let i = 0; i < 4; i++) tabs.push(await context.newPage());
				const paths = ["shop/three/", "shop/", "shop/two/", "shop/"];
				if (round) paths.reverse();
				const said = [];
				for (const [i, page] of tabs.entries()) {
					said.push(visited(page, site, paths[i]));
					// Safari's driver does one thing after the other.
					if (t.world.name == "safari") await said[i];
				}
				const want = ["", 'without cookies, the server says "Cache-Control: no-store"'];
				is(await Promise.all(said), paths.map((path) => want[+/three/.test(path)]), "what the worker says to each tab");
				await sleep(200);
				is(await state(tabs[0]).then(({ pages, worker }) => [pages, worker]), [["/shop/", "/shop/two/"], true], "what the browser keeps");
				site.gone = true;
				for (const [i, path] of ["shop/two/", "shop/"].entries()) {
					await visit(tabs[i], site, path);
					await runs(tabs[i]);
					is(await looks(tabs[i]), like(["two", "one"][i], true), path + " without a connection");
				}
				for (const page of tabs) await page.close();
			}

			// The last page goes while another tab is open. So the worker stays until the next visit.
			const site = await shop(t);
			const context = await profile(t);
			const other = await context.newPage();
			await visit(other, site, "parts/Elements/");
			const page = await context.newPage();
			site.answers = (e) => e.path == "/shop/" && { headers: { "Cache-Control": "no-store" } };
			for (const [what, worker] of [["while another tab is open", true], ["when it's closed", false]]) {
				is(await visited(page, site), 'without cookies, the server says "Cache-Control: no-store"', "what the worker says");
				await sleep(200);
				await keeps(page, [[], [], worker], "what the browser keeps " + what, ({ pages, files, worker }) => [pages, files, worker]);
				if (worker) await other.close();
			}
		},
	},
	{
		id: "offline-cached",
		area: "Delivery",
		name: "The copy has all files of the page, too, when the browser still has them from another page or from the last visit, and doesn't say so",
		run: async (t) => {
			const files = [...pictures, "offline.js", ...code, "shop.css", "deep.css", "deep.svg", "inline.svg", "button.svg", "sharp.svg"].sort();
			for (const [what, first] of [["the last visit", "shop/"], ["a page that isn't kept", "shop/other/"]]) {
				const site = await shop(t);
				const context = await profile(t);
				const page = await context.newPage();
				site.maxAge = 600;
				site.answers = ({ path }) => path.startsWith("/shop/") && { headers: { "Cache-Control": "no-cache" } };
				site.extra["/shop.css"] = '@import "/css/deep.css";' + site.extra["/shop.css"];
				site.extra["/css/deep.css"] = "#button { background-image: url( 'deep.svg' ); } .nobody { background: url(/never.svg) }";
				for (const name of ["css/deep", "inline", "button", "sharp"]) site.extra[`/${name}.svg`] = picture(7);
				site.extra["/shop/"] = site.extra["/shop/"].replace('<img id="logo"', '<style>.nobody { background: url("http://") } #press { background: url("/inline.svg") }</style><input type="image" src="/button.svg?a=1&amp;b=2" alt=""><img srcset="/sharp.svg 1x" alt="">$&');
				site.extra["/shop/other/"] = without(site.extra["/shop/"]);
				if (first == "shop/") {
					is(await visited(page, site), "", "what speaks against keeping the page the first time");
					is(names((await state(page)).files), files, "the files after the first visit");
					// WebKit often keeps nothing on the disk here, so there the worker asks once more.
					const paths = site.log.map((e) => e.path).filter((path) => fixed.test(path));
					if (!forgets(t)) is(paths.sort(), [...new Set(paths)], "requests for page code at the first visit");
				} else {
					// This page stays open.
					const other = await context.newPage();
					await visit(other, site, first);
					await runs(other);
					is(await looks(other), like("one", false), "the other page");
				}
				is(await visited(page, site), "", "what speaks against keeping the page after " + what);
				await sleep(200);
				is(names((await state(page)).files), files, "the files after " + what);
				site.gone = true;
				await visit(page, site);
				await runs(page);
				is(await looks(page), like("one", true), "the page without a connection, after " + what);
				// WebKit asks the server for a file that it doesn't have, although "only-if-cached" forbids that.
				if (!forgets(t)) is(site.log.filter(({ path }) => path == "/never.svg").length, 0, "requests for a picture that a style names and the page doesn't show");
			}

			// The answer for a file says whether it has changed. If it doesn't, the new one comes
			// after a day. Safari's driver keeps nothing on the disk, so there it always does.
			const changed = await shop(t);
			let marks = {};
			changed.answers = ({ path }) => path == "/shop.css" && { headers: marks };
			const tab = await (await profile(t)).newPage();
			is(await visited(tab, changed), "", "what speaks against keeping a page before its style changes");
			for (const [what, color, more, hours, sees] of [
				["another length", "rgb(1, 2, 30)", {}, 0, "rgb(1, 2, 30)"],
				["the same length", "rgb(4, 5, 60)", {}, 0, "rgb(1, 2, 30)"],
				["the same length, a day later", "rgb(7, 8, 90)", {}, 25, "rgb(7, 8, 90)"],
				["the same length and an ETag", "rgb(1, 2, 60)", { ETag: '"a"' }, 0, "rgb(1, 2, 60)"],
				["the same length and another ETag", "rgb(1, 2, 70)", { ETag: '"b"' }, 0, "rgb(1, 2, 70)"],
				["the same length and a time", "rgb(1, 2, 80)", { "Last-Modified": "Wed, 30 Dec 2026 10:00:00 GMT" }, 0, "rgb(1, 2, 80)"],
				["the same length and a later time", "rgb(1, 2, 90)", { "Last-Modified": "Wed, 30 Dec 2026 11:00:00 GMT" }, 0, "rgb(1, 2, 90)"],
			]) {
				// On a Mac, WebKit still gives the worker the file from before, for up to a day.
				if (forgets(t) && !hours) continue;
				changed.gone = false;
				marks = more;
				changed.extra["/shop.css"] = style.replace("rgb(1, 2, 3)", color);
				await later(tab, hours);
				is(await visited(tab, changed), "", "what speaks against keeping a page with a style that has " + what);
				is((await looks(tab))[1], color, "the page with a style that has " + what);
				changed.gone = true;
				await visit(tab, changed);
				is((await looks(tab))[1], sees, "the copy of a page with a style that has " + what);
			}

			// These don't stand in the page's HTML, or not as files that it shows. The last two
			// are pictures that it doesn't show, or doesn't have.
			const site = await shop(t);
			const page = await (await profile(t)).newPage();
			const scripts = () => {
				for (const src of ["/late", "/early.js"]) document.head.append(Object.assign(document.createElement("script"), { src }));
				document.documentElement.style.backgroundImage = "url(/scripted)";
				new Image().src = "/drawn";
				new Worker("/worker.js");
				fetch("/data");
			};
			for (const name of ["late", "early.js", "worker.js"]) site.extra["/" + name] = `globalThis.${name.split(".")[0]} = "runs"`;
			site.extra["/data"] = "This page asks only once.";
			site.other.extra["/foreign.svg"] = picture(7);
			site.other.fault = () => ({ headers: { "Access-Control-Allow-Origin": "*" } });
			site.extra["/shop/next/"] = "<!doctype html><title>next</title>";
			const list = ["scripted", "drawn", "photo", "photo-2x.svg", "far.svg", "sizeless.svg", "icons.svg"];
			for (const name of list) site.extra["/" + name] = picture(7);
			site.extra["/icons.svg"] = sprite;
			site.extra["/sizeless.svg"] = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 9 9"/>';
			// The names of some don't say what they are.
			const types = { "/late": "text/javascript", "/scripted": "image/svg+xml", "/drawn": "image/svg+xml", "/photo": "image/svg+xml" };
			// Firefox refuses a service worker whose own file says Vary: *.
			site.answers = ({ path }) => (path == "/photo-2x.svg" ? { wait: 800 } : path != "/offline.js" && { headers: { Vary: "*", ...(types[path] && { "Content-Type": types[path] }) } });
			site.extra["/shop/"] =
				site.extra["/shop/"].replace("</title>", `$&<link rel="prefetch" href="/shop/next/"><link rel="preload" as="script" href="/early.js"><script>(${scripts})()</script>`) +
				`<img src="${site.away}foreign.svg" alt="">` +
				'<svg><image href="/photo"/><use href="/icons.svg?v=1#a"/></svg><img src="/photo?small" srcset="/photo-2x.svg 1x" alt=""><img src="/sizeless.svg" alt=""><img src="/missing.svg" alt=""><img src="/far.svg" loading="lazy" style="margin-top: 30000px" alt="">';
			is(await visited(page, site), "", "what speaks against keeping a page with files from scripts");
			const asks = forgets(t) ? ["far.svg", "photo"] : []; // see offline-open
			const once = (names) => [...new Set(names)].filter((name) => !asks.includes(name));
			is(once(names((await state(page)).files)), once([...pictures, "offline.js", ...code, "shop.css", "late", "early.js", "worker.js", ...list.filter((name) => name != "far.svg")].sort()), "the files that don't stand in the page's HTML");
			const asked = (some) => site.log.some(({ path }) => some.test(path));
			is([!forgets(t) && asked(/far|small/), asked(/missing/)], [false, true], "whether somebody has asked for a picture that the page doesn't show, or doesn't have");
			is(site.log.filter(({ path }) => path == "/data").length, 1, "requests for the page's data");
			is(site.other.log.filter(({ path }) => path == "/foreign.svg").length, 1, "requests for a picture from another website");
			site.gone = true;
			await visit(page, site);
			await until(page, "the scripts that a script brings", () => globalThis.late && globalThis.early);
			site.gone = false;
			// A page doesn't ask for the same files each time, and Firefox doesn't tell of all.
			site.extra["/shop/"] = site.extra["/shop/"].replace(/<script>.*?<\/script>/s, "");
			for (const [hours, stays] of [[1, true], [25, false]]) {
				await later(page, hours);
				site.log.length = 0;
				is(await visited(page, site), "", "what speaks against keeping the page without its script");
				// The page asks each time, because Vary: * doesn't let browsers use what they have.
				if (!forgets(t)) is(site.log.filter(({ path }) => path == "/photo").length, stays ? 1 : 2, `requests for a picture that the browser doesn't have after ${hours} hours`);
				await keeps(page, stays, `whether the browser still keeps a picture that a script has asked for ${hours} hours ago`, ({ files }) => files.includes("/drawn"));
			}
		},
	},
	{
		id: "offline-anybody",
		area: "Delivery",
		name: "What belongs to somebody who has signed in is never kept, nor what the server calls private. The console says why a page isn't kept",
		run: async (t) => {
			const context = await profile(t);
			const page = await context.newPage();
			const site = await shop(t);
			site.extra["/me.svg"] = picture(3);
			const personal = html(site, "Kept", "Ann").replace("<p id", '<img src="/me.svg" alt="">$&');
			site.answers = ({ path, cookie }) => {
				if (path == "/me.svg" && !cookie) return { status: 403 };
				if (path == "/shop/" && cookie) return { page: personal };
			};
			await visit(page, site, "parts/Elements/");
			await page.evaluate(() => void (document.cookie = "me=ann; path=/"));
			site.log.length = 0;
			is(await visited(page, site), "", "what speaks against keeping the page of somebody who has signed in");
			is(await page.evaluate(() => document.title), "Ann", "the page");
			is(site.log.filter((e) => e.copies).map((e) => [e.path, e.cookie]), [["/shop/", undefined]], "the worker's requests for pages, with their cookies");
			is(names((await state(page)).files), [...pictures, "offline.js", ...code, "shop.css"].sort(), "the files");
			site.gone = true;
			await visit(page, site);
			is(await looks(page), like("one", true), "the page without a connection");

			// The page gets the file, and the worker something else.
			const again = (path, answer) => {
				let asked = 0;
				return (e) => (path.test(e.path) && asked++ ? answer : undefined);
			};
			const login = (response) => response.writeHead(302, { Location: "/login/" }).end();
			for (const [what, answers, want] of [
				["a page that sends others to a login", (e) => e.copies && { live: login }, "without cookies, the server sends the browser to another address"],
				["a page that isn't there for others", (e) => e.copies && { status: 403 }, "without cookies, the server's answer is 403"],
				["a private page", (e) => e.path == "/shop/" && { headers: { "Cache-Control": "max-age=60, PRIVATE" } }, 'without cookies, the server says "Cache-Control: max-age=60, PRIVATE"'],
				["a page that nobody may keep", (e) => e.path == "/shop/" && { headers: { "Cache-Control": "no-store" } }, 'without cookies, the server says "Cache-Control: no-store"'],
				["a page that comes as a text", (e) => e.copies && { headers: { "Content-Type": "text/plain" } }, 'without cookies, the server says "Content-Type: text/plain"'],
				["a page that others get without Offline", (e) => e.copies && { page: without(html(site, "Kept")) }, "without cookies, the server gives a page that doesn't have Offline"],
				["a page whose code is missing", (e) => /constructor/.test(e.path) && { status: 404 }, /^the server's answer is missing or wrong, and the page needs http.*\/page-constructor-[0-9a-f]{16}\.js$/],
				["a page whose code comes changed", (e) => /constructor/.test(e.path) && { change: (code) => code + " " }, /^the server's answer is missing or wrong, and the page needs http.*\/page-constructor-[0-9a-f]{16}\.js$/],
				["a page whose first file is missing", again(/\/page-[0-9a-f]{16}\.js$/, { status: 404 }), /^the server's answer is missing or wrong, and the page needs http.*\/page-[0-9a-f]{16}\.js$/],
				["a page whose first file comes changed", again(/\/page-[0-9a-f]{16}\.js$/, { change: (code) => code + " " }), /^the server's answer is missing or wrong, and the page needs http.*\/page-[0-9a-f]{16}\.js$/],
				["a page whose code nobody may keep", (e) => /constructor/.test(e.path) && { headers: { "Cache-Control": "no-store" } }, /^the server says "Cache-Control: no-store", and the page needs http/],
			]) {
				const site = await shop(t);
				site.answers = answers;
				const said = await visited(page, site);
				(want.source ? match : is)(said, want, "what speaks against keeping " + what);
				is(await page.evaluate(() => qa.problems), ["goweb: this page won't open without a connection: " + said], "the console about " + what);
				await keeps(page, nothing, "what stays of " + what);
			}

			// The rest of what a page shows isn't worth so much that the page goes without it.
			const poor = await shop(t);
			poor.answers = ({ path }) => (path == "/logo.svg" ? { status: 404 } : path == "/back.svg" ? { headers: { "Cache-Control": "private" } } : undefined);
			is(await visited(page, poor), "", "what speaks against keeping a page with broken and private pictures");
			is(names((await state(page)).files), ["block.ttf", "offline.js", ...code, "shop.css", "sprite.svg"].sort(), "the files");
		},
	},
	{
		id: "offline-release",
		area: "Release",
		name: "A release while a page is open in another tab, or while there is no connection, leaves each page its own code, and a release at the wrong moment is kept at the next visit",
		run: async (t) => {
			// Another page stands for the new version. The server has nothing of the old one any more.
			const release = (site, title = "two") => {
				site.extra["/shop/"] = html(site, "KeptNew", title);
				site.answers = ({ path }) => path.startsWith("/parts/Kept/") && { status: 404 };
			};
			const older = (files) => names(files.filter((file) => file.startsWith("/parts/Kept/")));
			const newer = (files) => names(files.filter((file) => file.startsWith("/parts/KeptNew/")));
			const split = ({ pages, files }) => [pages, older(files), newer(files)];

			const tabs = await shop(t);
			const context = await profile(t);
			const old = await context.newPage();
			is(await visited(old, tabs), "", "what speaks against keeping the old page");
			release(tabs);
			const young = await context.newPage();
			is(await visited(young, tabs), "", "what speaks against keeping the new page");
			await sleep(200);
			is(split(await state(young)), [["/shop/"], code, ["page", "page-constructor", "page-twin"]], "what the browser keeps while the old page is open");
			// The new page has other files, and the old one stays open for a day.
			tabs.extra["/shop/"] = tabs.extra["/shop/"].replace("/logo.svg", "/new.svg");
			tabs.extra["/new.svg"] = picture(17);
			await later(young, 25);
			is(await visited(young, tabs), "", "what speaks against keeping the new page a day later");
			await keeps(young, [["/shop/"], code, ["page", "page-constructor", "page-twin"]], "what the browser keeps while the old page is open for a day", split);
			await keeps(young, [false, true], "whether the browser still keeps the old picture then, and the new one", ({ files }) => ["/logo.svg", "/new.svg"].map((file) => files.includes(file)));
			tabs.log.length = 0;
			await works(old);
			is(tabs.log.filter((e) => e.path.startsWith("/parts/Kept/")).length, 0, "requests for the old code");
			tabs.gone = true;
			await visit(young, tabs);
			is(await looks(young), like("two", true), "the new page without a connection");
			tabs.gone = false;
			await old.close();
			await later(young);
			is(await visited(young, tabs), "", "what speaks against keeping the new page again");
			await keeps(young, [["/shop/"], [], ["page", "page-constructor", "page-twin"]], "what the browser keeps when the old page is closed", split);

			// A frame is no other window, so it doesn't hold the old code back.
			const framed = await shop(t);
			const one = await (await profile(t)).newPage();
			const frame = '<iframe src="/parts/Elements/" title="frame"></iframe>';
			framed.extra["/shop/"] += frame;
			is(await visited(one, framed), "", "what speaks against keeping a page with a frame");
			await later(one);
			release(framed);
			framed.extra["/shop/"] += frame;
			is(await visited(one, framed), "", "what speaks against keeping it after a release");
			await keeps(one, [["/shop/"], [], ["page", "page-constructor", "page-twin"]], "what the browser keeps of a page with a frame", split);

			const away = await shop(t);
			const page = await (await profile(t)).newPage();
			is(await visited(page, away), "", "what speaks against keeping the page");
			away.gone = true;
			release(away);
			await visit(page, away);
			await runs(page);
			await works(page);
			is(await looks(page), like("one", true), "the old page without a connection, after a release");
			away.gone = false;
			is(await visited(page, away), "", "what speaks against keeping the new page");
			is(await looks(page), like("two", false), "the new page");
			away.gone = true;
			await visit(page, away);
			is(await looks(page), like("two", true), "the new page without a connection");

			// The release comes between the page and the worker's request for it.
			const middle = await shop(t);
			const last = await (await profile(t)).newPage();
			middle.answers = (e) => e.copies && { page: html(middle, "KeptNew", "two") };
			is([await visited(last, middle), await looks(last)], ["", like("one", false)], "what the worker says after a release at the wrong moment, and the page");
			await keeps(last, nothing, "what the browser keeps then");
			middle.answers = undefined;
			is([await visited(last, middle), (await state(last)).pages], ["", ["/shop/"]], "the next visit");
			middle.answers = (e) => e.copies && { page: html(middle, "KeptNew", "two") };
			middle.extra["/shop/"] = html(middle, "Kept", "one and a half");
			is(await visited(last, middle), "", "what the worker says when it has an older copy");
			middle.gone = true;
			await visit(last, middle);
			is(await looks(last), like("one", true), "the page without a connection is the older copy");
		},
	},
	{
		id: "offline-off",
		area: "Release",
		name: "When the website stops to keep a page, its copy goes at the next visit, and when it stops altogether, everything goes, also the worker. A server in trouble changes nothing",
		run: async (t) => {
			const context = await profile(t);
			const page = await context.newPage();
			const begin = async () => {
				const site = await shop(t);
				is(await visited(page, site), "", "what speaks against keeping the page");
				return site;
			};
			const file = (answer) => (e) => (e.path == "/offline.js" ? answer : undefined);
			for (const [what, answers] of [
				["nothing at its address", file({ status: 404 })],
				["the word that it's gone for good", file({ status: 410 })],
				["the start page for each address that isn't there", file({ page: "<!doctype html><title>Start</title>" })],
				["a way to another address", file({ live: (response) => response.writeHead(302, { Location: "/" }).end() })],
				["a way to another script", file({ live: (response) => response.writeHead(302, { Location: "/other.js" }).end() })],
			]) {
				for (const path of ["shop/", "parts/Elements/"]) {
					const site = await begin();
					site.extra["/shop/"] = without(site.extra["/shop/"]);
					site.extra["/other.js"] = "// nothing";
					site.answers = answers;
					await visit(page, site, path);
					await keeps(page, nothing, `what stays with ${what}, at ${path}`);
				}
			}
			for (const [what, answers] of [
				["a broken server", file({ status: 503 })],
				["a server that has too much to do", file({ status: 429 })],
				["a lost request for its file", file({ lose: "request" })],
				["a page that wants to know who is there", file({ status: 401 })],
			]) {
				const site = await begin();
				const before = await state(page);
				site.answers = answers;
				await visit(page, site, "parts/Elements/");
				await sleep(300);
				is(await state(page), before, "what stays after " + what);
				site.answers = undefined;
				is(await visited(page, site), "", "what the worker says after " + what);
			}
			for (const status of [500, 429]) {
				const site = await begin();
				const before = await state(page);
				site.answers = (e) => e.path == "/shop/" && { status, page: failed };
				await visit(page, site);
				await sleep(300);
				is(await state(page), before, "what stays after an answer " + status + " for the page");
				site.answers = (e) => e.copies && { status };
				is(await visited(page, site), "", "what the worker says when it gets the answer " + status);
				is(await state(page), before, "what stays when the worker gets the answer " + status);
			}

			// The page still has Offline, but nobody may keep it any more.
			const secret = await begin();
			secret.answers = (e) => e.path == "/shop/" && { headers: { "Cache-Control": "no-store" } };
			match(await visited(page, secret), /no-store/, "what the worker says about a page that it has kept, and mustn't any more");
			await keeps(page, nothing, "what stays of a page that nobody may keep any more");

			// One page goes and another one stays, until it goes, too.
			const site = await begin();
			site.extra["/shop/more/"] = html(site, "Kept", "more").replace("</title>", '$&<link rel="stylesheet" href="/more.css">');
			site.extra["/more.css"] = "p { color: red }";
			is(await visited(page, site, "shop/more/"), "", "what speaks against keeping the other page");
			const both = await state(page);
			is([both.pages, both.files.includes("/more.css")], [["/shop/", "/shop/more/"], true], "what the browser keeps of two pages");
			await later(page);
			site.extra["/shop/more/"] = without(site.extra["/shop/more/"]);
			await visit(page, site, "shop/more/");
			await keeps(page, { ...both, pages: ["/shop/"], files: both.files.filter((file) => file != "/more.css") }, "what the browser keeps of the first page");
			const beside = await context.newPage();
			await visit(beside, site, "parts/Elements/");
			site.answers = (e) => e.path == "/shop/" && { status: 404, page: failed };
			await visit(page, site);
			await keeps(page, nothing, "what stays without a page, although another tab is open");
			await beside.close();

			// The answer to a form says nothing about the page, and without a connection there is none.
			const form = await begin();
			form.answers = (e) => e.method == "POST" && { page: "<!doctype html><title>sent</title>" };
			const send = () =>
				page.evaluate(() => {
					const form = document.createElement("form");
					form.method = "post";
					document.body.append(form);
					setTimeout(() => form.submit());
				});
			await send();
			await until(page, "the answer to a form", () => document.title == "sent");
			await sleep(300);
			is((await state(page)).pages, ["/shop/"], "the pages that stay after a form");
			if (page.waitForEvent) {
				await visited(page, form);
				form.gone = true;
				form.log.length = 0;
				await send();
				await eventually("the form at the server", () => form.log.some((e) => e.method == "POST"));
				await sleep(300);
				is(await page.evaluate(() => !!document.documentElement.dataset.offline).catch(() => false), false, "whether a form without a connection shows the copy of its page");
			} else t.leaves("a browser without a driver can't tell of a page that doesn't come");

			// It stops while another tab has a page from before, which asks the worker once more.
			const old = await begin();
			await page.evaluate(() => (globalThis.worker = navigator.serviceWorker.controller) && 0);
			const tab = await context.newPage();
			old.answers = file({ status: 404 });
			await visit(tab, old, "parts/Elements/");
			await keeps(tab, nothing, "what stays while a page from before is open");
			const asks = () =>
				page.evaluate(
					() =>
						new Promise((done) => {
							const { port1, port2 } = new MessageChannel();
							port1.onmessage = ({ data }) => done(data);
							worker.postMessage([location.href, [], []], [port2]);
						}),
				);
			is(await asks(), "", "what the worker says to the page from before");
			await sleep(300);
			await keeps(tab, nothing, "what stays after the page from before has asked");
			old.answers = undefined;
			is(await visited(tab, old), "", "what speaks against keeping the page, when the website wants it again");
			is(await state(tab).then(({ pages, worker }) => [pages, worker]), [["/shop/"], true], "what the browser keeps then");
			await tab.close();

			// The website gives the file another name, or another address with the same one.
			for (const name of ["keeper.js", "offline.js?2"]) {
				const site = await begin();
				const older = name == "keeper.js" ? [] : ["/offline.js"];
				const text = readFileSync(join(site.dir, "offline.js"), "utf8");
				site.extra["/keeper.js"] = text;
				site.extra["/shop/"] = site.extra["/shop/"].replace('src="/offline.js"', `src="/${name}"`);
				if (!older.length) site.answers = file({ status: 404 });
				await visit(page, site);
				// Chrome takes a second to put the new worker in the place of the old one, and at each
				// moment of it there may be another one for the page. So the script runs again and again
				// here. The page doesn't load it again, because the old worker stays for up to 30 seconds
				// while there are requests for it. And while a driver watches both workers, a page that
				// comes at this moment never opens. Without one it does.
				for (let i = 0; i < 15; i++) {
					await page.evaluate(
						([text, src]) => {
							Object.defineProperty(document, "currentScript", { value: { src }, configurable: true });
							(0, eval)(text);
							delete document.currentScript;
						},
						[text, site.url + name],
					);
					await sleep(100);
				}
				await until(page, "all answers", () => heard.length + qa.problems.length > 15);
				is(await page.evaluate(() => [heard.join(""), qa.problems]), ["", []], "what the worker says while it takes the place of another one, for " + name);
				is(await visited(page, site), "", "what speaks against keeping the page in " + name);
				// In Firefox, the page can hear the worker a moment before it knows that there is one.
				await until(page, "the new worker", () => navigator.serviceWorker.getRegistration().then((it) => it?.active));
				is(await page.evaluate(() => navigator.serviceWorker.getRegistration().then(({ installing, waiting, active }) => [installing, waiting, active].map((x) => x?.scriptURL.split("/").pop()))), [null, null, name], "the new worker");
				const { pages, files } = await state(page);
				// Safari's driver forgets the stores when no page uses them. Without it, they stay.
				is([pages, files.filter((file) => /^\/(offline|keeper)/.test(file) && (t.world.name != "safari" || !older.includes(file)))], [["/shop/"], [...(t.world.name == "safari" ? [] : older), "/" + name]], "what the new worker keeps");
			}
		},
	},
	{
		id: "offline-many",
		area: "Delivery",
		name: "The browser keeps the last 50 pages of a website, with what they need",
		run: async (t) => {
			const site = await shop(t);
			const page = await (await profile(t)).newPage();
			const path = (n) => `shop/${n}/`;
			const comes = async (n) => {
				site.extra["/" + path(n)] = html(site, "Kept", "page " + n).replace("/logo.svg", `/${n}.svg`);
				site.extra[`/${n}.svg`] = picture(n + 1);
				is(await visited(page, site, path(n)), "", "what speaks against keeping page " + n);
			};
			await comes(0);
			// Nobody has the time to open so many. Page 1 was there an hour ago, and page 48 two days ago.
			await page.evaluate(async () => {
				const all = await caches.keys();
				const [pages, files] = await Promise.all(["pages", "files"].map((of) => caches.open(all.find((name) => name.startsWith("goweb-offline-" + of)))));
				const copy = await pages.match(location.href);
				const text = await copy.text();
				for (let n = 1; n < 49; n++) {
					const headers = new Headers(copy.headers);
					headers.set("goweb-time", Date.now() - n * 3600000);
					await files.put(`/${n}.svg`, new Response("", { headers }));
					headers.set("goweb-files", copy.headers.get("goweb-files").replace("/0.svg", `/${n}.svg`));
					await pages.put(`/shop/${n}/`, new Response(text, { headers }));
				}
			});
			for (const n of [48, 49, 50, 51]) await comes(n);
			const last = [...Array(46).keys(), 48, 49, 50, 51];
			await keeps(page, last.map((n) => "/" + path(n)).sort(), "the pages that the browser keeps", ({ pages }) => pages);
			await keeps(page, ["/back.svg", "/sprite.svg", ...last.map((n) => `/${n}.svg`)].sort(), "the pictures that it keeps", ({ files }) => files.filter((file) => file.endsWith(".svg")));
			site.gone = true;
			await visit(page, site, path(48));
			is(await looks(page), like("page 48", true, 49), "page 48 without a connection");
			site.gone = false;

			// Another worker can be about to keep a page that needs a file which has just come.
			await page.evaluate(async () => {
				const store = await caches.open((await caches.keys()).find((name) => /files/.test(name)));
				await store.put("/new.svg", new Response("", { headers: { "goweb-time": Date.now() } }));
			});
			const has = ({ files }) => files.includes("/new.svg");
			is(await visited(page, site, path(51)), "", "what speaks against keeping page 51 again");
			await sleep(200);
			is(has(await state(page)), true, "whether the browser keeps a new file that no page needs yet");
			await later(page);
			is(await visited(page, site, path(51)), "", "what speaks against keeping page 51 once more");
			await keeps(page, false, "whether it still does later", has);
		},
	},
	{
		id: "offline-beside",
		area: "Delivery",
		name: "Two folders with a worker each stay apart, also when one of them stops, and so does what other scripts keep in the browser",
		run: async (t) => {
			const site = await shop(t);
			const page = await (await profile(t)).newPage();
			const folders = ["shop", "blog"];
			for (const folder of folders) {
				site.extra[`/${folder}/offline.js`] = readFileSync(join(site.dir, "offline.js"), "utf8");
				site.extra[`/${folder}/`] = html(site, "Kept", folder).replace('src="/offline.js"', `src="/${folder}/offline.js"`);
			}
			// The other script was there first, and keeps something else for the same addresses.
			await visit(page, site, "parts/Elements/");
			await page.evaluate(async () => {
				const store = await caches.open("another");
				for (const address of ["/shop/", "/shop.css", "/logo.svg"]) await store.put(address, new Response("something else", { headers: { "Content-Type": "text/html" } }));
			});
			const kept = async (folders) => {
				site.gone = true;
				for (const folder of folders) {
					await visit(page, site, folder + "/");
					await runs(page);
					is(await looks(page), like(folder, true), `the page in the folder ${folder} without a connection`);
				}
				site.gone = false;
			};
			for (const folder of folders) is(await visited(page, site, folder + "/"), "", "what speaks against keeping the page in the folder " + folder);
			await kept(folders);
			await visited(page, site, "shop/");
			site.log.length = 0;
			await page.evaluate(() => {
				for (const message of [["/parts/Elements/", [], []], { type: "SKIP_WAITING" }, "hello"]) navigator.serviceWorker.controller.postMessage(message);
			});
			await sleep(300);
			is(site.log.filter((e) => e.copies).map(({ path }) => path), [], "requests for pages after messages of other scripts");
			site.extra["/blog/"] = without(site.extra["/blog/"]);
			site.answers = ({ path }) => path == "/blog/offline.js" && { status: 404 };
			await visit(page, site, "blog/");
			await keeps(page, [["/shop/"], false], "what the browser keeps when one folder stops", ({ pages, worker }) => [pages, worker]);
			await kept(["shop"]);
			is(await page.evaluate(async () => (await (await caches.open("another")).keys()).length), 3, "what the other script keeps");
		},
	},
	{
		id: "offline-through",
		area: "Delivery",
		name: "While there is a connection, the worker changes nothing: errors, pages in parts, forms, redirects, frames, downloads and films come as they do without it",
		run: async (t) => {
			const results = [];
			for (const worker of [false, true]) {
				const site = await shop(t);
				const text = (title, body = "") => `<!doctype html><html lang="en"><meta charset="utf-8"><title>${title}</title>${body}`;
				Object.assign(site.extra, {
					"/start/": text("start", `<form method="post" action="/posted/"><input name="a" value="1"><button id="post">post</button></form><form action="/asked/"><input name="q" value="é"><button id="ask">ask</button></form><a id="load" href="/load/" download="a.txt">load</a><iframe id="frame" title="frame" src="/inner/"></iframe><video src="/film.webm" preload="auto"></video><script>
						globalThis.told = [];
						fetch("/data?1").then((answer) => answer.text()).then((text) => told.push("data: " + text));
						const news = new EventSource("/news");
						news.onmessage = ({ data }) => (told.push("news: " + data), news.close());
					</script>`),
					"/film.webm": Buffer.alloc(3000, "film"),
					"/data": "some data",
					"/inner/": text("inner", '<img id="logo" src="/logo.svg" alt="">'),
					"/asked/": text("asked"),
				});
				site.answers = ({ path, method, sent, range }, headers) => {
					if (path == "/moved/") return { live: (response) => response.writeHead(301, { Location: "/inner/?moved" }).end() };
					if (path == "/lost/") return { status: 404, page: failed };
					if (path == "/broken/") return { status: 500, page: failed };
					if (path == "/posted/") return { page: text("posted " + method + " " + sent) };
					if (path == "/news") return { live: (response) => response.writeHead(200, { "Content-Type": "text/event-stream" }).write("data: hello\n\n") };
					if (path == "/load/") return { headers: { "Content-Disposition": "attachment", "Content-Type": "text/plain" }, page: "a text" };
					if (path == "/parts/") return { live: async (response) => {
						response.writeHead(200, { "Content-Type": "text/html; charset=utf-8" }).write(site.add(text("in parts", "<p id=first>first</p>")));
						await sleep(400);
						response.end("<p id=second>second</p>");
					} };
				};
				const page = await (await profile(t)).newPage();
				if (worker) is(await visited(page, site), "", "what speaks against keeping the page");
				// The desk leads browsers without a driver, see alone.mjs.
				const from = (address = "") => address.replace(site.url, "/").replace(/^http.*/, "the desk");
				const seen = { referrers: [] };
				const see = async (what, f) => (seen[what] = await page.evaluate(f));
				const comes = async (what, f) => {
					await see(what, f);
					seen.referrers.push(from(await page.evaluate(() => document.referrer)));
				};
				const go = async (path) => {
					await page.goto(site.url + path);
					await comes(path, () => [document.title, document.body.textContent, performance.getEntriesByType("navigation")[0].responseStatus, location.pathname + location.search]);
				};
				for (const path of ["start/", "moved/", "lost/", "broken/", "asked/?q=1&q=2"]) await go(path);
				await go("parts/");
				await see("the time between two parts", () => performance.getEntriesByType("navigation")[0].responseEnd - performance.getEntriesByType("navigation")[0].responseStart > 300);
				for (const id of ["post", "ask"]) {
					await page.goto(site.url + "start/");
					await page.click("#" + id);
					await until(page, "the next page", () => document.title != "start" && document.readyState == "complete");
					await comes(id, () => [document.title, location.pathname + location.search]);
				}
				await page.goto(site.url + "start/");
				await until(page, "the frame", () => document.getElementById("frame").contentDocument.getElementById("logo")?.naturalWidth);
				await see("frame", () => document.getElementById("frame").contentDocument.title);
				await until(page, "data and news", () => told.length == 2);
				await see("data and news", () => told.sort());
				if (page.waitForEvent && t.world.name != "android") {
					const [file] = await Promise.all([page.waitForEvent("download"), page.click("#load")]);
					seen.load = [file.suggestedFilename(), readFileSync(await file.path(), "utf8")];
				} else t.leaves("only the drivers of Chromium, Firefox and WebKit show downloads");
				is(await page.evaluate(() => !!navigator.serviceWorker.controller), worker, "whether there is a worker");
				// WebKit gives the address of the worker's file when somebody comes without a referrer.
				const own = /safari|webkit/.test(t.world.name) ? /^\/offline\.js$/ : /^$/;
				seen.requests = site.log.filter((e) => !e.copies && /^\/(start|moved|lost|broken|asked|posted|inner)/.test(e.path)).map((e) => [e.method, e.path, e.sent, from(e.referer).replace(own, "")]);
				seen.others = [...new Set(site.log.filter((e) => /^\/(data|news|film|load)/.test(e.path)).map((e) => [e.method, e.path, e.range, e.status].join(" ")))].sort();
				results.push(seen);
			}
			const [plain, through] = results;
			// Firefox 79 forgets document.referrer behind any worker, see
			// https://bugzilla.mozilla.org/show_bug.cgi?id=1626192. The server hears it.
			if (t.world.name == "firefox" && parseInt(t.world.browser.version()) < 100) delete plain.referrers;
			for (const what in plain) is(through[what], plain[what], what + " with the worker, and without it");
			t.notes.seen = plain;
		},
	},
	{
		id: "offline-login",
		area: "Delivery",
		name: "Where the server wants a name and a password, the worker steps aside, because some browsers never ask for them behind one. A page that needs them from now on is no longer kept",
		run: async (t) => {
			const old = t.world.name == "firefox" && parseInt(t.world.browser.version()) < 100;
			// On a Mac, WebKit leaves requests to the system, as Safari does.
			if (old || (forgets(t) && process.platform == "darwin")) return "this browser asks somebody for the password while the worker waits for its answer";
			const site = await shop(t);
			site.extra["/shop/more/"] = html(site, "Kept", "more");
			const context = await profile(t);
			const page = await context.newPage();
			for (const path of ["shop/", "shop/more/"]) is(await visited(page, site, path), "", "what speaks against keeping " + path);
			const wants = (paths) => ({ path }) => paths.includes(path) && { status: 401, headers: { "WWW-Authenticate": 'Basic realm="shop"' }, page: failed };
			const asked = async (path) => {
				site.log.length = 0;
				const tab = await context.newPage();
				await visit(tab, site, "parts/Elements/");
				// The browser can wait for somebody to answer its question, so the page may never come.
				await tab.evaluate((path) => void setTimeout(() => (location.href = path)), path + "#top");
				const requests = () => site.log.filter((e) => e.path == path && !e.copies);
				await eventually("the request of the browser itself", () => requests().length == 2);
				is(requests().map((e) => e.for), ["empty", "document"], "what the server hears about " + path);
			};
			site.answers = wants(["/admin/"]);
			await asked("/admin/");
			is(await state(page).then(({ pages }) => pages), ["/shop/", "/shop/more/"], "what the browser keeps");
			site.answers = wants(["/shop/"]);
			await asked("/shop/");
			await keeps(page, ["/shop/more/"], "what the browser keeps of two pages when one needs a password", ({ pages }) => pages);
			site.answers = undefined;
			for (const what of ["the page after the password", "the page after that"]) is(await visited(page, site), "", "what speaks against keeping " + what);
			site.gone = true;
			await visit(page, site, "shop/#top");
			is(await looks(page), like("one", true), "the page without a connection, when it needs no password any more");
		},
	},
	{
		id: "offline-rules",
		area: "Delivery",
		name: `With ${rules.length} kinds of rules for scripts, the page is kept if the rules allow a worker, and otherwise the console says why not, as it does when a page is in the wrong folder or another worker looks after it`,
		run: async (t) => {
			const context = await profile(t);
			for (const [rule, kept] of rules) {
				if (t.world.program && /trusted-types/.test(rule)) {
					t.leaves("such a page also refuses the scripts that lead a browser without a driver");
					continue;
				}
				const site = await shop(t);
				site.nonce = "b25jZQ==";
				site.extra["/shop/"] = html(site, "KeptNonce", "one");
				const policy = () => `script-src 'nonce-${site.nonce}'${site.evaluates ? " 'unsafe-eval'" : ""}${rule.replace(/^'/, " '")}`;
				site.answers = ({ path }) => path == "/shop/" && { headers: { "Content-Security-Policy": policy() } };
				const page = await context.newPage();
				await visit(page, site);
				if (kept) {
					await until(page, `the worker's answer with ${rule}`, () => heard.length > 0);
					is(await page.evaluate(() => heard), [""], "what speaks against keeping the page with " + rule);
					site.gone = true;
					await visit(page, site);
					await runs(page);
					await works(page);
					is(await looks(page), like("one", true), "the page without a connection, with " + rule);
				} else {
					await until(page, `a word about ${rule}`, () => qa.problems.some((x) => /^goweb: /.test(x)));
					match((await page.evaluate(() => qa.problems)).filter((x) => /^goweb: /.test(x)).join("|"), /^goweb: this page won't open without a connection: (\w*Error: |\[Exception)/, "what the console says about " + rule);
					await keeps(page, nothing, "what stays with " + rule);
				}
				await page.close();
			}

			const said = async (page) => {
				await until(page, "a word in the console", () => qa.problems.length > 0);
				return page.evaluate(() => qa.problems.splice(0).map((x) => x.replaceAll(location.origin, "").replace("goweb: this page won't open without a connection: ", "")));
			};
			const page = await context.newPage();
			const site = await shop(t);
			site.extra["/shop/"] = site.extra["/shop/"].replace('src="/offline.js"', 'src="/parts/offline.js"');
			site.extra["/parts/offline.js"] = readFileSync(join(site.dir, "offline.js"), "utf8");
			await visit(page, site);
			is(await said(page), ["only pages in the folder of /parts/offline.js, and below it, can be kept"], "the console about the wrong folder");
			await keeps(page, nothing, "what stays with the wrong folder");

			const taken = await shop(t);
			taken.extra["/other.js"] = "onfetch = () => {};";
			await visit(page, taken, "parts/Elements/");
			await page.evaluate(async () => {
				await navigator.serviceWorker.register("/other.js");
				await navigator.serviceWorker.ready;
			});
			await visit(page, taken);
			is(await said(page), ["the service worker /other.js looks after it"], "the console about another worker");
			is(await page.evaluate(async () => (await navigator.serviceWorker.ready).active.scriptURL.split("/").pop()), "other.js", "the worker");

			// These rules would forbid the worker to ask for anything, also for the pages.
			const strict = await shop(t);
			strict.answers = ({ path }) => path == "/offline.js" && { headers: { "Content-Security-Policy": "default-src 'none'" } };
			for (const time of ["first", "second"]) {
				await visit(page, strict);
				is(await said(page), ["its service worker doesn't start. Does /offline.js have a Content-Security-Policy that forbids requests?"], `the console about rules for the worker itself, at the ${time} visit`);
				is(await looks(page), like("one", false), `the page at the ${time} visit`);
				await keeps(page, nothing, `what stays after the ${time} visit`);
			}

			// These only allow its own website. The page still gets pictures from another one.
			const own = await shop(t);
			own.answers = ({ path }) => path == "/offline.js" && { headers: { "Content-Security-Policy": "default-src 'self'" } };
			own.other.extra["/foreign.svg"] = picture(23);
			own.extra["/shop/"] += `<img id="foreign" src="${own.away}foreign.svg" alt="">`;
			for (const time of ["first", "second"]) {
				is(await visited(page, own), "", `what speaks against keeping the page at the ${time} visit`);
				is(await page.evaluate(() => document.getElementById("foreign").naturalWidth), 23, `the picture from another website at the ${time} visit`);
			}

			// Without HTTPS, browsers have no such workers, and some not in a private window either.
			for (const [secure, want] of [
				[false, "browsers only keep pages whose address begins with https:// or http://localhost"],
				[true, "this window has no service workers"],
			]) {
				const without = [secure ? () => {} : () => Object.defineProperty(self, "isSecureContext", { value: false }), () => delete Navigator.prototype.serviceWorker];
				const page = await (await t.profile({ scripts: without })).newPage();
				await visit(page, await shop(t));
				is(await said(page), [want], "the console of a browser without service workers");
			}
		},
	},
];
