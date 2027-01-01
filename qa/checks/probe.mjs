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
				change: "typed.setSelectionRange(0, 1); log('change')",
				none: "log('none')",
				later: "list.innerHTML = plain; typed.focus({ preventScroll: true }); setTimeout(() => (typed.setSelectionRange(1, 2), log('select')), 50)",
				hidden: "list.innerHTML = plain; typed.style.position='fixed'; typed.style.top='0'; typed.focus({ preventScroll: true }); typed.setSelectionRange(1, 2); requestAnimationFrame(() => requestAnimationFrame(() => { typed.style.position=''; typed.style.top='';log('undo') }))",
				replace: "list.innerHTML = plain; log('html')",
				focus: "list.innerHTML = plain; log('html'); typed.focus({ preventScroll: true }); log('focus')",
				select: "list.innerHTML = plain; typed.setSelectionRange(1, 2); log('select')",
				both: "list.innerHTML = plain; typed.focus({ preventScroll: true }); log('focus'); typed.setSelectionRange(1, 2); log('select')",
				turned: "list.innerHTML = plain; typed.setSelectionRange(1, 2); log('select'); typed.focus({ preventScroll: true }); log('focus')",
				back: "list.innerHTML = plain; typed.focus({ preventScroll: true }); typed.setSelectionRange(1, 2); log('select'); typed.getBoundingClientRect(); scrollTo(0, 3000); log('back')",
				blur: "typed.blur(); log('blur'); list.innerHTML = plain; log('html'); typed.focus({ preventScroll: true }); log('focus')",
				start: "list.innerHTML = plain; typed.focus({ preventScroll: true }); log('focus'); typed.selectionStart = 1; log('start')",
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
					new Function("list", "typed", "log", "plain", way.replace(/typed\b/g, "document.getElementById('typed')"))(list, typed, log, plain);
					await new Promise((done) => requestAnimationFrame(done));
					log("frame");
					await sleep(300);
					log("later");
					return all.join(", ");
				}, [way, plain]);
			}
			throw Error(JSON.stringify(out, null, 1).replace(/\n/g, " "));
		},
	},
];
