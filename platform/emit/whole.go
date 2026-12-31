package emit

// Whole numbers of any size, for package math/big. One has the form of an int64 in page code, a
// number where that has all digits and a BigInt otherwise, only that nothing cuts it off. So small
// ones, which are most of those in a price or a fraction, are nearly as fast as an int.
//
// Chrome has room for 2**30 bits in a BigInt, and Firefox and Safari for 2**20, which are about
// 315,000 decimal digits. Beyond that they throw a RangeError.
func init() {
	addPieces(map[string]string{
		"$fineBig": `const $fineBig=n=>{const x=Number(n);return Number.isSafeInteger(x)?x:n}`,
		"$addBig":  `const $addBig=(x,y)=>{if($plain(x,y)){const n=x+y;if(Number.isSafeInteger(n))return n}return $fineBig(BigInt(x)+BigInt(y))}`,
		"$subBig":  `const $subBig=(x,y)=>{if($plain(x,y)){const n=x-y;if(Number.isSafeInteger(n))return n}return $fineBig(BigInt(x)-BigInt(y))}`,
		"$mulBig":  `const $mulBig=(x,y)=>{if($plain(x,y)){const n=x*y;if(Number.isSafeInteger(n))return n+0}return $fineBig(BigInt(x)*BigInt(y))}`,
		"$quoBig":  `const $quoBig=(x,y)=>y?$plain(x,y)?Math.trunc(x/y)+0:$fineBig(BigInt(x)/BigInt(y)):$panic("division by zero")`,
		"$remBig":  `const $remBig=(x,y)=>y?$plain(x,y)?x%y+0:$fineBig(BigInt(x)%BigInt(y)):$panic("division by zero")`,
		"$andBig":  `const $andBig=(x,y)=>$short(x,y)?x&y:$fineBig(BigInt(x)&BigInt(y))`,
		"$orBig":   `const $orBig=(x,y)=>$short(x,y)?x|y:$fineBig(BigInt(x)|BigInt(y))`,
		"$xorBig":  `const $xorBig=(x,y)=>$short(x,y)?x^y:$fineBig(BigInt(x)^BigInt(y))`,
		"$shlBig":  `const $shlBig=(x,n)=>{const r=typeof x=="number"?x*2**Number(n):.5;return Number.isSafeInteger(r)?r:$fineBig(BigInt(x)<<BigInt(n))}`,
		"$shrBig":  `const $shrBig=(x,n)=>typeof x=="number"?n>53?x<0?-1:0:Math.floor(x/2**n):$fineBig(x>>BigInt(n))`,
		// The browser's own ** for numbers may not have the last digit right.
		"$powBig": `const $powBig=(x,y)=>$fineBig(BigInt(x)**BigInt(y))`,
		"$modBig": `const $modBig=(x,y,m)=>{m=BigInt(m);x=BigInt(x)%m;let r=1n%m;for(const b of BigInt(y).toString(2)){r=r*r%m;if(b>"0")r=r*x%m}return $fineBig(r<0?r+m:r)}`,
		"$gcdBig": `const $gcdBig=(x,y)=>{for(;y;){const r=$remBig(x,y);x=y;y=r}return x<0?-x:x}`,
		// Newton's way from above. A square root of a number below 2**53 can be rounded up.
		"$rootBig": `const $rootBig=x=>{if(typeof x=="number"){const r=Math.floor(Math.sqrt(x));return r*r>x?r-1:r}let r=1n<<BigInt(x.toString(16).length*2);for(let t;t=r+x/r>>1n,t<r;)r=t;return $fineBig(r)}`,
		"$bitsBig": `const $bitsBig=x=>{const s=(x<0?-x:x).toString(16);return s.length*4-Math.clz32(parseInt(s[0],16))+28}`,
		"$textBig": `const $textBig=(x,b)=>{if(b<37)return x.toString(b);let t="",n=BigInt(x<0?-x:x);do{const r=Number(n%BigInt(b));t=(r<36?r.toString(36):(r-26).toString(36).toUpperCase())+t;n/=BigInt(b)}while(n);return x<0?"-"+t:t}`,
		"$readBig": `const $readBig=(s,b)=>{const p={2:"0b",8:"0o",10:"",16:"0x"}[b];if(p!=null)return s.length<14?+(p+s):$fineBig(BigInt(p+s));let n=0n,x=0,f=1;for(const c of s){x=x*b+parseInt(c,36)+(b>36&&c>"9"&&c<"a"?26:0);f*=b;if(f>1e13){n=n*BigInt(f)+BigInt(x);x=0;f=1}}return $fineBig(n*BigInt(f)+BigInt(x))}`,
		// Go gives a number without any bytes for 0, and no more room than it needs.
		"$bytesBig":   `const $bytesBig=x=>{let s=x?(x<0?-x:x).toString(16):"";if(s.length%2)s="0"+s;return $list((s.match(/../g)||[]).map(t=>parseInt(t,16)))}`,
		"$ofBytesBig": `const $ofBytesBig=b=>{let s="0x0";for(const c of $items(b))s+=(c<16?"0":"")+c.toString(16);return $fineBig(BigInt(s))}`,
		"$ofUintBig":  `const $ofUintBig=x=>x`,
		"$asBig":      `const $asBig=x=>typeof x=="bigint"?$wrap(x,0):x`,
		"$floatBig":   `const $floatBig=x=>Number(x)`,
		"$overBig":    `const $overBig=(f,x)=>f>x?1:f<x?-1:0`,
	})
}
