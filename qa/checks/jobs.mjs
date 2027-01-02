// Page code hands work over to jobs, which a browser does beside the page. They have to say
// the same as in native Go, and the page has to go on meanwhile.
import { writeFileSync } from "node:fs";
import { join } from "node:path";
import { eventually, is, match, ok, run, sleep, until } from "../lib.mjs";
import { compare, opens } from "./parts.mjs";

const count = (n) => `count primes part 200 ${n} %|`;

/** What the page Exact calculates by itself, and then once more in a job. */
const sums =
	"[3681344799 1692376323 2712783873 510108831 3874601143 2878551327] [835605700 2735140634 1382653486 3778582624 991843070 3651400118]" +
	"[1.875 2 0.5 2.25 2.375] 45 1344 [[0 0 0 0 -1] [0 0 -7.875 -8 -6.625] [0 -15.75 -22.875 -18 -6.625] [-23.625 -22 -22.25 -8 15.25]] [  0 1]";

const pages = {
	Done: {
		shows: `${[0, 25, 50, 75, 100].map(count).join("")}count primes ok 200 2262|words 15 end 81 3|fail fails part 200 |fail fails part 200 almost|fail fails part 200 |fail fails no 200 fails: there is nothing|last early ok 200 [140 30 5] 8\ufffdx\ufffd|19`,
	},
	Several: { shows: "799980000" },
	Exact: { shows: `${sums}|result sums ok 200 ${sums}` },
	Ended: {
		act: async (page) => {
			await until(page, "the job", () => document.getElementById("out").textContent == "turn forever part 200 turn 1");
			// The job is busy for years, and the page isn't.
			const ms = await page.evaluate(async () => {
				const start = performance.now();
				for (let i = 0; i < 20; i++) await new Promise((yes) => setTimeout(yes));
				return performance.now() - start;
			});
			ok(ms < 1000, `20 short waits took ${ms} ms`);
			await page.click("#button");
			await page.click("#press");
		},
		shows: "turn forever part 200 turn 1|clicked|turn sum ok 200 45",
	},
};

/** Notes from what kind of address each worker of the page runs, how many still do, and how many copies of files the page keeps. */
const workers = () => {
	const Real = Worker;
	globalThis.ran = [];
	globalThis.running = 0;
	globalThis.copies = 0;
	const { createObjectURL, revokeObjectURL } = URL;
	URL.createObjectURL = (x) => (copies++, createObjectURL.call(URL, x));
	URL.revokeObjectURL = (x) => (copies--, revokeObjectURL.call(URL, x));
	globalThis.Worker = class extends Real {
		constructor(address, how) {
			super(address, how);
			running++;
			this.addEventListener("message", () => ran.push(String(address).split(":")[0]), { once: true });
		}
		terminate() {
			running--;
			super.terminate();
		}
	};
};
/** Lets the test say when 20 seconds are over. */
const clock = () => {
	const real = setTimeout;
	globalThis.late = [];
	globalThis.setTimeout = (f, ms, ...more) => (ms == 20000 ? late.push(() => f(...more)) : real(f, ms, ...more));
};
const slow = /\/page-slow-[0-9a-f]{16}\.js/;
const says = (page, text) => until(page, `the page saying ${text}`, (text) => document.getElementById("out").textContent.split("|").pop() == text, text);
/** What the job "slow" says at its nth try, and what it says last. */
const answers = (n) => {
	const sum = Array.from({ length: 1e6 }, (_, i) => i % n).reduce((a, b) => a + b);
	const end = `result slow ok 200 ${n} ${sum} 1`;
	return [[...[0, 1, 2].map((i) => `result slow part 200 ${n}.${i}`), end].join("|"), end];
};

/** Rules for a page that trusts scripts with a nonce, and how the browser starts a job then. */
const rules = {
	"'self'": "http",
	"; worker-src 'self'": "http",
	"; child-src 'self'": "http",
	" 'strict-dynamic'": "http",
	"; worker-src blob:": "blob",
	"": "",
	" 'self'; worker-src 'none'": "",
	" 'self'; require-trusted-types-for 'script'; trusted-types goweb goweb-first": "http",
};

