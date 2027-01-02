package emit

import (
	"go/types"
	"maps"
	"slices"
)

// Goroutines run in turns: one goes on until it ends or has to wait, and nothing interrupts it
// before that. Which one is next is what a native program does with one processor, see runqput
// and runqget in Go's runtime/proc.go. (Go's own WebAssembly takes them in their turn only.)
//
// Everything begins with an event. A function of the page runs as a goroutine then, and after it
// all others that can go on, until all of them wait. If that takes long, the browser gets a turn
// from time to time.

func init() {
	addPieces(map[string]string{
		// $pool has the goroutines that can go on. The next one is x, which was started or woken
		// last. Then come those in the list from f to l. me is the one that runs. r of a
		// goroutine is its generator.
		"$pool": `const $pool={}`,
		"$wake": `const $wake=g=>{const o=$pool.x;$pool.x=g;o&&$join($pool,o)}`,
		"$go":   `const $go=(f,...a)=>{f||$limit("go of nil func value");const g={r:{next:()=>(g.r=$may(f(...a))).next()}};$wake(g)}`,
		// runtime.Goexit ends one by throwing $exit, see extensions.
		"$exit":         `const $exit=$pool.exit={}`,
		"$Goexit":       `const $Goexit=()=>{throw $exit}`,
		"$NumGoroutine": `const $NumGoroutine=()=>$pool.n`,
		// A coroutine c for package iter: the goroutine g on its other side is a new one that calls
		// f(c), or the one that has changed sides last. It goes on at once when somebody does.
		"$newcoro":    `const $newcoro=f=>{const c={},g=c.g={r:{next:()=>(g.r=function*(){try{yield*$may(f(c))}finally{$pool.c=c.g}}()).next()}};return c}`,
		"$coroswitch": `function*$coroswitch(c){const p=$pool;p.c=c.g;c.g=p.me;yield}`,
		// $drive lets them run until all wait, or returns 1 when it is the browser's turn. ring
		// does what is due by the clock and says whether there was something, see $due. more
		// brings those back that have called runtime.Gosched. The clock has no say in who is next,
		// so that a page does the same each time. But two that wake each other for ever would
		// leave nothing for all others. So after h turns, it's the turn of the first in the list.
		"$drive": `const $drive=()=>{const p=$pool,t=performance.now();for(let g,k=0;;){if(!(++k&63)){if(performance.now()-t>10)return 1;p.ring?.();p.late?.()}if((g=p.x)&&!(p.f&&(p.h=-~p.h)>1e4))p.x=0;else if(g=p.f){$quit(g);p.h=0}if(g){p.me=g;g.r.next()}else if(!p.more?.()&&!p.ring?.())return}}`,
		// $turn runs a function of the page, if there is one, and then all others. The browser's
		// side says in $turn.go how it wants to be asked for another turn.
		"$turn": `const $turn=(f,...a)=>{f&&$go(f,...a);$drive()?$soon():$pool.rest?.()}`,
		"$soon": `const $soon=()=>{if(!$pool.s){const c=$pool.s=new MessageChannel;c.port1.onmessage=()=>{c.port1.close();$pool.s=0;$turn.go()};c.port2.postMessage(0)}}`,
		// Go looks at those who gave up their turn only when no other can go on, or now and then.
		// Here, that is after some 10,000 turns of others, so that a page does the same each time.
		"$Gosched": `function*$Gosched(){const p=$pool,q=p.gave||={k:0};p.more||=()=>{let g=q.f;q.k=0;if(!g)return;for(;g=q.f;$join(p,g))$quit(g);return 1};p.late||=()=>{if(q.f&&++q.k>150)p.more()};$idle(q);yield}`,
		// $idle puts the goroutine that runs into a list, although it doesn't have to wait. So where
		// nothing can wait, $now goes on at once: that's what t is for. Start-up code has no goroutine.
		"$idle": `const $idle=q=>{const p=$pool;p.t=1;$join(q,p.me||={})}`,
		// $pause is for tests.
		"$pause": `function*$pause(){yield*$Gosched()}`,

		// $due has the timers that are set, in the order of the moments w at which they are due.
		// f does what a timer is for. The browser has one timer for the first of them.
		"$due":  `const $due=(Object.assign($pool,{ring(){const t=$due[0];if(t&&t.w<=$nano()){$due.shift();t.i=0;t.f();return 1}},rest(){const w=$due[0]?.w;if(w!=$pool.at){clearTimeout($pool.id);if($pool.at=w)$pool.id=setTimeout(()=>{$pool.at=0;$turn.go()},Math.min(Math.max(0,Math.ceil((w-$nano())/1e6)),2**31-1))}}}),[])`,
		"$nano": `const $nano=()=>Math.trunc(performance.now()*1e6)`,
		// $plan puts a timer where it belongs. One with a channel is only there while somebody
		// waits for that: then nothing has to happen for one that everybody has forgotten.
		"$plan":  `const $plan=t=>{if(t.i){$due.splice($due.indexOf(t),1);t.i=0}if(t.w&&(!t.q||t.q.f)){let i=0,j=$due.length;for(;i<j;){const m=i+j>>1;$due[m].w>t.w?j=m:i=m+1}$due.splice(i,0,t);t.i=1}}`,
		"$sleep": `function*$sleep(d){const g=$pool.me;$plan({w:$nano()+Number(d),f:()=>$wake(g)});yield}`,
		// The timer of a Timer or Ticker t is t.r, with the period p. $rings is for those with a
		// channel. q has those who wait for the channel. Whoever comes when the timer is due
		// already gets the time at once. $calls is for those with a function.
		"$rings":  `const $rings=t=>{const c=t.C,q=c.r,r=t.r={q,f(){const w=$pick(q);if(w){w.v=[$tick(r),true];$wake(w.g)}$plan(r)}};q.on=()=>$plan(r);c.t=()=>!q.f&&r.w&&r.w<=$nano()?$tick(r):0}`,
		"$tick":   `const $tick=r=>{const d=$nano()-r.w;r.w=r.p&&r.w+r.p*(1+Math.floor(d/r.p));return $go{time.ago}(d)}`,
		"$calls":  `const $calls=(t,f)=>{const r=t.r={f(){r.w=0;$go(f)}}}`,
		"$resets": `const $resets=(t,d,p)=>{const r=t.r,on=r.w>0;r.w=d<0?0:$nano()+Number(d);r.p=Number(p);$plan(r);return on}`,

		// A semaphore is a number behind the pointer p, with those who wait for it in p.q. Who
		// comes back gets to the front of the list. With pass, the next one has it for sure.
		"$semacquire": `function*$semacquire(p,first){for(;!p.$;){const w={g:$pool.me},q=p.q||={};if(first&&q.f){w.q=q;w.p=null;w.n=q.f;q.f=q.f.p=w}else $join(q,w);yield;if(w.t)return}p.$--}`,
		"$semrelease": `const $semrelease=(p,pass)=>{p.$++;const w=p.q?.f;if(w){$quit(w);if(pass&&p.$){p.$--;w.t=1}$wake(w.g)}}`,
		"$giveWay":    `function*$giveWay(){$idle($pool);yield}`,
	})
	waits := func(b *builder, args []types.Type) bool { return b.had["$pool"] }
	facts["runtime.waits"], facts["sync.waits"], facts["internal/sync.waits"] = waits, waits, waits
	facts["iter.exits"] = func(b *builder, args []types.Type) bool { return b.had["$Goexit"] }
}

