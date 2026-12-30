((make) => {
const digest = (address) => String(/-[0-9a-f]{16}\.js/.exec(address));
const own = digest(import.meta.url);
const stop = (why) => {
document.getElementById("goweb-stopped")?.removeAttribute("hidden");
throw Error(why);
};
const shared = (document.goweb = document.goweb || {});
let run;
let at;
let tell;
let timer;
const end = (records) => {
if (!tell) return;
const nodes = [];
for (const { removedNodes, previousSibling } of [...records].reverse()) nodes.splice(nodes.indexOf(previousSibling) + 1, 0, ...removedNodes);
gone(nodes, at);
tell(false);
tell = undefined;
};
const place = "goweb fields";
const fields = (from = [document]) => {
const count = {};
const any = "input,textarea,select option";
return from.flatMap((x) => [...(x.matches?.(any) ? [x] : []), ...x.querySelectorAll(any)])
.filter((x) => !/^(password|hidden|file)$/.test(x.type) && !x.closest("[autocomplete=off]"))
.map((x) => {
const { type, id, name } = x.closest("select") || x;
const key = [type, id, name].join();
count[key] = (count[key] || 0) + 1;
return [key + count[key], x, x.localName == "option" ? "Selected" : /^(checkbox|radio)$/.test(type) ? "Checked" : "Value"];
});
};
const here = () => location.href.split("#")[0];
const gone = (from, at) => {
const kept = { at };
for (const [key, x, what] of fields(from.filter((x) => x.querySelectorAll))) kept[key] = x[what.toLowerCase()];
delete shared.left?.[at];
return ((shared.fields = shared.fields || {})[at] = kept);
};
const last = () => {
const at = here();
const left = shared.left?.[at];
return left ? gone([...left], at) : shared.fields?.[at];
};
const again = (kept = last()) => {
try {
sessionStorage.setItem(place, JSON.stringify(kept || null));
} catch {
}
location.reload();
};
const fill = () => {
let kept = shared.back == location.href && last();
shared.back = "";
try {
kept = kept || JSON.parse(sessionStorage.getItem(place));
sessionStorage.removeItem(place);
} catch {}
if (kept?.at != here()) return;
for (const [key, x, what] of fields()) {
const now = what.toLowerCase();
if (key in kept && x[now] != kept[key] && x[now] == x["default" + what]) x[now] = kept[key];
}
};
const down = (shared.down = shared.down || {});
const scroll = () => scrollTo({ top: down[location.href], behavior: "instant" });
if (!shared.htmx) {
shared.htmx = true;
let from = location.href;
let asked;
const leave = () => {
if (from == location.href) return;
if (!asked) down[from] = scrollY;
from = location.href;
};
const ask = (xhr) => {
leave();
asked?.abort();
asked = xhr;
};
const on = (name, f) => addEventListener("htmx:" + name, f);
on("beforeSwap", () => asked || (from = location.href));
on("pushedIntoHistory", () => ask());
on("replacedInHistory", () => ask());
addEventListener("popstate", leave, true);
on("historyCacheHit", () => ask());
on("historyCacheMiss", ({ detail: { xhr } }) => {
ask(xhr);
xhr.onerror = () => again();
});
on("historyCacheMissLoadError", () => again());
on("historyRestore", ({ detail }) => {
asked = undefined;
if (!detail.cacheMiss) return shared.fields?.[here()] && again();
Promise.resolve().then(scroll);
});
}
const look = (first, records = []) => {
const [next, another] = document.querySelectorAll("#goweb");
if (another) {
timer = timer || setTimeout(stop, 2000, "one document can only have one page of Go code");
return;
}
timer = clearTimeout(timer);
if (tell && next?.dataset.run == run) return tell(true);
end(records);
if (!next) return;
const early = document.querySelector("[data-turbo-preview],.htmx-settling");
const mine = digest(next.dataset.code) == own || (first && own == "null");
if (early || !mine) {
if (!next.dataset.run) dispatchEvent(new CustomEvent("goweb-early"));
return;
}
if (next.dataset.run) {
timer = setTimeout(() => {
if (shared.back) return again(last() || gone([document], here()));
run = next.dataset.run;
tell = () => {};
stop("another script has put an old copy in the place of the page");
});
return;
}
shared.end?.(records);
shared.end = end;
run = next.dataset.run = Math.random();
if (first || shared.back) fill();
at = here();
tell = make();
};
if (document.readyState != "complete" && shared.at == location.href && own != "null" && digest(document.getElementById("goweb")?.dataset.code) != own) stop("the page has no element goweb for this code. What Body returns belongs at the end of its body, and Head and Body have to come from the same page");
new MutationObserver((records) => look(false, records)).observe(document, { childList: true, subtree: true });
addEventListener("htmx:afterSettle", () => look());
addEventListener("popstate", ({ state }) => {
if (!state) return tell && here() == at && (shared.back = "");
if (!state.goweb || state.turbo || state.htmx) return;
again();
}, true);
const back = shared.back == location.href;
look(true);
if (back && !scrollY) scroll();
})((()=>{class B{constructor(a,o,n,c,u){this.a=a;this.o=o;this.n=n;this.c=c;this.u=u}toJSON(){return this===A?null:this.a.slice(this.o,this.o+this.n)}}const O=(s,v,z,dup,set)=>{const n=s.n+v.length;if(!v.length)return s;if(n<=s.c){for(let i=0,k=s.o+s.n;i<v.length;i++,k++)set&&s.a[k]?set(s.a[k],v[i]):s.a[k]=v[i];return new B(s.a,s.o,n,s.c,s.u)}const a=s.a.slice(s.o,s.o+s.n);if(dup)for(let i=0;i<a.length;i++)a[i]=dup(a[i]);for(const x of v)a.push(x);return new B(a,0,n,J(n,s.c,z),1)};const P=(s,i)=>i>=0&&i<s.n?s.a[s.o+i]:U(i,s.n);const Q=(m,k=0)=>{const e=Error(m);e.$=k;throw e};const R=s=>s.replace(/\u0131/g,"?").toUpperCase().toLowerCase();const S=(m,k,z)=>m&&m.has(k)?m.get(k):z;const G=(s,dup)=>{const v=s.a.slice(s.o,s.o+s.n);return dup?v.map(x=>dup(x)):v};const H=a=>new B(a,0,a.length,a.length);const T=m=>{throw Error(m)};const U=(i,n)=>Q("index out of range ["+i+"]"+(i<0?"":" with length "+n));const V=(s,o,r,b)=>{if(!o)return $i("json: Unmarshal(nil)");try{JSON.parse(s)}catch{return $g("invalid JSON")}let e=null,most=0,x;const open=[],f=(t,x)=>{e||=$h("json: cannot unmarshal "+(x===null?"null":Array.isArray(x)?"array":typeof x)+" into Go value of type "+t)};f.each=(n,g,end)=>{open.push([0,n,g,end])};let v=$a(s,f,x=>most=Math.max(most,x));if(most>1e4)return $g("exceeded max depth");if(f.k)v=$a(s,f);r(v,b?o:[o],b?"$":0,f);while(x=open[open.length-1])if(x[0]<x[1])x[2](x[0]++);else{open.pop();x[3]?.()}return e};const W=(r,z,w,dup)=>{const all=({a,o,c,u})=>{for(let j=o;j<o+c;j++)if(a[j]===undefined)a[j]=z();return new B(a,o,c,c,u)};return(v,h,k,f)=>{if(v===null)h[k]=A;else if(!Array.isArray(v))f("a slice",v);else if(!v.length)h[k]=H([]);else{let{c}=h[k]=all(h[k]);f.each(v.length,i=>{let l=h[k];if(i==c){if(l.n==l.c)l=new B(G(l,dup),0,0,J(l.n+1,l.n,w),1);l=h[k]=all(l);c=l.c}if(i>=l.n)T("reflect: slice index out of range");r(v[i],l.a,l.o+i,f)},()=>{const{a,o,c,u}=h[k];if(v.length>c)T("reflect: slice length out of range in SetLen");h[k]=new B(a,o,v.length,c,u)})}}};const X=(q,r,z)=>(v,h,k,f)=>{if(v===null)h[k]=null;else if(typeof v!="object"||Array.isArray(v))f("a map",v);else{h[k]||=new Map;const l=Object.keys(v);f.each(l.length,i=>{const n=q(I(l[i],f),f),x=[z()];if(n===undefined)return;f.each(1,()=>h[k].set(n,x[0]));r(v[l[i]],x,0,f)})}};const I=(n,f)=>f.k?n.slice(n.indexOf(":")+1):n;const Y=g=>{let t;return(v,h,k,f)=>{if(v===null)return;if(typeof v!="object"||Array.isArray(v))return f("a struct",v);t||=g();const o=h[k],l=Object.keys(v);f.each(l.length,i=>{const n=I(l[i],f),e=t[n]||t[Object.keys(t).find(x=>x.length==n.length&&R(x)==R(n))??""];if(e)e[1](v[l[i]],o,e[0],f)})}};const J=(n,c,z)=>{let r=n>2*c?n:2*c;if(n<=2*c&&c>255)for(r=c;(r+=r+768>>2)<n;);const w=Math.abs(z),b=r*w,h=z<0&&b>512?8:0;return b?Math.floor((b>32760?Math.ceil(b/8192)*8192:$s.find(x=>x>=b+h)-h)/w):n};const Z=(v,h,k,f)=>{typeof v=="string"?h[k]=D(v):v===null||f("string",v)};const $a=(s,f,deep)=>{const token=/["{}[\]]|-?\d[-+.\w]*/g,colon=/\s*:/y,open=[];let out="",at=0,n=0,m,k=false;const put=(i,j,x)=>{out+=s.slice(at,i)+x;at=j};f.n=[];while(m=token.exec(s)){const c=m[0],i=m.index;let j=token.lastIndex;if(c=='"'){for(let odd=1;odd;){j=s.indexOf('"',j)+1;let b=j-2;while(s[b]=="\\")b--;odd=(j-b)%2}token.lastIndex=colon.lastIndex=j;if(colon.test(s))if(f.k)put(i,i+1,'"'+n+++":");else{const x=JSON.parse(s.slice(i,j)),l=open[open.length-1];k||=l.has(x)||/^([-+]|0\d)/.test(x);l.add(x)}}else if(c=="{"||c=="[")deep?.(open.push(new Set));else if(c=="}"||c=="]")open.pop();else if(/[.eE]/.test(c))put(i,j,f.n.push(c)-.5);else if(c.length>15)put(i,j,f.n.push(BigInt(c))-.5)}f.k||=k;return JSON.parse(out+s.slice(at))};const D=s=>s.replace(/[\ud800-\udfff]/gu,"\ufffd");const E=()=>class{constructor(v){this.$=v}};function $b(){return{Tried:false,Sending:false,Wrong:null}}function $c(){return{Fields:null}}function $d(){return{effects:A}}function $e(o){return{...o,Op:o.Op}}function F(){return{Op:"",ID:"",Name:"",Text:"",Num:0,On:false,List:A}}function $f(o){return{...o,Name:o.Name}}function $g(a){return new M({msg:a});}function $h(a){return new N({msg:a});}function $i(a){return new L({msg:a});}function $j(a,b,c){K(b,"order","novalidate","");}function $k(a,b,c){let d=$n($m($f(c)),"example");for(let f=0,e=H(["recipes","guide","story"]);f<e.n;f++){let g=e.a[e.o+f];$r(b,"example-"+g,g===d);if(g===d){K(b,"show-"+g,"aria-current","true");}else{$q(b,"show-"+g,"aria-current");}}}function $l(a,b,c){if(c.Gone){$p(b,"status","There is a newer version of this page, but you can still send your answers.");}else if(c.Failed){$p(b,"status","Something did not load: "+c.Reason+". Your answers are still here, and nothing was sent. Please press Send to try again.");}else if(c.Slow){$p(b,"status","This page takes longer than usual to load. Your answers are still here.");}}function $m(a){let b=$c();let c=V(D(a.Value),b,$t);if(c!==null){return null;}return b.Fields;}function $n(a,b){let c=S(a,b,A);if(c.n>0){return P(c,0)??null;}return "";}function C(a,b){a.effects=O(a.effects,[$e(b)],-104);}function $o(a){let b=a.effects;a.effects=A;return b;}function $p(a,b,c){C(a,{...F(),Op:"text",ID:b,Text:c});}function K(a,b,c,d){C(a,{Op:"attr",ID:b,Name:c,Text:d,Num:0,On:true,List:A});}function $q(a,b,c){C(a,{...F(),Op:"attr",ID:b,Name:c});}function $r(a,b,c){C(a,{...F(),Op:"show",ID:b,On:c});}const A=new B([],0,0,0);const $s=(()=>{let n=0;const f=(k,s)=>[...s].map(c=>n+=k*parseInt(c,36));return[...f(8,"111122222222222222444444448888"),...f(128,"11111122233125646321aa245ba6gg5bamlbw")]})();const L=E();const M=E();const N=E();const $t=Y(()=>({__proto__:null,Fields:["Fields",X(D,W(Z,()=>"",-16),()=>A)]}));return((state,browser)=>((p) => {
let config;
const actions = new Map(p.actions.map((a) => [a[0], a]));
const features = new Map();
let policy;
try {
policy = trustedTypes.createPolicy("goweb", {
createScriptURL: (x) => x,
});
} catch {
}
const pending = new Map();
let steps;
const queue = [];
let running = false;
let stopped = false;
let gone = false;
const end = new AbortController();
const attach = (target, on, f, capture) => target.addEventListener(on, f, { capture, signal: end.signal });
const home = document.baseURI;
let base = home;
const full = (address, from = base) => {
try {
const url = new URL(address, from);
if (url.origin == location.origin) url.username = url.password = "";
return url.href;
} catch {
return address;
}
};
const text = (s) => (s.toWellFormed ? s.toWellFormed() : new TextDecoder("utf-8", { ignoreBOM: true }).decode(new TextEncoder().encode(s)));
const find = (id) => {
const e = document.getElementById(id);
if (!e) throw Error("the page has no element " + id);
return e;
};
const run = (job, name) => {
if (stopped) return;
queue.push([job, name]);
if (running) return;
running = true;
while (queue.length && !stopped) {
try {
queue.shift()[0]();
} catch (e) {
stopped = true;
document.goweb.error = e;
setTimeout(() => {
throw e;
});
if (!gone) document.getElementById("goweb-stopped")?.removeAttribute("hidden");
}
}
running = false;
};
const step = (f, name, x) => {
f(p.state, p.browser, x);
const list = p.take();
if (config.trace) dispatchEvent(new CustomEvent("goweb", { detail: [name, x, list, p.state] }));
steps?.push([name, list]);
for (const e of list) {
if (gone && !/^(save|forget|cookie|put|post|postform|send|fire)$/.test(e.Op)) continue;
try {
e.ID = text(e.ID);
e.Name = text(e.Name);
e.Text = text(e.Text);
if (!effects[e.Op]) throw Error("no adapter for " + e.Op);
e.Num = Number(e.Num);
effects[e.Op](e);
} catch (x) {
if (x instanceof Error) Object.defineProperty(x, "message", { value: `${x.message}. The action ${name} asked for this` });
throw x;
}
}
};
const known = (name) => {
if (!actions.has(name)) throw Error("the page has no action " + name);
};
const fire = (name, x) =>
run(() => {
const a = actions.get(name);
if (!a) return;
const event = Object.assign(p.event(), { Name: name, OK: true, Time: Date.now() }, x);
if (typeof a[1] == "string") return wait(a[1], event);
step(a[1], name, event);
}, name);
const forms = new Map();
let native = false;
const submit = ([form, button]) => {
native = true;
form.requestSubmit(button?.form == form ? button : null);
native = false;
};
const status = (address) =>
new Promise((yes) => {
setTimeout(yes, 3000, 0);
fetch(full(address, home), { cache: "no-store" }).then((r) => yes(/html/.test(r.headers.get("content-type")) && r.ok ? 404 : r.status), () => yes(0));
});
const loading = (f, x) => p.loading && step(p.loading, "loading", { Feature: f.name, Slow: f.slow, Failed: false, Gone: false, Reason: "", ...x });
const wait = (name, event) => {
const f = features.get(name) || features.set(name, { name, waiting: [], tries: 0, slow: false }).get(name);
if (f.actions) return step(f.actions[event.Name], event.Name, event);
f.waiting.push(event);
loading(f);
if (!f.busy) load(f);
};
const load = async (f) => {
const [address, integrity] = config.modules[f.name];
const url = new URL(full(address, home));
if (f.tries++) url.searchParams.set("retry", Date.now());
const script = document.createElement("script");
f.busy = true;
const slow = setTimeout(() => {
f.slow = true;
run(() => f.waiting.length && loading(f));
}, 4000);
const limit = Error("no reply in time");
let timer;
const after = (ms) => new Promise((_, no) => (timer = setTimeout(no, ms, limit)));
const late = after(20000);
let tell;
try {
const checked = new Promise((yes, no) => {
const nonce = document.getElementById("goweb-code")?.nonce || "";
Object.assign(script, { type: "module", integrity, nonce, src: policy ? policy.createScriptURL(url) : url, fetchPriority: "high", onload: yes });
script.onerror = () => no(Error("the download failed"));
document.head.append(script);
});
await Promise.race([checked, late]);
const module = (await Promise.race([import(url), late])).default(p.shared);
add(module.adapters);
f.actions = module.actions;
tell = () => {
for (const x of f.waiting.splice(0)) fire(x.Name, x);
};
} catch (e) {
const got = e == limit ? 0 : await status(address);
tell = () => {
const waiting = f.waiting.splice(0);
if (!waiting.length) return;
const form = waiting.map((x) => forms.get(x.Name)).find((x) => x?.[0].requestSubmit);
if (form && got) return submit(form);
loading(f, { Failed: true, Gone: got == 404 || got == 410, Reason: e.message });
};
}
clearTimeout(slow);
clearTimeout(timer);
script.remove();
f.busy = f.slow = false;
run(tell);
};
const later = (f, ms) => {
let timer;
const wait = () => {
const now = Math.min(ms, 2 ** 31 - 1);
ms -= now;
timer = setTimeout(ms ? wait : f, now);
};
wait();
return () => clearTimeout(timer);
};
const hold = (name, stop) => {
known(name);
const set = pending.get(name) || pending.set(name, new Set()).get(name);
set.add(stop);
return () => set.delete(stop);
};
const drop = (name) => {
const set = pending.get(name) || [];
pending.delete(name);
for (const stop of set) {
set.delete(stop);
stop();
}
for (let i = queue.length; i--; ) if (queue[i][1] == name) queue.splice(i, 1);
for (const f of features.values()) f.waiting = f.waiting.filter((x) => x.Name != name);
};
const request = (e, init, done, address = full(e.Name)) => {
const abort = new AbortController();
const wanted = hold(e.ID, () => abort.abort());
let slow = false;
const expire = () => {
slow = true;
abort.abort();
};
let stop = later(expire, e.Num);
const reply = (x) => {
stop();
done?.();
if (wanted()) fire(e.ID, { ID: e.Name, ...x });
};
fetch(address, { ...init, signal: abort.signal })
.then(async (r) => {
if (r.status < 200 || r.status > 999) throw Error("no reply");
const x = { OK: r.ok, Status: r.status };
x.Body = text(await r.text());
reply(x);
})
.catch((x) => reply({ OK: false, Body: slow ? "no reply in time" : x.message }));
};
let kept = 0;
const send = (e, init, size = new Blob([String(init.body)]).size + 1000) => {
const keepalive = kept + size < 65000;
if (keepalive) kept += size;
request(e, { ...init, keepalive }, () => keepalive && (kept -= size));
};
const encoded = (form) => new URLSearchParams(Object.entries(form || {}).flatMap(([name, list]) => (list || []).map((x) => [name, x])));
const probe = document.createElement("form");
probe.appendChild(document.createElement("button")).name = "a";
Object.assign(probe.appendChild(document.createElement("input")), { type: "file", name: "b" });
const example = new FormData(probe, probe.firstChild);
const complete = example.has("a");
const wrong = example.get("b") === "" ? "input[type=file]" : "none";
const fields = (form, button) => {
const Fields = Object.create(null);
const lines = (s) => text(s).replace(/\r\n?|\n/g, "\r\n");
const field = document.createElement("input");
if (!complete && button?.name && button.type != "image") {
for (const [name, value] of [["type", "hidden"], ["name", button.name], ["value", button.value], ["form", button.getAttribute("form")]]) if (value != null) field.setAttribute(name, value);
button.before(field);
}
const data = new FormData(form, button);
field.parentNode?.removeChild(field);
const empty = [...document.querySelectorAll(wrong)].filter((x) => x.form == form).map((x) => x.name);
for (const [name, value] of data) {
if (typeof value == "string" && (value || !empty.includes(name))) (Fields[lines(name)] ||= []).push(lines(value));
}
const list = (name) => JSON.stringify(name) + ":[" + Fields[name].map((x) => JSON.stringify(x)) + "]";
return `{"Fields":{${Object.keys(Fields).map(list)}}}`;
};
const effects = {
text: (e) => {
const x = find(e.ID);
if (x.textContent != e.Text) x.textContent = e.Text;
},
attr: (e) => {
const x = find(e.ID);
const name = e.Name.toLowerCase();
if (name == "srcdoc" || (name.startsWith("on") && name in x)) throw Error(`page code can't set ${e.Name}, because that holds code`);
const code = /^(href|src|action|formaction|data|xlink:href)$/.test(name) && /^javascript:/i.test(e.Text.replace(/[\0- ]/g, ""));
if (!e.On) x.removeAttribute(e.Name);
else if (name == "style" && x.style) x.style.cssText = e.Text;
else x.setAttribute(e.Name, code ? "about:invalid" : e.Text);
if (/^(checked|selected|muted)$/.test(name) && name in x) x[name] = e.On;
if (name == "value" && x.localName == "input" && x.type != "file") x.value = e.Text;
},
show: (e) => {
const x = find(e.ID);
if ("hidden" in x) x.hidden = !e.On;
else x.style.display = e.On ? "" : "none";
},
enable: (e) => {
const x = find(e.ID);
if (!("disabled" in x)) throw Error(`the element ${e.ID} can't be switched off`);
x.disabled = !e.On;
},
focus: (e) => {
const x = find(e.ID);
x.focus(e.how);
if (x == document.activeElement || x.tabIndex >= 0) return;
x.tabIndex = -1;
x.focus(e.how);
},
postform: (e) => send(e, { method: "POST", body: encoded(JSON.parse(e.Text)), headers: {} }),
cancel: (e) => {
known(e.ID);
drop(e.ID);
},
after: (e) => {
let stop;
const wanted = hold(e.ID, () => stop());
stop = later(() => wanted() && fire(e.ID, {}), e.Num);
},
};
const leaving = [];
attach(window, "pagehide", () => leaving.forEach((f) => f()));
const add = (list) => {
for (const make of list)
Object.assign(effects, make({
find, fire, text, leaving,
}));
};
const heard = [];
let restored = false;
const places = [];
const listen = ([name, , on, id, keys, is]) => {
if (!on) return;
const form = is & 1;
const plain = is & 2;
const far = form && on != "submit";
let here = window;
const hear = (e) => {
try {
read(e);
} catch (x) {
run(() => {
throw x;
});
}
};
const read = (e) => {
if (plain && (native || stopped)) return;
if (stopped && (gone || on != "submit")) return;
const x = { ID: id || "" };
let t = e.target;
if (far && t != here && (!here || (t.form || t.closest?.("form")) != here)) return;
if (restored) x.Restored = true;
if (form) {
if (on == "submit") e.preventDefault();
if (plain) forms.set(name, [here, e.submitter]);
x.ID = t.getAttribute("id") || "";
x.Value = fields(here, e.submitter);
} else
if (t.currentTime >= 0) {
x.Num = Math.round(t.currentTime * 1000);
} else if (typeof t.value == "string") {
x.Value = text(t.value);
x.OK = t.type == "checkbox" ? t.checked : !t.validity?.badInput;
}
fire(name, x);
};
const place = () => {
const x = document.getElementById(id);
if (x == here) return;
here?.removeEventListener(on, hear);
here = x;
if (!far && here) attach(here, on, hear);
};
if (id) {
place();
if (!here && !(is & 4)) throw Error(`the page has no element ${id}, and the action ${name} isn't Optional`);
if (form && here && here.localName != "form") throw Error(`the element ${id} isn't a form, and the action ${name} needs one`);
places.push(place);
}
if (far || !id) attach(id ? document : window, on, hear);
if (/^(click|submit|keydown|pagehide)$/.test(on)) heard.push([on, () => (id ? here : document), hear]);
};
const early = [];
const now = (x) => JSON.stringify([x.value, x.checked, [...(x.selectedOptions || [])].map((o) => o.index)]);
const look = () => new Map([...document.querySelectorAll("input:not([type=image]),select,textarea")].map((x) => [x, now(x)]));
const came = (x) => {
if (x.type == "select-one") {
const list = [...x.options].map((o) => o.defaultSelected);
if (x.selectedIndex == Math.max(list.lastIndexOf(true), x.size < 2 ? 0 : -1)) return true;
} else if (x.options ? [...x.options].every((o) => o.selected == o.defaultSelected) : /^(checkbox|radio)$/.test(x.type) ? x.checked == x.defaultChecked : x.value == x.defaultValue) return true;
const form = document.createElement("form");
const copy = form.appendChild(x.cloneNode(true));
form.reset();
return now(x) == now(copy);
};
const changed = (x) => {
if (x.type == "radio" && !x.checked) return;
const seen = early.filter((e) => e.target == x);
restored = !seen.length;
for (const on of ["input", "change"]) if (restored || seen.some((e) => e.type == on)) x.dispatchEvent(new CustomEvent(on, { bubbles: true }));
restored = false;
};
const open = () => {
dispatchEvent(new CustomEvent("goweb-early", { detail: early }));
config = JSON.parse(document.getElementById("goweb").textContent);
if (config.hints && /^(127\.[\d.]+|\[::1\])$|(^|\.)(localhost|test)$/.test(location.hostname)) {
steps = [];
import(config.hints).then((m) => m.default(p, steps), () => (steps = null));
}
add(p.adapters);
p.start();
p.actions.forEach(listen);
let Saved = "";
let Blocked = false;
const written = [...look()].filter(([x]) => !came(x));
let loaded = new Map();
attach(window, "load", () => (loaded = look()));
attach(window, "pageshow", () => {
loaded.forEach((value, x) => value != now(x) && changed(x));
loaded.clear();
});
const Visit = [...crypto.getRandomValues(new Uint8Array(9))].map((n) => (n % 36).toString(36)).join("");
const start = { Data: document.getElementById("goweb-data").textContent, Saved, Blocked, Visit, Time: Date.now() };
step(p.open, "open", start);
for (const [x, value] of written) if (value == now(x)) changed(x);
};
const begin = () => {
run(open);
for (const e of early) {
if ((e.submitter || e.target).closest?.(":disabled")) continue;
for (let x = e.target; x; x = x.parentNode) for (const [on, here, hear] of heard) if (on == e.type && here() == x) hear(e);
}
early.length = 0;
};
document.getElementById("goweb-waiting")?.remove();
if (document.prerendering) document.addEventListener("prerenderingchange", begin, { once: true });
else begin();
return (here) => {
if (here) return places.forEach((f) => f());
gone = true;
leaving.forEach((f) => f());
stopped = true;
end.abort();
};
})({state,browser,event:()=>({Value:"",OK:false,Status:0,Body:""}),take:()=>G($o(browser)),start(){},open:$j,loading:$l,actions:[["example",$k,"submit","examples","",3],["typed","form","input","order","",1],["send","form","submit","order","",3],["answer","form"],["slow","form"]],adapters:[],shared:{$Slice:B,$fault:Q,$get:S,$items:G,$list:H,$read:V,$rmap:X,$robj:Y,$room:J,$rtext:Z,$str:D,$type:E,web$Effect$zero:F,web$Event$copy:$f,web$Event$Form:$m,web$Form$Get:$n,web$Browser$Do:C,web$Browser$SetText:$p,web$Browser$SetAttr:K,web$Browser$RemoveAttr:$q,web$Browser$Show:$r,$nil:A,in$$json$InvalidUnmarshalError:L,in$$json$SyntaxError:M,in$$json$UnmarshalTypeError:N}}))($b(),$d())}));
//# sourceMappingURL=landing-e5c680f3df7cb698.js.map
