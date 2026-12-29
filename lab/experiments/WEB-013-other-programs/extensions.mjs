// Fills in the page of a club in Firefox, first without an extension, and then with each one of a list. What page
// code shows has to be the same.
//
//	node extensions.mjs SITE FOLDER PROGRAM [NAME]
//
// SITE is the program that serves the page. FOLDER has the extensions of extensions.txt, with their digests as names.
// PROGRAM is Firefox, or "". With NAME, only extensions with this text in their name count.
import { spawn } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { Missing, sleep } from "../WEB-002-ordinary-pages/chrome.mjs";
import { webdriver } from "../WEB-002-ordinary-pages/webdriver.mjs";

const [, , site, folder, program, only = ""] = process.argv;
process.setMaxListeners(0); // each browser has to end with this program

// The page has the address of a website, because many extensions leave the own computer alone.
const host = "club.example";
const server = spawn(site, { stdio: ["ignore", "pipe", "inherit"] });
process.on("exit", () => server.kill());
const port = await new Promise((yes) => {
	let out = "";
	server.stdout.on("data", (text) => (out += text).includes("\n") && yes(out.trim()));
});

const written = ["offer", "price", "letters", "joined", "members", "said", "shares", "tip"];
const typed = ["name", "email", "password", "about", "find"];
const look = `(() => {
	const get = (id) => document.getElementById(id);
	return {
		told: ["goweb-waiting", "goweb-stopped"].some((id) => get(id)?.offsetHeight),
		${written.map((id) => `${id}: get("${id}")?.textContent`).join(", ")},
		${typed.map((id) => `"field ${id}": get("${id}")?.value`).join(", ")},
		"question about cookies": get("cookies") && !get("cookies").hidden,
		"button to join": get("send") && !get("send").disabled,
	};
})()`;

// shape says what an extension can have changed that page code doesn't care about.
const shape = `(() => {
	const all = [...document.querySelectorAll("*")], color = getComputedStyle(document.body);
	return {
		elements: all.length,
		attributes: all.reduce((n, e) => n + e.attributes.length, 0),
		hidden: [...document.querySelectorAll("body > [id]")].filter((e) => !e.offsetHeight && !/^goweb/.test(e.id)).map((e) => e.id).join(", "),
		gone: ["cookies", ...${JSON.stringify(written)}].filter((id) => !document.getElementById(id)).join(", "),
		colors: color.color + " on " + color.backgroundColor,
	};
})()`;

// visit goes through the page as somebody does who joins, and gives what there is to see on the way.
const visit = async (t) => {
	const seen = [], shapes = [];
	const see = async (what) => {
		seen.push([what, await t.run(look)]);
		shapes.push(await t.run(shape));
	};
	const until = (condition) => t.until(`!!document.getElementById("goweb-stopped")?.offsetHeight || !!(${condition})`, 6000);
	// An extension can hide a button or put something above it. Page code hears of it in the same way.
	const press = async (id) => {
		const free = await t.run(`(() => {
			const e = document.getElementById("${id}");
			e?.scrollIntoView({ block: "center" });
			const r = e?.getBoundingClientRect();
			return !!r?.width && e.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2));
		})()`);
		await (free ? t.click(id) : t.run(`document.getElementById("${id}")?.click()`));
	};
	const value = (id) => `document.getElementById("${id}")?.textContent`;
	for (const time of ["", " again"]) {
		await t.go(`http://${host}:${port}/`);
		await until(`${value("price")} == "24 euros" && ${value("offer")}?.endsWith("pair")`);
		await see("opened" + time);
	}
	await press("accept");
	await t.fill("name", "Ada");
	await t.fill("email", "ada@club.example");
	await t.fill("password", "seven hills");
	await t.fill("about", "I run on Sundays");
	await see("the form is filled in");
	await press("send");
	await until(value("joined"));
	await see("joined");
	await t.fill("find", "an");
	await press("Hanna");
	await press("share");
	await press("share");
	await t.run("document.activeElement?.blur()");
	await t.press("n");
	await t.press("n");
	await sleep(100);
	await see("found somebody, shared the page, and read two more tips");
	await t.go(`http://${host}:${port}/`);
	await until(`${value("price")} == "24 euros" && ${value("offer")}?.endsWith("pair")`);
	await see("opened on another day");
	return { seen, shapes };
};

