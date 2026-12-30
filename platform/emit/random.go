package emit

// Random numbers are those of the browser. What a program makes of a seed of its own is the same
// as in Go, because the code for that is Go's own.
func init() {
	addPieces(map[string]string{
		"$runtime_rand": `const $runtime_rand=()=>{const[a,b]=crypto.getRandomValues(new Uint32Array(2));return $wrap(BigInt(a)<<32n|BigInt(b),true)}`,
		"$random":       `const $random=({a,o,n})=>{const l=new Uint8Array(1024);for(let i=0;i<n;i++){i%1024||crypto.getRandomValues(l);a[o+i]=l[i%1024]}}`,
	})
}
