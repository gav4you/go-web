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
})((()=>{class C{constructor(a,o,n,c,u){this.a=a;this.o=o;this.n=n;this.c=c;this.u=u}toJSON(){return this===A?null:this.a.slice(this.o,this.o+this.n)}}const R=(s,v,z,dup,set)=>{const n=s.n+v.length;if(!v.length)return s;if(n<=s.c){for(let i=0,k=s.o+s.n;i<v.length;i++,k++)set&&s.a[k]?set(s.a[k],v[i]):s.a[k]=v[i];return new C(s.a,s.o,n,s.c,s.u)}const a=s.a.slice(s.o,s.o+s.n);if(dup)for(let i=0;i<a.length;i++)a[i]=dup(a[i]);for(const x of v)a.push(x);return new C(a,0,n,L(n,s.c,z),1)};const S=(s,i)=>i>=0&&i<s.n?s.a[s.o+i]:Z(i,s.n);const I=s=>{let n=s.length;for(let i=0;i<s.length;i++){const c=s.charCodeAt(i);if(c>>10==54){n+=2;i++}else if(c>127&&c>>10!=55)n+=c>2047?2:1}return n};const T=(s,d)=>{let x=M(s,0,d);if(x>=0){const q=/[^ \t\r\n]/g;q.lastIndex=x;x=(x=q.exec(s))&&[12,x.index]}return x};const U=(s,i)=>{let b;do{b=i=s.indexOf('"',i+1);while(s[--b]=="\\");}while((i-b)%2<1);return i+1};const V=(m,k=0)=>{const e=Error(m);e.$=k;throw e};const W=s=>s.replace(/\u0131/g,"\ud800").toUpperCase().toLowerCase()+s.length;const X=(m,k,z)=>m?.get(k)??z;const J=(s,dup)=>{const v=s.a.slice(s.o,s.o+s.n);return dup?v.map(x=>dup(x)):v};const K=a=>new C(a,0,a.length,a.length);const D=(f,t,e)=>{const c=B(f),i=f.i;F(f);c==110||$j(f,$f(c),t,c==91||c==123?i+1:f.i,e)};const B=f=>{let c;while((c=f.s.charCodeAt(f.i))<33||c==44||c==58)f.i++;return c};const Y=m=>{throw Error(m)};const Z=(i,n)=>V("index out of range ["+i+"]"+(i<0?"":" with length "+n));const $a=(s,h,k,r,t,n,u)=>{h[k];let x=T(s);if(x)return $h(s,x);const f={s,i:0,e:null,o:[],t,n,u};r(f,h,k);while(x=f.o[f.o.length-1])(B(f)|32)==125?(f.i++,f.o.pop(),x.end?.()):x.go();return f.e};const $b=(t,r,z,w,dup)=>{const all=({a,o,c,u})=>{for(let j=o;j<o+c;j++)if(a[j]===undefined)a[j]=z();return new C(a,o,c,c,u)};return(f,h,k)=>{const b=B(f);if(b==110){f.i+=4;h[k]=A}else if(b!=91)D(f,t);else{f.i++;let i=0,{c}=h[k]=all(h[k]);f.o.push({go(){let l=h[k];if(i==c){if(l.n==l.c)l=new C(J(l,dup),0,0,L(l.n+1,l.n,w),1);l=h[k]=all(l);c=l.c}if(i>=l.n)Y("reflect: slice index out of range");this.k=i;r(f,l.a,l.o+i++)},end(){if(!i)return h[k]=K([]);const{a,o,c,u}=h[k];if(i>c)Y("reflect: slice length out of range in SetLen");h[k]=new C(a,o,i,c,u)}})}}};const $c=(t,r,z,q,m)=>(f,h,k)=>{const c=B(f);if(c==110){f.i+=4;h[k]=null}else if(c!=123)D(f,t);else{f.i++;h[k]||=m?m():new Map;let n,x;f.o.push({go(){this.end();const i=f.i,s=this.k=G(f);n=q?q(f,s,i):s;n===undefined?F(f):r(f,x=[(m&&h[k].has(n),z())],0)},end(){x&&h[k].set(n,x[0]);x=0}})}};const $d=(t,g,q=W)=>{let m,l;const y=(m,a={__proto__:null})=>{for(const n in m)m[n][2]||(a[q(n)]??=m[n]);return a};return(f,h,k)=>{if(B(f)==123){f.i++;const o=h[k];m||=g();f.o.push({go(){const n=this.k=G(f),e=m[n]||(l||=y(m))[q(n)];if(e)e[1](f,o,e[0]);else{f.u&&(f.e||=f.u(n));F(f)}}})}else D(f,t)}};const L=(n,c,z)=>{let r=n>2*c?n:2*c;if(n<=2*c&&c>255)for(r=c;(r+=r+768>>2)<n;);const w=Math.abs(z),b=r*w,h=z<0&&b>512?8:0;return b?Math.floor((b>32760?Math.ceil(b/8192)*8192:$A.find(x=>x>=b+h)-h)/w):n};const $e=t=>(f,h,k)=>{B(f)==34?h[k]=G(f):D(f,t)};const M=(s,i,d=0,h={o:[]})=>{const{o}=h,run=/[^"\\\x00-\x1f]*/y,esc=/\\(?:["\\/bfnrt]|u[\da-fA-F]{4})/y,num=/-?(?:(?:0|[1-9]\d*)(?:\.(?!\d)|(?:\.\d+)?(?:e[-+]?\d*)?))?/iy;let{key,on}=h,c,m,j;const blank=()=>{let c;while((c=s.charCodeAt(i))==32||c==10||c==13||c==9)i++;return c};for(;;on=0){h.i=i;h.key=key;h.on=on;if(!on){c=blank();if(key&&c!=34)return[2,i];if(c==34){for(i++;;){run.lastIndex=i;run.test(s);i=esc.lastIndex=run.lastIndex;if(s[i]=='"')break;if(s[i]!="\\")return[3,i];if(!esc.test(s))return[/^\\(u[\da-fA-F]{0,3})?$/.test(s.slice(i,i+9))?0:4,i];i=esc.lastIndex}i++}else if(c==45||c>47&&c<58){num.lastIndex=i;m=num.exec(s)[0];j=i+m.length;if(/\D$/.test(m))return j<s.length?[5,j]:[0,i];if(j==s.length&&o[0])return[0,j];i=j}else if(m={110:"null",116:"true",102:"false"}[c]){for(j=0;j<m.length;j++,i++)if(s[i]!=m[j])return[6,i,"in literal "+m+" (expecting '"+m[j]+"')"]}else if(c==123||c==91){if(o.length+d>9999)return[7,i];i++;m=blank();if(m!=m)return[0,i];if(m!=c+2){o.push(c+2);key=c==123;continue}i++}else return[1,i];if(key){if(blank()!=58)return[8,i];i++;key=false;continue}}for(;;){const t=o[o.length-1];if(!t)return i;h.i=i;h.on=1;c=blank();if(c==44){i++;key=t==125;break}if(c!=t)return[t==125?9:10,i];o.pop();i++}}};const F=f=>{B(f);const i=f.i;return f.s.slice(i,f.i=M(f.s,i))};const $f=c=>({34:"string",91:"array",102:"bool",110:"null",116:"bool",123:"object"})[c]||"number";const $g=s=>s.replace(/[\ud800-\udfff]+/g,x=>x.replace(/[\ud800-\udfff]/gu,"\ufffd"));const G=f=>{const x=f.s.slice(f.i+1,(f.i=U(f.s,f.i))-1);return x.includes("\\")?$g(JSON.parse('"'+$g(x)+'"')):$g(x)};const $h=(s,[w,i,l=""],a=0)=>{if(i==s.length){w=0;i-=(/(?:[\udcc2-\udcf4]|\udce0[\udca0-\udcbf]|[\udce1-\udcec\udcee\udcef][\udc80-\udcbf]|\udced[\udc80-\udc9f]|(?:\udcf0[\udc90-\udcbf]|[\udcf1-\udcf3][\udc80-\udcbf]|\udcf4[\udc80-\udc8f])[\udc80-\udcbf]?)$/.exec($i(s))||[""])[0].length}const c=w==4?s.slice(i,i+(l?13:7)):w?String.fromCodePoint(s.codePointAt(i)):"",n=I(c);return $p(w||13,a+I(s.slice(0,i))+(w==4?Math.min(n,c[1]=="u"?6:2):n),c,l)};const $i=s=>/(?:[\ud800-\udbff].)?([\udc80-\udcff]{0,3})$/.exec(s.slice(-4))[1];const N=()=>class{constructor(v){this.$=v}};const $j=(f,v,t,i,e=null)=>{f.e||=$q(v,t,I(f.s.slice(0,i)),f.o.length?f.t:"",f.o.map(x=>(""+x.k).replace(/~/g,"~0").replace(/\//g,"~1")).join("."),e)};function $k(){return{Tried:false,Sending:false,Wrong:null}}function $l(){return{Fields:null}}function $m(){return{effects:A}}function $n(o){return{...o,Op:o.Op}}function H(){return{Op:"",ID:"",Name:"",Text:"",Num:0,On:false,List:A}}function $o(o){return{...o,Name:o.Name}}function $p(a,b,c,d){return new P({Offset:b,why:a,near:c,part:d});}function $q(a,b,c,d,e,f){return new Q({Value:a,Offset:c,Struct:d,Field:e,Err:f,typ:b});}function $r(a,b,c){O(b,"order","novalidate","");}function $s(a,b,c){let d=$w($v($o(c)),"example");for(let f=0,e=K(["recipes","guide","story"]);f<e.n;f++){let g=e.a[e.o+f];$z(b,"example-"+g,g===d);if(g===d){O(b,"show-"+g,"aria-current","true");}else{$y(b,"show-"+g,"aria-current");}}}function $t(a,b,c){if(c.Gone){$x(b,"status","There is a newer version of this page, but you can still send your answers.");}else if(c.Failed){$x(b,"status","Something did not load: "+c.Reason+". Your answers are still here, and nothing was sent. Please press Send to try again.");}else if(c.Slow){$x(b,"status","This page takes longer than usual to load. Your answers are still here.");}}function E(a,b){a.effects=R(a.effects,[$n(b)],-104);}function $u(a){let b=a.effects;a.effects=A;return b;}function $v(a){let b=$l();let c=$a(a.Value,[b],0,$B,"");if(c!==null){return null;}return b.Fields;}function $w(a,b){let c=X(a,b,A);if(c.n>0){return S(c,0)??null;}return "";}function $x(a,b,c){E(a,{...H(),Op:"text",ID:b,Text:c});}function O(a,b,c,d){E(a,{Op:"attr",ID:b,Name:c,Text:d,Num:0,On:true,List:A});}function $y(a,b,c){E(a,{...H(),Op:"attr",ID:b,Name:c});}function $z(a,b,c){E(a,{...H(),Op:"show",ID:b,On:c});}const A=new C([],0,0,0);const $A=(()=>{let n=0;const f=(k,s)=>[...s].map(c=>n+=k*parseInt(c,36));return[...f(8,"111122222222222222444444448888"),...f(128,"11111122233125646321aa245ba6gg5bamlbw")]})();const P=N();const Q=N();const $B=$d("struct { Fields web.Form }",()=>({__proto__:null,Fields:["Fields",$c("web.Form",$b("[]string",$e("string"),()=>"",-16),()=>A)]}));return((state,browser)=>((p) => {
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
let ask = fetch;
ask(address, { ...init, signal: abort.signal })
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
if (x.textContent != e.Text || x.firstElementChild) x.textContent = e.Text;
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
const plain = !x.hasAttribute("tabindex") && x.matches("a:not([href]), audio:not([controls]), video:not([controls])");
if (x == document.activeElement || (x.tabIndex >= 0 && !plain)) return;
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
})({state,browser,event:()=>({Value:"",OK:false,Status:0,Body:""}),take:()=>J($u(browser)),start(){},open:$r,loading:$t,actions:[["example",$s,"submit","examples","",3],["typed","form","input","order","",1],["send","form","submit","order","",3],["answer","form"],["slow","form"]],adapters:[],shared:{$Slice:C,$byteLen:I,$fault:V,$get:X,$items:J,$list:K,$read:$a,$rmap:$c,$robj:$d,$room:L,$rtext:$e,$type:N,web$Effect$zero:H,web$Event$copy:$o,json$syntaxError:$p,web$Browser$Do:E,web$Event$Form:$v,web$Form$Get:$w,web$Browser$SetText:$x,web$Browser$SetAttr:O,web$Browser$RemoveAttr:$y,web$Browser$Show:$z,$nil:A,in$$json$SyntaxError:P,in$$json$UnmarshalTypeError:Q}}))($k(),$m())}));
//# sourceMappingURL=landing-d0141544e8b6d562.js.map
