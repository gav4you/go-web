// A trial: which change of a small page makes a phone hear every tap.
//	node phone-try2.mjs DIR    DIR is the output folder of run.mjs, with the sites
import { join } from "node:path";
import { launch, sleep, Test } from "./lib.mjs";

const out = process.argv[2];
const browser = await launch("android");
const t = new Test({ browser, name: "android", out, bases: { conform: "/" } });
const site = await t.site("conform", { base: "/" });
const context = await t.profile({ record: true });

const variants = {
	"as it is": () => {},
	"touch-action": () => void (document.documentElement.style.touchAction = "manipulation"),
	"without odd": () => void (document.getElementById("odd").style.display = "none"),
	"nothing sticks out": () => void (document.documentElement.style.overflowX = "hidden"),
	"odd is narrow": () => Object.assign(document.getElementById("odd").style, { width: "300px", overflow: "hidden" }),
	"body is narrow": () => Object.assign(document.body.style, { width: "300px", overflow: "hidden" }),
};
const size = () => {
	const r = (x) => +x.toFixed(3);
	const d = document.documentElement;
	const v = visualViewport;
	const wide = [...document.querySelectorAll("body, body *")].map((x) => [r(x.getBoundingClientRect().right + scrollX), x.id || x.type || x.localName]).sort((a, b) => b[0] - a[0]).slice(0, 5);
	return { inner: innerWidth, screen: screen.width, dpr: devicePixelRatio, html: r(d.getBoundingClientRect().width), client: d.clientWidth, scroll: [d.scrollWidth, d.scrollHeight], view: [r(v.width), r(v.scale)], wide: wide.join(" "), meta: document.querySelector("meta[name=viewport]")?.content };
};
for (const [name, first, second] of [["Pressed", "second", "third"], ["Click", "button", "counted"]]) {
	for (const [what, change] of Object.entries(variants)) {
		for (let round = 1; round <= 2; round++) {
			const page = await context.newPage();
			const cdp = await context.newCDPSession(page);
			try {
				await page.goto(`${site.url}parts/${name}/`);
				await page.evaluate(change);
				await sleep(1000);
				if (round == 1) {
					const { cssContentSize, contentSize, cssVisualViewport } = await cdp.send("Page.getLayoutMetrics");
					console.log(`\n=== ${name}, ${what}: ${JSON.stringify(await page.evaluate(size))} ${JSON.stringify({ cssContentSize, contentSize, cssVisualViewport })}`);
				}
				const began = performance.now();
				const tap = (id) => Promise.race([page.click("#" + id).then(() => Math.round(performance.now() - began), (e) => e.message.replace(/\s+/g, " ").slice(-300)), sleep(10000).then(() => "nothing in 10 s")]);
				const times = [await tap(first), await tap(second)];
				await sleep(1500);
				console.log(`${name}, ${what}, round ${round}: ${JSON.stringify(await page.evaluate(() => document.getElementById("out").textContent))} after ${times.join(" and ")} ms`);
			} catch (e) {
				console.log(`${name}, ${what}, round ${round}: ${e.message.slice(0, 300)}`);
			}
			await page.close();
		}
	}
}
process.exit(0);