export default [
	{
		id: "jobs",
		area: "Correctness",
		name: "Long calculations run beside the page, say and print the same as in native Go, and end with the page",
		run: async (t) => {
			await compare(t, pages);
			if (t.world.program || t.world.name == "safari") return t.leaves("a test only hears what a worker prints from the drivers of Chromium, Firefox and WebKit");
			const site = await t.site("conform", { base: "/" });
			const page = await (await t.profile()).newPage();
			const printed = [];
			page.on("console", (m) => m.type() == "log" && printed.push(m.text()));
			await page.goto(site.url + "parts/Done/");
			await until(page, "the last job", () => document.getElementById("out").textContent.includes("|last early ok"));
			await sleep(100);
			is(printed.map((x) => x.trim()), ["squares are there", "early begins"], "what start-up code prints once, in the page, and the last job");
		},
	},
	{
		id: "jobs-lost",
		area: "Delivery",
		name: "When the code of a job doesn't come, the page hears why, and the next try can work. The files can come from another website",
		run: async (t) => {
			const site = await t.site("conform", { base: "/" });
			const context = await t.profile({ record: true, scripts: [clock, workers] });
			const page = await opens(context, site, "Lost");
			await says(page, "open");
			const said = ["open"];
			let n = 0;
			const tries = async (what, fault, status, why = "the download failed", meanwhile) => {
				site.fault = (entry) => (slow.test(entry.path) ? fault : undefined);
				await page.click("#button");
				await meanwhile?.();
				const text = `result slow no ${status} ${why}`;
				said.push(text);
				n++;
				await until(page, `the page saying that ${what}`, (all) => document.getElementById("out").textContent == all, said.join("|"));
			};
			await tries("the file is missing", { status: 404 }, 404);
			await tries("the server has a problem", { status: 503 }, 503);
			await tries("the connection is lost", { lose: "request" }, 0);
			await tries("another page came", { page: "<!doctype html><p>first page" }, 404);
			await tries("somebody has changed the file", { change: (body) => Buffer.concat([body, Buffer.from(" ")]) }, 0);
			await tries("no reply comes", { wait: new Promise(() => {}) }, 0, "no reply in time", async () => {
				await eventually("the request", () => site.log.filter((e) => slow.test(e.path)).length > 0);
				await sleep(100);
				await page.evaluate(() => late.splice(0).forEach((f) => f()));
			});
			is(await page.evaluate(() => ran), [], "the workers so far");
			const asked = site.log.filter((e) => slow.test(e.path)).map((e) => e.path);
			is(new Set(asked.filter((x) => x.includes("retry="))).size, 6, `the tries with an address of their own among ${asked.join(" ")}`);
			site.log.length = 0;
			// The file is there, and only the first request goes wrong. So the page doesn't hear of it.
			let first = true;
			site.fault = ({ path }) => (slow.test(path) && first ? ((first = false), { lose: "request" }) : undefined);
			for (let i = 0; i < 2; i++) {
				await page.click("#button");
				const [all, end] = answers(++n);
				await says(page, end);
				said.push(all);
			}
			is(await page.evaluate(() => [out.textContent, ran, running]), [said.join("|"), ["http", "http"], 0], "what the page said, and its workers");
			ok(!first, "no request was lost");
			// The one that is lost, the question whether the file is there, and the one that works.
			// Without a cache on disk, WebKit asks once more for each job that it starts.
			const most = /^(webkit|safari)$/.test(t.world.name) ? 5 : 3;
			const often = site.log.filter((e) => slow.test(e.path)).length;
			ok(often <= most, `the browser asked for the file ${often} times, which it should keep`);
			const file = await t.record(page, "jobs-lost", "Lost");
			await page.close();

			// The files can come from another website, which allows this one to read them.
			const other = await t.site("conform", { base: "/" });
			other.fault = () => ({ headers: { "Access-Control-Allow-Origin": "*" } });
			site.fault = ({ path }) => (path == "/parts/Lost/?far" ? { change: (body) => Buffer.from(body.toString().replace(/"(\/parts\/Lost\/page-slow-)/, `"${other.origin}$1`)) } : undefined);
			const far = await opens(context, site, "Lost", "?far");
			await says(far, "open");
			await far.click("#button");
			await says(far, answers(1)[1]);
			is(await far.evaluate(() => [ran, running, copies]), [["blob"], 0, 0], "the workers, and copies of files that the page keeps");
			ok(other.log.some((e) => slow.test(e.path)), "the other website wasn't asked");
			await far.close();

			// Where a browser may not keep the file, it asks once more to start the job, and anything can come.
			const twice = async (code) => {
				const site = await t.site("conform", { base: "/" }); // the browser has nothing of this one yet
				let asked = 0;
				site.fault = ({ path }) => slow.test(path) && { headers: { "Cache-Control": "no-store" }, change: (body) => (asked++ ? Buffer.from(code) : body) };
				const page = await opens(context, site, "Lost");
				await says(page, "open");
				await page.click("#button");
				return page;
			};
			const broken = await twice('throw Error("odd")');
			await says(broken, answers(1)[1]);
			is(await broken.evaluate(() => [ran, running, qa.problems]), [["blob"], 0, []], "the workers, and what the page said after a program that fails at once");
			await broken.close();
			const ends = await twice('postMessage(["up", ""]); onmessage = () => { throw Error("out of memory"); };');
			await until(ends, "the message", () => !document.getElementById("goweb-stopped").hidden && qa.problems.length);
			match((await ends.evaluate(() => [ran, running, ...qa.problems])).join(" "), /^http 0 .*out of memory/, "the workers, and what the page said after an error that no job can catch");
			await ends.close();

			// An extension can put something in the place of workers that does nothing.
			site.fault = undefined;
			const nothing = () => {
				globalThis.begun = 0;
				globalThis.Worker = class {
					constructor() {
						begun++;
					}
					postMessage() {}
					terminate() {}
				};
			};
			const still = await opens(await t.profile({ scripts: [clock, nothing] }), site, "Lost");
			await says(still, "open");
			await still.click("#button");
			// Safari can have a damaged copy of the program from before, and then the page asks for it
			// twice. So this doesn't count the limits, but the workers.
			for (const n of [1, 2]) {
				await until(still, "worker " + n, (n) => begun == n, n);
				await still.evaluate(() => late.splice(0).forEach((f) => f()));
			}
			await says(still, "result slow no 0 the browser didn't start the job");
			await still.close();
			await t.replay(file);
		},
	},
	{
		id: "jobs-rules",
		area: "Delivery",
		name: `With ${Object.keys(rules).length} kinds of rules for scripts, a job runs if the rules allow any way to start it, and otherwise the page hears of it`,
		run: async (t) => {
			const site = await t.site("conform", { base: "/" });
			site.nonce = "b25jZQ==";
			const context = await t.profile({ scripts: [workers] });
			for (const [i, [rule, by]] of Object.entries(rules).entries()) {
				if (t.world.program && /trusted-types/.test(rule)) {
					t.leaves("such a page also refuses the scripts that lead a browser without a driver");
					continue;
				}
				const policy = () => `script-src 'nonce-${site.nonce}'${site.evaluates ? " 'unsafe-eval'" : ""}${rule.replace(/^'/, " '")}`;
				site.fault = ({ path }) => (path.startsWith("/parts/Ruled/?") ? { headers: { "Content-Security-Policy": policy() } } : undefined);
				const page = await opens(context, site, "Ruled", "?" + i); // the browser keeps a page with its rules
				await says(page, "open");
				await page.click("#button");
				const end = by ? answers(1)[1] : "result slow no 0 the browser didn't start the job";
				await until(page, `the end with the rules ${policy()}`, (end) => document.getElementById("out").textContent.endsWith(end), end);
				is(await page.evaluate(() => ran.pop() ?? ""), by, `the way to start a job with the rules ${policy()}`);
				await page.close();
			}
		},
	},
	{
		id: "jobs-left",
		area: "Correctness",
		alone: true, // its jobs need all processors
		name: "Jobs that run or wait end with Cancel, and when another script takes the page out. After Back, a job goes on or begins anew, and says all of it once",
		run: async (t) => {
			const site = await t.site("conform", { base: "/" });
			const context = await t.profile({ scripts: [clock, workers] });
			// The short job waits behind the others when its file fails, so nobody hears of that yet.
			let broken = true;
			site.fault = ({ path }) => (/-sum-/.test(path) && broken ? { status: 500 } : undefined);
			let page = await opens(context, site, "Ended");
			await says(page, "turn forever part 200 turn 1");
			ok(await page.evaluate(() => late.splice(0).map((f) => f()).length), "no limit of 20 seconds was set");
			is(await page.evaluate(() => running), 1, "jobs that run after 20 seconds");
			const most = await page.evaluate(() => Math.max(1, (navigator.hardwareConcurrency || 2) - 1));
			ok(most < 101, `this computer does ${most} jobs at once, more than the page has`);
			/** Asks for 100 more jobs that never end, and for a short one behind them. */
			const fills = async (n) => {
				await page.click("#counted");
				await until(page, "as many jobs as can run at once", (n) => ran.length == n, n);
				await sleep(100);
				is(await page.evaluate(() => [ran.length, running]), [n, most], "jobs that have run so far, and that run");
			};
			await fills(most);
			await eventually("the request for the file and the question what is wrong", () => site.log.filter((e) => /-sum-/.test(e.path) && e.status == 500).length == 2);
			await sleep(100);
			broken = false;
			await page.click("#press");
			await says(page, "turn sum ok 200 45");
			is(await page.evaluate(() => [ran.length, running]), [most + 1, 0], "jobs that have run after Cancel, and that run");
			await fills(2 * most + 1);
			await page.evaluate(() => void (document.body.innerHTML = "taken out"));
			await until(page, "the end of the jobs", () => running == 0);
			await sleep(100);
			is(await page.evaluate(() => [ran.length, running, document.body.textContent, qa.problems]), [2 * most + 1, 0, "taken out", []], "jobs that have run when the page was gone, that run, and what the page shows");
			await page.close();

			page = await opens(context, site, "Lasting");
			// 12 times 20 million steps, where two of n = n * a + c are one with other numbers.
			let [n, a, c] = [1n, 1664525n, 1013904223n];
			for (let i = 12 * 2e7; i; i = Math.floor(i / 2)) {
				if (i % 2) n = BigInt.asUintN(32, n * a + c);
				[a, c] = [BigInt.asUintN(32, a * a), BigInt.asUintN(32, a * c + c)];
			}
			const all = [...Array.from({ length: 12 }, (_, i) => `result long part 200 ${i}`), `result long ok 200 ${n}`].join("|");
			await until(page, "the first round", () => out.textContent.startsWith("result"));
			t.notes.heardBefore = await page.evaluate(() => out.textContent.split("|").length); // of 13
			await page.goto(site.url + "parts/Elements/");
			await sleep(200);
			await page.goBack();
			await until(page, "the end", () => / ok /.test(out.textContent));
			is(await page.evaluate(() => [out.textContent, running]), [all, 0], "what the job said, and jobs that run");
			t.notes.back = await page.evaluate(() => performance.getEntriesByType("navigation")[0].type);
		},
	},
	{
		id: "jobs-hints",
		area: "Correctness",
		name: "On the computer of whoever makes a page, the console says when page code keeps the page busy for long, and when an older answer can come after a newer one",
		run: async (t) => {
			const site = await t.site("conform", { base: "/" });
			site.fault = ({ path }) => (path.includes("reply.json") ? { wait: new Promise(() => {}) } : undefined);
			const page = await (await t.profile()).newPage();
			await page.goto(site.url + "parts/Slowly/");
			await says(page, "open");
			await until(page, "the file with the hints", () => performance.getEntriesByType("resource").some(({ name }) => name.includes("hints")));
			const hints = async (what, ...want) => {
				await sleep(200);
				is(await page.evaluate(() => [...qa.slow.splice(0), ...qa.problems.splice(0)].map((x) => x.replace(/[2-9]\d\d+ milli/, "N milli"))), want.map((x) => "goweb: " + x), "hints about " + what);
			};
			const busy = (what, why = "") => `${what} took N milliseconds, and nobody can click or type meanwhile. ${why}A Job does long work beside the page, see Work in package web`;
			// Chrome 85 tells of long tasks, but not of those that are over.
			const knows = await page.evaluate(() => PerformanceObserver.supportedEntryTypes?.includes("longtask") && !/Chrome\/8/.test(navigator.userAgent));
			await hints("opening the page", ...(knows ? [busy("opening this page", "Start-up code and Open have to be short. ")] : []));
			await page.click("#press");
			await hints("a short action");
			await page.click("#button");
			await says(page, "slow");
			await hints("a long action", busy("the action press"));
			const counts = " If only the last one counts, Cancel(\"result\") before ";
			const letters = async (id, text, ...want) => {
				await page.fill(id, text);
				await hints(`the text ${text} in ${id}`, ...want);
			};
			for (const text of ["b", "bb", "bbe"]) await letters("#field", text);
			await until(page, "both answers", () => /ok 200 10/.test(out.textContent) && /ok 200 35/.test(out.textContent));
			for (const [text, sum] of [["bbef", 6], ["bbeff", 10]]) {
				await letters("#field", text);
				await says(page, `result sum ok 200 ${sum}`);
			}
			for (let i = 0; i < 2; i++) await page.click("#counted");
			await says(page, "result forever part 200 turn more");
			await hints("a job for each press");
			await letters("#field", "bbee");
			await letters("#field", "bbea");
			await letters("#field", "bbeaa", `Work("result", "forever", "bbeaa"): an older job still runs, and its answer can come after this one's.${counts}Work ends the older one. The action typed asked for this`);
			for (const text of ["d", "dd"]) await letters("#inside", text);
			await letters("#inside", "ddc", `Fetch("result", "reply.json?q=ddc"): an older request is still on its way, and its answer can come after this one's.${counts}Fetch drops the older one. The action searched asked for this`);
		},
	},
	{
		id: "jobs-stop",
		area: "Correctness",
		name: "A job that panics stops the page as an action does, the server hears of it, and goweb finds the line of Go",
		run: async (t) => {
			const site = await t.site("conform", { base: "/" });
			const context = await t.profile({ record: true, scripts: [workers] });
			const told = [];
			// With these rules, browsers only start a copy of the file.
			site.fault = ({ path }) => (path == "/parts/Fallen/?copy" ? { headers: { "Content-Security-Policy": "worker-src blob:" } } : undefined);
			for (const [what, pattern, at] of [["panic", /odd 5/], ["index", /index out of range \[5\] with length 1/], ["deep", /stack|recursion/], ["panic", /odd 5/, "?copy"], ["twice", /odd 2, after: odd 1/], ["beside", /odd 5/], ["nothing", /the page has no job nofield/]]) {
				site.log.length = 0;
				const page = await opens(context, site, "Fallen", at);
				await says(page, "open");
				await page.evaluate((what) => {
					field.value = what;
					field.dispatchEvent(new Event("input", { bubbles: true }));
				}, what);
				await until(page, "the message", () => !document.getElementById("goweb-stopped").hidden && qa.problems.length);
				match((await page.evaluate(() => qa.problems)).join("; "), pattern, "the error");
				await eventually("the server hearing of it", () => site.log.some((e) => e.path == "/mistakes" && e.sent));
				const [{ sent }] = site.log.filter((e) => e.path == "/mistakes");
				match(sent, pattern, "what the server heard");
				ok(!sent.includes("blob:"), "the server heard of a copy: " + sent);
				told.push(sent);
				is(await page.evaluate(() => [out.textContent, running]), [what == "nothing" ? "open" : "open|result falls part 200 it begins", 0], "what the page said before, and its workers");
				await page.close();
			}
			const file = join(t.world.out, "mistakes-jobs.txt");
			writeFileSync(file, told.map((text, i) => `mistake ${i}\n${text}\n`).join(""));
			const lines = (await run(t.world.goweb, "where", "--out", join(t.world.out, "sites", "conform", "parts", "Fallen"), file)).split(/^mistake \d+\n/m).slice(1);
			t.notes.lines = lines;
			match(lines[0], /jobs\.falls \(\S*\/jobs\.go:\d+\)/, "the line of the panic");
			match(lines[1], /jobs\.falls \(\S*\/jobs\.go:\d+\)/, "the line with the index");
			match(lines[2], /jobs\.deep \(\S*\/jobs\.go:\d+\)/, "the line that calls itself");
			match(lines[3], /jobs\.falls \(\S*\/jobs\.go:\d+\)/, "the line of the panic in a copy");
		},
	},
];
