// The browser adapter of package socket.
export default ({ fire, text, hold, over }) => {
	// The sockets by their action.
	const all = new Map();
	const closed = { OK: false, Value: "closed" };
	return {
		//goweb:if socket.open
		"socket.open": ({ ID, Name }) => {
			const address = new URL(Name, location.href);
			address.protocol = address.protocol.replace("http", "ws");
			all.get(ID)?.stop();
			const s = { tries: 0 };
			all.set(ID, s);
			let timer;
			let ended = false;
			s.stop = () => {
				ended = true;
				clearTimeout(timer);
				s.now?.close();
				wanted();
				if (all.get(ID) == s) all.delete(ID);
			};
			const wanted = hold(ID, s.stop);
			over(s.stop);
			const open = () => {
				const x = (s.now = new WebSocket(address));
				// A file would come as bytes, and page code has no use for them.
				x.binaryType = "arraybuffer";
				x.onopen = () => {
					if (ended) return;
					s.tries = 0;
					fire(ID, { Value: "opened" });
				};
				x.onmessage = ({ data }) => ended || fire(ID, { Body: text(typeof data == "string" ? data : new TextDecoder().decode(data)), Part: true });
				x.onclose = () => {
					if (ended) return;
					timer = setTimeout(open, Math.min(1000 * 2 ** s.tries++, 30000));
					fire(ID, closed);
				};
			};
			open();
		},
		//goweb:end
		//goweb:if socket.send
		"socket.send": ({ ID, Text }) => {
			const s = all.get(ID)?.now;
			if (s?.readyState == 1) s.send(Text);
			else fire(ID, closed);
		},
		//goweb:end
	};
};
