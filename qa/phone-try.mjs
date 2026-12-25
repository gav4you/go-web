// A trial: what becomes of taps on the small pages on a phone.
//	node phone-try.mjs DIR    DIR is the output folder of run.mjs, with the sites
import { execFileSync } from "node:child_process";
import { writeFileSync } from "node:fs";
import { join } from "node:path";
import { launch, sleep, Test } from "./lib.mjs";

const out = process.argv[2];
const browser = await launch("android");
const t = new Test({ browser, name: "android", out, bases: { conform: "/" } });
const site = await t.site("conform", { base: "/" });

const listen = () => {
	globalThis.heard = [];
	const note = (e) => {
		const p = e.touches?.[0] ?? e.changedTouches?.[0] ?? e;
		const v = visualViewport;
		heard.push([Math.round(performance.now()), e.type, e.target?.id || e.target?.localName || "", Math.round(p.clientX ?? -1), Math.round(p.clientY ?? -1), +v.scale.toFixed(3), Math.round(v.offsetTop), Math.round(scrollY)].join(" "));
	};
	for (const type of ["touchstart", "touchend", "touchcancel", "pointerdown", "pointerup", "pointercancel", "click", "dblclick", "scroll", "resize", "submit", "focusin"]) addEventListener(type, note, true);
	visualViewport.addEventListener("resize", note);
	visualViewport.addEventListener("scroll", note);
};
let shot = 0;
const look = async (page, cdp, what) => {
	const m = await page.evaluate(() => {
		const r = (x) => +x.toFixed(2);
		const d = document.documentElement;
		const v = visualViewport;
		const wide = [...document.querySelectorAll("body *")].map((x) => [r(x.getBoundingClientRect().right + scrollX), x.id || x.type || x.localName]).sort((a, b) => b[0] - a[0]).slice(0, 4);
		const at = (id) => {
			const x = document.getElementById(id);
			if (!x) return;
			const b = x.getBoundingClientRect();
			const hit = document.elementFromPoint(b.x + b.width / 2, b.y + b.height / 2);
			return [id, r(b.x), r(b.y), r(b.width), r(b.height), "hits", hit?.id || hit?.localName || "nothing"].join(" ");
		};
		return { inner: [innerWidth, innerHeight], outer: [outerWidth, outerHeight], dpr: devicePixelRatio, client: [d.clientWidth, d.clientHeight], scroll: [d.scrollWidth, d.scrollHeight], body: r(document.body.getBoundingClientRect().width), vv: [v.width, v.height, v.scale, v.offsetLeft, v.offsetTop, v.pageLeft, v.pageTop].map(r), scrollY: r(scrollY), wide, places: ["second", "third", "button", "later"].map(at), heard: heard.splice(0), out: document.getElementById("out").textContent, active: document.activeElement?.id };
	});
	const { cssLayoutViewport, cssVisualViewport, cssContentSize } = await cdp.send("Page.getLayoutMetrics");
	console.log(`--- ${what}\n${JSON.stringify(m)}\n${JSON.stringify({ cssLayoutViewport, cssVisualViewport, cssContentSize })}`);
	writeFileSync(join(out, `try-${++shot}.png`), execFileSync("adb", ["exec-out", "screencap", "-p"], { maxBuffer: 1 << 26 }));
};
const tried = async (what, f) => {
	const start = performance.now();
	const result = await Promise.race([f().then(() => "done", (e) => e.message.replace(/\s+/g, " ").slice(-700)), sleep(15000).then(() => "nothing in 15 s")]);
	console.log(`>>> ${what}: ${result} (${Math.round(performance.now() - start)} ms)`);
};

for (let round = 1; round <= 2; round++) {
	const context = await t.profile({ record: true, scripts: [listen] });
	for (const name of ["Pressed", "Swapped"]) {
		console.log(`\n===== ${name}, round ${round}`);
		const page = await context.newPage();
		const cdp = await context.newCDPSession(page);
		await page.goto(`${site.url}parts/${name}/`);
		await look(page, cdp, "opened");
		if (name == "Pressed") {
			for (const id of ["second", "third"]) {
				await tried("tap " + id, () => page.click("#" + id));
				await look(page, cdp, "after " + id);
			}
			await sleep(1000);
			await look(page, cdp, "a second later");
		} else {
			await tried("tap button", () => page.click("#button"));
			await look(page, cdp, "after button");
			await page.evaluate(() => void (document.getElementById("buttons").innerHTML = '<button id="button" value="new">B</button>'));
			await tried("tap button", () => page.click("#button"));
			await look(page, cdp, "after the new button");
			await page.evaluate(() => {
				document.body.insertAdjacentHTML("beforeend", '<button id="later" value="here">L</button> <input id="outside" form="form"> <form id="extra"><input id="inside-extra"></form>');
				document.getElementById("form").insertAdjacentHTML("beforeend", '<input id="foreign" form="extra">');
			});
			await look(page, cdp, "with later");
			await tried("tap later", () => page.click("#later"));
			await look(page, cdp, "after later");
		}
		await page.close();
	}
	await context.close();
}
process.exit(0);
