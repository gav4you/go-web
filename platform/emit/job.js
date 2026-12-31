// The part of a job that isn't translated from Go. A browser runs it beside the page, in a
// worker, which has no document. web.js starts it there, sends the input as a message, and
// gets a list for each thing that the job has to say. That begins with what it is, and then
// comes a text.
//
//	start           runs the start-up code of the Go packages
//	work            does the job, with its input, a function that hears texts meanwhile, and
//	                one that hears the result, or the text of an error, and which one it is
//	turn, asleep    are there if the job can have goroutines: see $turn in turns.go of package
//	                emit. asleep says whether all of them wait for good
//
// "goweb:if" works as in web.js.
export default ({ start, work, turn, asleep }) => {
	//goweb:if loose
	const text = (s) => (s.toWellFormed ? s.toWellFormed() : new TextDecoder("utf-8", { ignoreBOM: true }).decode(new TextEncoder().encode(s)));
	//goweb:end
	const say = (what, x, more) => {
		//goweb:if loose
		x = text(x);
		//goweb:end
		postMessage([what, x, more]);
	};
	const run = (f) => {
		try {
			f();
		} catch (e) {
			//goweb:if throws
			e.say?.();
			for (let c = e; (c = c.cause); e.message += `, after: ${c.message}`) c.say?.();
			//goweb:end
			say("panic", e.message, e.stack);
		}
	};
	// The same code has run in the page when that opened, and has printed what it prints.
	const { log } = console;
	console.log = () => {};
	run(start);
	onmessage = ({ data }) => {
		console.log = log;
		let last, over;
		const list = [data, (x) => x === last || say("part", (last = x)), (x, ok) => say((over = ok ? "done" : "failed"), x)];
		//goweb:if turns
		const go = (...list) =>
			run(() => {
				turn(...list);
				if (!over && asleep()) throw Error("all goroutines are asleep - deadlock!");
			});
		turn.go = go;
		go(work, ...list);
		//goweb:end
		//goweb:if !turns
		run(() => work(...list));
		//goweb:end
	};
	say("up", "");
};
