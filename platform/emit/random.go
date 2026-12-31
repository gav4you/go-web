package emit

// Random numbers are those of the browser. What a program makes of a seed of its own is the same
// as in Go, because the code for that is Go's own.
func init() {
	addPieces(map[string]string{
		// One question for a thousand bytes takes a browser hardly longer than one for four.
		"$word32": `const $word32=(l=>{let i=0;return()=>{i||crypto.getRandomValues(l);const x=l[i];i=i+1&255;return x}})(new Uint32Array(256))`,
		// b of 64 bits are missing. A number that fits is one, and others are a BigInt, see $wrap.
		"$chance": `const $chance=b=>{const x=$word32()>>>b,y=$word32();return x<2**21?x*2**32+y:BigInt(x)<<32n|BigInt(y)}`,
		"$unit":   `const $unit=()=>(($word32()&2097151)*4294967296+$word32())/2**53`,
		// x-x%n is where the n numbers begin that x is one of. The last ones aren't all there.
		"$below": `const $below=n=>{let x,y;if(n<2**32){do{x=$word32();y=x%n}while(x-y>2**32-n);return y}n=BigInt(n);do{x=BigInt($word32())<<32n|BigInt($word32());y=x%n}while(x-y>2n**64n-n);return $wrap(y,true)}`,
		// What PCG does: state = state*mul + inc with 128 bits, and then "DXSM" with the two halves.
		"$advance":    `const $advance=(h,l)=>{l=BigInt.asUintN(128,(BigInt(h)<<64n|BigInt(l))*47026247687942121848144207491837523525n+117397592171526113268558934119004209487n);h=l>>64n;l=BigInt.asUintN(64,l);let x=h^h>>32n;x=BigInt.asUintN(64,x*0xda942042e4dd58b5n);x^=x>>48n;return[$wrap(h,1),$wrap(l,1),$wrap(x*(l|1n),1)]}`,
		"$AnyOverlap": `const $AnyOverlap=(x,y)=>x.a==y.a&&x.n>0&&y.n>0&&x.o<y.o+y.n&&y.o<x.o+x.n`,
		"$random":     `const $random=({a,o,n})=>{const l=new Uint8Array(1024);for(let i=0;i<n;i++){i%1024||crypto.getRandomValues(l);a[o+i]=l[i%1024]}}`,
	})
}