const take = async (file) => {
	const browser = await webdriver("firefox", program, { prefs: { "network.dns.localDomains": host, "dom.securecontext.allowlist": host } });
	try {
		if (file) {
			await browser.install(file);
			await sleep(5000); // many read lists of their own first
		}
		return { name: browser.name, ...(await visit(await browser.tab())) };
	} finally {
		await browser.close();
	}
};

const right = await take("").catch((e) => {
	if (!(e instanceof Missing)) throw e;
	console.log(e.message);
	process.exit(3);
});
const last = right.seen.at(-2)[1];
if (last.joined != "Welcome, Ada. We write to ada@club.example. You said: I run on Sundays" || last.said != "Hello Hanna" || !last.tip.startsWith("Tip 3")) {
	throw Error("the page doesn't work without an extension: " + JSON.stringify(right.seen));
}

// different gives the first look at which something is different, and what. An extension may take something away,
// because the visitor wants that. It counts when page code goes wrong because of it.
const different = ({ seen }) => {
	for (const [i, [when, now]] of seen.entries()) {
		const before = right.seen[i][1];
		const what = Object.keys(before).filter((key) => now[key] !== undefined && now[key] !== before[key] && key != "told");
		if (now.told || what.length) return { when, told: now.told, what: what.map((key) => `${key}: ${JSON.stringify(now[key])} instead of ${JSON.stringify(before[key])}`) };
	}
};
const changed = ({ shapes }) => {
	const all = new Map();
	for (const [i, now] of shapes.entries()) {
		const before = right.shapes[i];
		for (const key of Object.keys(now)) if (now[key] !== before[key]) all.set(key, typeof now[key] == "number" ? `${now[key] > before[key] ? "+" : ""}${now[key] - before[key]} ${key}` : key == "hidden" ? `hides ${now[key] || "nothing"} and not ${before[key] || "nothing"}` : key == "gone" ? `takes away ${now[key]}` : now[key]);
	}
	return [...all.values()].join(", ");
};

const control = await take(resolve("_remove"));
if (!different(control)?.told) throw Error("the test doesn't notice an extension that takes something away: " + JSON.stringify(control));

const list = readFileSync("extensions.txt", "utf8").split("\n").map((line) => line.match(/^([0-9a-f]{64})\s+(\S+)\s+(.*)$/)).filter((found) => found?.[3].includes(only));
const results = [];
let next = 0;
await Promise.all(
	Array.from({ length: 4 }, async () => {
		while (next < list.length) {
			const i = next++;
			const [, sum, , name] = list[i];
			const file = resolve(join(folder, sum + ".xpi"));
			if (!existsSync(file)) continue;
			results[i] = await take(file).catch((e) => {
				throw Error(`${name}: ${e.message}`);
			});
		}
	}),
);

console.log(`Does a page still do the same when Firefox has this extension?

  same    yes
  told    no, and the page says that it stopped or that a part is missing
  SILENT  no, and nobody is told
`);
const notes = [], quiet = [], gone = [];
for (const [i, [, , address, name]] of list.entries()) {
	if (!results[i]) {
		gone.push(`~   ${name.trim()}: ${address}\n`);
		continue;
	}
	const wrong = different(results[i]);
	console.log(name.trim().padEnd(70) + (wrong ? (wrong.told ? "told" : "SILENT") : "same"));
	if (wrong) notes.push(`~   ${name.trim()}, when the visitor has ${wrong.when}\n${wrong.what.map((line) => `~     ${line}\n`).join("")}`);
	const change = changed(results[i]);
	if (change) quiet.push(`~   ${name.trim()}: ${change}\n`);
}
if (gone.length) console.log(`\n~ Not tested, because Mozilla doesn't give out the file any more\n${gone.join("").trimEnd()}`);
if (notes.length) console.log(`\n~ What is different\n${notes.join("").trimEnd()}`);
console.log(`\n~ What extensions change that page code doesn't care about\n${quiet.join("")}\n~ ${right.name}`);
process.exit();
