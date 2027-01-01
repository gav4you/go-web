import { sleep, until } from "../lib.mjs";

export default [
	{
		id: "probe",
		area: "Correctness",
		name: "probe",
		run: async (t) => {
			const site = await t.site("conform", { base: "/" });
			site.extra["/probe/"] = '<!doctype html><title>x</title><p>a</p><ul id="list"><li><input id="typed" value="xyz"></li></ul><textarea id="t2">abcdef</textarea>';
			const page = await (await t.profile()).newPage();
			await page.goto(site.url + "probe/");
			const out = {};
			const plain = '<li><input id="typed" value="xyz"></li>';
			const ways = {
				none: "log('none')",
				flush: "list.innerHTML = plain; typed.focus({ preventScroll: true }); typed.getBoundingClientRect(); typed.setSelectionRange(1, 2)",
				before: "list.innerHTML = plain; typed.getBoundingClientRect(); typed.focus({ preventScroll: true }); typed.setSelectionRange(1, 2)",
				twice: "list.innerHTML = plain; typed.getBoundingClientRect(); typed.focus({ preventScroll: true }); typed.getBoundingClientRect(); typed.setSelectionRange(1, 2); typed.getBoundingClientRect()",
				focus: "list.innerHTML = plain; typed.focus({ preventScroll: true })",
				both: "list.innerHTML = plain; typed.focus({ preventScroll: true }); typed.setSelectionRange(1, 2)",
				turned: "list.innerHTML = plain; typed.setSelectionRange(1, 2); typed.focus({ preventScroll: true })",
				start: "list.innerHTML = plain; typed.focus({ preventScroll: true }); typed.selectionStart = 1",
				cursor: "list.innerHTML = plain; typed.focus({ preventScroll: true }); typed.setSelectionRange(1, 1)",
				back: "list.innerHTML = plain; typed.focus({ preventScroll: true }); typed.setSelectionRange(1, 2); change('a'); typed.getBoundingClientRect(); log('layout'); scrollTo(0, 3000); log('back')",
				again: "list.innerHTML = plain; typed.focus({ preventScroll: true }); typed.setSelectionRange(1, 2); typed.focus({ preventScroll: true })",
				moved: "list.innerHTML = plain; typed.focus({ preventScroll: true }); typed.setSelectionRange(1, 2); requestAnimationFrame(() => { change('b'); typed.getBoundingClientRect(); log('layout'); scrollTo(0, 3000) })",
				same: "typed.setSelectionRange(0, 2)",
			};
			for (const [name, way] of Object.entries(ways)) {
				out[name] = await page.evaluate(async ([way, plain]) => {
					const sleep = (n) => new Promise((done) => setTimeout(done, n));
					list.innerHTML = plain;
					document.body.style.paddingBottom = "5000px";
					typed.focus();
					typed.setSelectionRange(1, 2);
					await sleep(400);
					scrollTo(0, 3000);
					await sleep(300);
					const all = ["before " + scrollY];
					const log = (x) => all.push(x + " " + scrollY);
					const change = (x) => (document.querySelector("p").textContent = x + Math.random());
					new Function("list", "typed", "log", "plain", "change", way.replace(/typed\b/g, "document.getElementById('typed')"))(list, typed, log, plain, change);
					log("done");
					await new Promise((done) => requestAnimationFrame(done));
					log("frame");
					await sleep(300);
					log("later");
					change("c");
					await sleep(300);
					log("changed");
					return all.join(", ");
				}, [way, plain]);
			}
			throw Error(JSON.stringify(out, null, 1).replace(/\n/g, " "));
		},
	},
];