// extensions says what the other pieces of the runtime need in a page that has one of these. Of
// the texts, the second of each two takes the place of the first.
var extensions = map[string]map[string][]string{
	"$pool": nil, // the page has goroutines: see the facts above
	// The deferred functions of the goroutine run, and recover gives them nil. Neither another
	// panic nor who recovers from that can keep the goroutine from ending.
	"$Goexit": {
		"$run":   leaving,
		"$runs":  leaving,
		"$drive": {"g.r.next()", "try{g.r.next()}catch(e){if(e!==$exit)throw e}"},
	},
	"$NumGoroutine": {
		"$pool":    {"{}", "{n:0}"},
		"$go":      {"$wake(g)", "$pool.n++;$wake(g)"},
		"$newcoro": {"return c", "$pool.n++;return c"},
		"$drive":   {"g.r.next()", "let d=1;try{d=g.r.next().done}finally{d&&p.n--}"},
	},
	"$idle": {"$now": {"const s=$may(r).next();", "const g=$may(r);$pool.t=0;let s=g.next();for(;!s.done&&$pool.t;s=g.next()){$pool.t=0;$quit($pool.me)}"}},
	// An element has a place in the address of its list, and the first field that of its struct.
	"$Ref": {"$addressOf": {
		"const s=v instanceof $Slice,a=s?v.a:v;", "const s=v instanceof $Slice,r=v instanceof $Ref&&(v.k>=0||Object.keys(v.o)[0]===v.k),a=s?v.a:r?v.o:v;",
		"(s?v.o*8:0)", "(s?v.o*8:r&&v.k>0?v.k*8:0)",
	}},
	// Who is on the other side comes before all others.
	"$newcoro": {"$drive": {"if((g=p.x)", "if(g=p.c)p.c=0;else if((g=p.x)"}},
}

var leaving = []string{"let p=", "let x=0,p=", "if(p&&p.over)p=0;", "if(p&&p.over)p=0;if(p){x||=p.e===$exit||p.e.exit;if(p.e===$exit)p=0}", "if(p)throw p.e}", "if(p){p.e.exit=x;throw p.e}if(x)throw $exit}"}

// extended returns the code of a piece with what this page needs in it.
func (b *builder) extended(name, code string) string {
	for _, with := range slices.Sorted(maps.Keys(b.had)) {
		code = replaced(name, code, extensions[with][name])
	}
	return code
}
