// Requests with headers, other methods and files, cookies, and ways to other pages.
// The small pages are those of internal/conform/parts/requests.go.
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { basename, join } from "node:path";
import { eventually, is, match, NotHere, sleep, until } from "../lib.mjs";
import { compare } from "./parts.mjs";

/** Chooses files in a field, as a visitor does. */
export const choose = async (page, selector, ...files) => {
	const chosen = await page.evaluate(
		([selector, files]) => {
			let list;
			try {
				list = new DataTransfer();
			} catch {
				return false; // Safari before 14.1
			}
			for (const [name, type, content, lastModified] of files) list.items.add(new File([content], name, { type, lastModified }));
			const field = document.querySelector(selector);
			field.files = list.files;
			for (const type of ["input", "change"]) field.dispatchEvent(new Event(type, { bubbles: true }));
			return true;
		},
		[selector, files],
	);
	if (!chosen) throw new NotHere("no script can choose files in this browser");
};

export const cat = ["cat ä.txt", "text/plain", "a\r\nä\n😀", 1000000000000];
const plain = ["plain", "", "", 5];
// A request that goes on when the page is closed can't have so much in it.
const large = ["large.txt", "text/plain", cat[2].repeat(10000), 5];

/** What a server gets from a form with files. */
const received = async ({ sentType, sent }) => {
	match(sentType, /^multipart\/form-data; ?boundary=./, "the type of a form with files");
	const form = await new Response(sent, { headers: { "Content-Type": sentType } }).formData();
	const list = [];
	for (const [name, value] of form) list.push(typeof value == "string" ? [name, value] : [name, value.name, value.type, await value.text()]);
	return list.sort((a, b) => (a[0] < b[0] ? -1 : a[0] > b[0])); // the values of one name stay in order
};

const at = (site, name) => site.log.filter((e) => e.path.startsWith(`/parts/${name}/reply.json`));
const heads = (site) => (site.fault = (entry, headers) => void (entry.headers = headers));

const said = [...Array(6).fill("reply.json /parts/Sent/reply.json 200 hello"), "reply.json?page=2#here /parts/Sent/reply.json?page=2&q=tea+%26+milk&q=%C3%BC 200 hello", "reply.json /parts/Sent/reply.json 200 hello", ...Array(3).fill("reply.json  0 refused"), "http://[  0 refused"].join("|");

