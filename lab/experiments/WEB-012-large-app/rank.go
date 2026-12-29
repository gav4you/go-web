package main

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// A feature is something that Go has and page code doesn't, and how the reasons sound that name it.
// The first one that fits a reason counts. All of this file is as in WEB-004, so that the results can be compared.
type feature struct {
	name    string
	reasons *regexp.Regexp
}

var features = []feature{
	{"goroutines and channels", regexp.MustCompile(`^go: |channels|\bchan\b|operator <-|^close here|sync\.WaitGroup|time\.After|time\.Tick|context\.`)},
	{"defer and recover", regexp.MustCompile(`^defer|recover here`)},
	{"generic types and functions", regexp.MustCompile(`generic`)},
	{"interfaces and own error types", regexp.MustCompile(`the interface |method of the interface|type assertion|type switch|only errors\.New makes one|interface\{|\bany\b|crashes: runtime error: invalid memory|nil as a \w+\.[A-Z]\w*$|between values of type \w+\.[A-Z]\w*$|a switch on `)},
	{"panic with a value that isn't a text", regexp.MustCompile(`^panic here`)},
	{"fmt", regexp.MustCompile(`\bfmt\.`)},
	{"regexp", regexp.MustCompile(`regexp`)},
	{"time", regexp.MustCompile(`\btime\.`)},
	{"reflect", regexp.MustCompile(`reflect`)},
	{"locks (sync)", regexp.MustCompile(`\bsync[./]`)},
	{"random numbers", regexp.MustCompile(`\brand\b`)},
	{"the rest of math", regexp.MustCompile(`^math\.|math/(bits|cmplx|big)|\bbig\.`)},
	{"the rest of strings, strconv, unicode, bytes, sort, slices", regexp.MustCompile(`^\(?\*?(strings|strconv|unicode|unicode/utf8|unicode/utf16|bytes|sort|slices|maps|cmp|errors|iter|container/\w+)[./]|standard library type (strings|bytes|strconv|sort|unicode|list|ring|heap)\.`)},
	{"pointers to other things than structs", regexp.MustCompile(`only pointers to structs work|a pointer to |nil as a \*|between values of type \*|index into \*|range over \*`)},
	{"slices of arrays, cap, clear", regexp.MustCompile(`a slice of |^cap here|^clear here|slice expression with a capacity|^len here`)},
	{"goto and other labels", regexp.MustCompile(`^goto here|a label here|^fallthrough`)},
	{"maps with other keys", regexp.MustCompile(`map keys have to be|element of map\[|index into map\[|range over map\[`)},
	{"complex numbers", regexp.MustCompile(`complex|real here|imag here`)},
	{"unsafe, uintptr, assembly", regexp.MustCompile(`uintptr|unsafe|assembly|no body in Go|cgo`)},
	{"other packages (net/url, html, image, base64, …)", regexp.MustCompile(`\b(url|html|image|json|xml|base64|hex|binary|template|mime|csv|gob|hash|crc32|sha\w+|md5|fnv|color|path|text/\w+|encoding|crypto|slog|driver|sql|language|unique|weak|zip|gzip|png|jpeg|draw|tabwriter|scanner|ast|token|parser|constant|types|format|adler32|maphash|crc64|elliptic|ecdsa|rsa|tls|x509|pem|asn1|hmac|aes|cipher|subtle|suffixarray|index|user|netip|heap|list|ring|zlib|flate|bzip2|lzw)\b`)},
	{"files, network and system (os, io, net, log, runtime)", regexp.MustCompile(`\b(os|io|ioutil|net|runtime|syscall|exec|fs|filepath|log|testing|bufio|embed|flag|debug|expvar|plugin|sys|cpu|rpc|textproto|mail|smtp|cookiejar|multipart|trace|pprof)\b`)},
	{"an order that Go leaves open", regexp.MustCompile(`which can change it|between two calls|depends on another one|start-up code|parts with calls`)},
	{"some kinds of assignment", regexp.MustCompile(`^this assignment|^an assignment to this|several results as the arguments|range with existing variables|start of a for`)},
	{"range over functions", regexp.MustCompile(`range over (func|iter)`)},
	{"a crash or no answer in time", regexp.MustCompile(`crashes|takes too long`)},
}

const somethingElse = "something else"

func featureOf(reason string) string {
	reason = strings.TrimPrefix(reason, "page code can't use ")
	reason = strings.TrimPrefix(reason, "several results as the arguments of ")
	for _, f := range features {
		if f.reasons.MatchString(reason) {
			return f.name
		}
	}
	return somethingElse
}

// A unit is a program or a function that page code can or can't use. It needs all of these features.
type unit struct {
	needs  []string
	weight float64
}

func newUnit(reasons []refusal, weight float64) unit {
	u := unit{weight: weight}
	for _, r := range reasons {
		if f := featureOf(r.Why); !slices.Contains(u.needs, f) {
			u.needs = append(u.needs, f)
		}
	}
	return u
}

// A step is a feature that comes next.
type step struct {
	feature  string
	accepted float64 // the share of all units that is accepted with it and everything before it
	needed   float64 // the share that needs it
}

// rank says in which order the missing features help most. It starts with all of them, and takes away
// the one that costs least, again and again. Starting with none would not work, because most units
// need several.
func rank(units []unit) (now float64, order []step) {
	total := 0.0
	needed := map[string]float64{}
	for _, u := range units {
		total += u.weight
		for _, f := range u.needs {
			needed[f] += u.weight
		}
	}
	var have []string
	for f := range needed {
		have = append(have, f)
	}
	slices.Sort(have)
	share := func(without string) float64 {
		sum := 0.0
		for _, u := range units {
			if !slices.ContainsFunc(u.needs, func(f string) bool { return f == without || !slices.Contains(have, f) }) {
				sum += u.weight
			}
		}
		return sum / total
	}
	for len(have) > 0 {
		all := share("")
		best := slices.MaxFunc(have, func(a, b string) int {
			return cmp.Or(cmp.Compare(share(a), share(b)), cmp.Compare(needed[b], needed[a]))
		})
		order = append(order, step{best, all, needed[best] / total})
		have = slices.DeleteFunc(have, func(f string) bool { return f == best })
	}
	slices.Reverse(order)
	return share(""), order
}