const pages = (t) => ({
	Sent: {
		serve: heads,
		shows: said,
		check: async (page, open, site) => {
			const form = "application/x-www-form-urlencoded;charset=UTF-8";
			is(
				at(site, "Sent").map(({ method, path, sent = "", headers }) => [method, path.split("reply.json")[1], headers["content-type"] ?? "", sent]),
				[
					["GET", "", "", ""],
					["DELETE", "", "", ""],
					["PUT", "", "application/json", '{"a":"ä"}'],
					["PATCH", "", "text/csv", "a,b"],
					["POST", "", form, "many=a&many=%C3%A4%0D%0A%2B&name=Ann+%26+Bob"],
					["POST", "", form, ""],
					["GET", "?page=2&q=tea+%26+milk&q=%C3%BC", "", ""],
					["GET", "", "", ""],
				],
				"the requests",
			);
			const { accept, "x-token": token } = at(site, "Sent")[2].headers;
			is([accept, token], ["text/plain", "abc"], "the headers of the page");
		},
	},
	// Testers open a website like this that isn't public yet.
	"Sent, with name and password in the address": {
		serve: (site) => {
			site.url = site.url.replace("//", "//ada:test@");
			site.fault = (entry, { authorization }) => (authorization == "Basic " + btoa("ada:test") ? {} : { status: 401, headers: { "WWW-Authenticate": 'Basic realm="not public yet"' } });
		},
		shows: said,
	},
	Replied: {
		serve: (site) => (site.fault = ({ path }) => (/lost/.test(path) ? { lose: "request" } : {})),
		shows: "../Elements /parts/Elements/ text/html; charset=utf-8 text/html; charset=utf-8 |data:text/plain,elsewhere data:text/plain,elsewhere text/plain text/plain |lost.json    ",
	},
	Elsewhere: {
		act: async (page) => {
			// Another port is another website, but the same cookies go there.
			const other = (t.elsewhere = await t.site("conform", { base: "/" }));
			other.extra["/reply"] = "hello";
			other.maxAge = 0; // each request has to go there
			other.fault = (entry, headers) => {
				entry.headers = headers;
				return { headers: { "Access-Control-Allow-Origin": headers.origin, "Access-Control-Allow-Credentials": "true", "Access-Control-Allow-Headers": "x-token" } };
			};
			await page.evaluate(() => void (document.cookie = "who=me; path=/"));
			await page.fill("#field", other.origin + "/reply");
		},
		shows: "the whole address 200 hello|the whole address 200 hello",
		check: async (page) => {
			const got = t.elsewhere.log.filter((e) => e.method == "GET").map(({ headers: { cookie = "", "x-token": token = "" } }) => [cookie, token]);
			is(got, [["", "abc"], ["who=me", ""]], "the cookie and the header that another website gets");
			await page.evaluate(() => void (document.cookie = "who=; path=/; max-age=0"));
		},
	},
	Carried: {
		serve: heads,
		act: async (page) => {
			await page.evaluate(() => {
				globalThis.seen = [];
				new MutationObserver(() => seen.push(+out.title)).observe(out, { attributeFilter: ["title"] });
			});
			await choose(page, "#chosen", ["large.txt", "text/plain", "x".repeat(5e6)], plain);
			await until(page, "the reply", () => /hello/.test(out.textContent));
		},
		shows: "reply.json /parts/Carried/reply.json 200 application/json; charset=utf-8 hello",
		check: async (page, open, site) => {
			const seen = await page.evaluate(() => globalThis.seen);
			is([seen.length > 0, seen.at(-1), seen.every((x, i) => !i || x > seen[i - 1])], [true, 100, true], "how far the files were: " + seen);
			const [{ method, headers, sent, sentType }] = at(site, "Carried");
			match(sentType, /^multipart\/form-data; ?boundary=./, "the type of a form with files");
			is([method, headers["x-token"], sent.length > 5e6, sent.includes("Ann")], ["POST", "abc", true, true], "what the server got");
			// Somebody thinks again.
			site.fault = ({ path }) => path.endsWith("reply.json") && { wait: 4000 }; // a press on an emulated phone takes two seconds
			await choose(page, "#chosen", plain);
			await eventually("the next files", () => at(site, "Carried").length == 2);
			await page.click("#press");
			await sleep(4500);
			is(await page.evaluate(() => out.textContent.split("hello").length), 2, "replies after Cancel");
		},
	},
	Upload: {
		act: async (page) => {
			const count = (n) => until(page, `reply ${n}`, (n) => out.textContent.split("|").filter((x) => /^reply/.test(x)).length == n, n);
			// A field of another form.
			await page.evaluate(() => void Object.assign(document.body.appendChild(document.createElement("input")), { type: "file", name: "other" }));
			await choose(page, "input[name=other]", plain);
			await page.click("#second");
			await count(1);
			await choose(page, "input[name=file]", large);
			await page.click("#second");
			await count(2);
			// The browser sends no field without a name, and none that is switched off.
			await page.evaluate(() => chosen.setAttribute("form", "form"));
			await choose(page, "#chosen", large, plain);
			await count(3);
			await page.click("#second");
			await count(4);
			await page.evaluate(() => void (document.querySelector("input[name=file]").disabled = true));
			await page.click("#second");
			await count(5);
			await page.click("#press");
			await count(7);
		},
		shows: ["0 files", "1 files", "", "1 files", "0 files"].map((x) => (x && x + "|") + "reply reply.json  ok 200 hello").join("|") + "|reply reply.json  no 0 the page doesn't have this file any more".repeat(2),
		check: async (page, open, site) => {
			const [none, one, raw, unnamed, off, ...more] = at(site, "Upload");
			is(more, [], "requests with files from an earlier visit");
			is([raw.method, raw.sentType, raw.sent == large[2]], ["PUT", "text/plain", true], "the file as it is");
			// The same form as the browser sends it by itself.
			const plain = await open("Elements");
			await plain.evaluate(() => void (form.enctype = "multipart/form-data"));
			await choose(plain, "input[name=file]", large);
			await plain.click("#second");
			const native = () => site.log.find((e) => e.path.endsWith("/never") && e.sent);
			await eventually("the browser sending the form", native);
			const all = await received(native());
			const without = all.filter(([name]) => name != "file");
			is(all.length - without.length, 1, "files that the browser sends without page code");
			for (const [what, got, want] of [["with a file", one, all], ["with a file in a field without a name", unnamed, all], ["without a file", none, without], ["with a field that is switched off", off, without]]) {
				is((await received(got)).map((x) => x.map((x) => x.slice(0, 50) + x.length)), want.map((x) => x.map((x) => x.slice(0, 50) + x.length)), "what the server gets from the form " + what);
			}
		},
	},
	Chosen: {
		act: async (page) => {
			await page.fill("#field", "x");
			await choose(page, "input[name=file]");
			await choose(page, "input[name=file]", plain);
			await page.evaluate(() => void document.querySelector("input[name=file]").dispatchEvent(new Event("change", { bubbles: true })));
			await choose(page, "#chosen", cat, plain);
			await until(page, "reading all files", () => /failed: .*/.test(out.textContent));
			await choose(page, "#chosen");
		},
		shows: `none no list|typed a list|typed a list|file plain  0 5 |typed a list|file plain  0 5 again|chosen a list|file cat ä.txt text/plain 10 1000000000000 |file plain  0 5 |text ${cat[2]}|text |failed: the page doesn't have this file any more|chosen a list`,
		check: async (page, open) => {
			const address = await page.evaluate(() => out.title);
			is(await page.evaluate((address) => fetch(address).then((r) => r.text()), address), cat[2], "the file at its address");
			// Another script puts the next page into this document.
			await page.evaluate(() => void (document.body.textContent = ""));
			await eventually("letting go of the files", () => page.evaluate((address) => fetch(address).then(() => false, () => true), address));
			if (!page.setInputFiles || t.world.name == "android") return;
			// Only a hand can choose a folder.
			const folder = mkdtempSync(join(tmpdir(), "goweb-"));
			writeFileSync(join(folder, "cat.txt"), "miaou");
			const other = await open("Chosen");
			await other.evaluate(() => void (chosen.webkitdirectory = true));
			await other.setInputFiles("#chosen", folder);
			await until(other, "a file in a folder", (name) => RegExp(`^chosen a list\\|file ${name}/cat.txt (text/plain)? 5 `).test(out.textContent), basename(folder)); // Firefox doesn't say of what type it is
			rmSync(folder, { recursive: true });
		},
	},
	Cookies: {
		shows: [...["a;b", "a b", "", "ä"].map((name) => `a cookie can't be called "${name}"`), "the browser refused the cookie large"].join("|"),
		check: async (page, open, site) => {
			const cookies = async () => (await page.evaluate(() => document.cookie)).split("; ").sort();
			const name = "name=50%25%20%22%C3%A4%22%3B%20a%2Cb%5C%F0%9F%98%80";
			is(await cookies(), [name, "theme=dark", "visit="], "the cookies");
			is(decodeURIComponent(name), 'name=50% "ä"; a,b\\😀', "the text in the cookie");
			heads(site);
			await page.evaluate(() => fetch("reply.json").then((r) => r.text()));
			is(at(site, "Cookies")[0].headers.cookie.split("; ").sort(), await cookies(), "the cookies that the server gets");
			const written = await page.evaluate(() => {
				const { get, set } = Object.getOwnPropertyDescriptor(Document.prototype, "cookie");
				const written = [];
				Object.defineProperty(document, "cookie", { get, set: (x) => set.call(document, written[written.length] = x) });
				button.click();
				return written;
			});
			await until(page, "removing the cookies", () => document.cookie == "");
			is(written, ["theme", "visit", "name"].map((name) => name + "=; path=/; SameSite=Lax; max-age=0"), "how the cookies are removed");
			// Only some drivers know how long a cookie stays, and who gets it.
			const other = await (await t.profile()).newPage();
			if (!other.route || !other.context().cookies) return;
			for (const [origin, secure] of [[site.origin, false], ["https://my-shop.test", true]]) {
				if (secure) await other.route(origin + "/**", async (route) => route.fulfill({ response: await route.fetch({ url: route.request().url().replace(origin, site.origin) }) }));
				await other.goto(origin + "/parts/Cookies/");
				await until(other, "the cookies", () => /refused/.test(out.textContent));
				const about = (await other.context().cookies(origin)).map((x) => [x.name, x.expires < 0 ? "" : Math.round((x.expires - Date.now() / 1000) / 86400), x.path, x.sameSite, x.secure]);
				is(about.sort(), [["name", 1], ["theme", 30], ["visit", ""]].map((x) => [...x, "/", "Lax", secure]), "how long the cookies stay in days, and where they go, at " + origin);
			}
		},
	},
	Last: {
		check: async (page, open, site) => {
			const came = (n) => eventually(`sending the last word ${n}`, () => at(site, "Last").filter((e) => e.method == "PATCH" && e.sent == '"last"').length == n);
			await page.goto(site.url + "parts/Elements/");
			await came(1);
			const cookies = () => page.evaluate(() => [document.cookie, void (document.cookie = "last=; path=/; max-age=0")][0]);
			is(await cookies(), "last=yes", "the last cookie");
			// Another script puts the next page into this document.
			page = await open("Last");
			await page.evaluate(() => void (document.body.textContent = ""));
			await came(2);
			is(await cookies(), "last=yes", "the last cookie of a page in the same document");
		},
	},
	Opens: {
		shows: "still here",
		check: async (page, open, site) => {
			await sleep(300);
			is(await page.evaluate(() => [document.title, location.pathname]), ["Translation checks", "/parts/Opens/"], "the page after addresses that it mustn't open");
			await page.click("#button");
			await page.waitForURL(/\/parts\/Elements\/\?from=here#there$/);
			const other = await open("Opens");
			const elsewhere = site.url.replace("127.0.0.1", "localhost") + "parts/Elements/";
			await other.fill("#field", elsewhere);
			await other.waitForURL(RegExp(`^${elsewhere}$`));
			is(await other.evaluate(() => document.referrer.split("/").length > 3), true, "whether the page led there");
		},
	},
});

export default [
	{
		id: "requests",
		area: "Correctness",
		name: "Requests with headers, other methods, files and cookies, and ways to other pages, do the same as native Go, and forms with files arrive as when the browser sends them",
		run: (t) => compare(t, pages(t)),
	},
];
