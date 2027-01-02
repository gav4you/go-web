package rich

import (
	"bytes"
	"encoding/json"
	"html/template"
	"math/rand/v2"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestClean(t *testing.T) {
	for _, x := range [][2]string{
		{"", ""},
		{" \n ", ""},
		{"<p><br></p>", ""},
		{"<p>&nbsp;</p><ul><li><br></li></ul>", ""},
		{"two\nlines", "<p>two lines</p>"},
		{"<p>a</p><p><br></p><p>b</p>", "<p>a</p><p><br></p><p>b</p>"},
		{"<p>a<br><br>b<br></p>", "<p>a<br><br>b</p>"},
		{"<p>a<br><br></p>", "<p>a<br><br></p>"},
		{"<p>  a  <strong> b </strong> c </p>", "<p>a <strong>b </strong>c</p>"},
		{"<p>a &amp;amp; b &lt;b&gt;</p>", "<p>a &amp;amp; b &lt;b&gt;</p>"},
		{"<strong><em>a</strong>b</em>c", "<p><strong><em>a</em></strong><em>b</em>c</p>"},
		{"<strong>a<em>b</em></strong>", "<p><strong>a<em>b</em></strong></p>"},
		{"<ul><li>a</li><li>b</ul><ol><li>c</ol>", "<ul><li>a</li><li>b</li></ul><ol><li>c</li></ol>"},
		{"<li>a", "<ul><li>a</li></ul>"},
		{"<h2><strong>a</strong></h2>", "<h2>a</h2>"},
		{`<a href="https://example.org/?a=1&amp;b=2">x</a>y`, `<p><a href="https://example.org/?a=1&amp;b=2">x</a>y</p>`},
		{`<a href="/a"><strong>x</strong>y</a>`, `<p><a href="/a"><strong>x</strong>y</a></p>`},
		{"<p>a</p></div><p>b", "<p>a</p><p>&lt;/div&gt;</p><p>b</p>"},
	} {
		if got := Clean(x[0]); got != x[1] {
			t.Errorf("Clean(%q)\n got %q\nwant %q", x[0], got, x[1])
		}
	}
}

func TestPlain(t *testing.T) {
	if got, want := Plain(`<h2>A &amp; B</h2><p>c<br>d <em>e</em></p>`), "A & B\nc\nd e"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// attacks are texts that run code, or look like a part of the website, where a page shows them
// as they are.
var attacks = []string{
	`<script>alert(1)</script>`,
	`<img src=x onerror=alert(1)>`,
	`<svg/onload=alert(1)>`,
	`<p onclick="alert(1)">x</p>`,
	`<P STYLE="position:fixed;inset:0">x</P>`,
	`<a href="javascript:alert(1)">x</a>`,
	`<a href="JaVaScRiPt:alert(1)">x</a>`,
	`<a href="java&#115;cript:alert(1)">x</a>`,
	"<a href=\"java\tscript:alert(1)\">x</a>",
	`<a href=" javascript:alert(1)">x</a>`,
	`<a href="data:text/html,<script>alert(1)</script>">x</a>`,
	`<a href="vbscript:x">x</a>`,
	`<a href="https://x" onmouseover="alert(1)">x</a>`,
	`<a href="https://x&#34; onmouseover=&#34;alert(1)">x</a>`,
	`<a href="https://x&quot;><script>alert(1)</script>">x</a>`,
	`<a href='https://x'onclick='alert(1)'>x</a>`,
	`<a href="/\evil.example">x</a>`,
	`<<script>script>alert(1)<</script>/script>`,
	`<p><style><!--</style><img title="--><img src=x onerror=alert(1)>">`,
	`<math><mtext><table><mglyph><style><!--</style><img title="--&gt;&lt;img src=1 onerror=alert(1)&gt;">`,
	`</p></div></body><form action=https://evil.example><input name=password>`,
	`<!--<p>--><script>alert(1)</script>`,
	`<![CDATA[<script>alert(1)</script>]]>`,
	"<p>\x00<scr\x00ipt>alert(1)</scr\x00ipt>",
	"<p>\xff<\xc0script>",
	`&lt;script&gt;alert(1)&lt;/script&gt;`,
	`&amp;lt;script&amp;gt;`,
	"{{.}} ${x} <%= x %>",
	strings.Repeat("<strong>", 50) + "x",
	strings.Repeat("</p>", 50) + "x",
}

// allowed is what Clean can return, sign by sign.
var allowed = regexp.MustCompile(`^(?:</?(?:p|h2|h3|ul|ol|li|strong|em|u|s)>|<br>|</a>|<a href="(?:(?i:https?://|mailto:|tel:)[^"<>\s\\]+|[/#][^"<>\s\\]*)">|&(?:amp|lt|gt|#34);|[^<>&"\x00-\x1f\x7f])*$`)

// whole fails if a tag of a text has no end, or is where it can't be.
func whole(html string) bool {
	in := map[string]string{"p": "", "h2": "", "h3": "", "ul": "", "ol": "", "li": "ul ol"}
	var open []string
	for _, m := range regexp.MustCompile(`<(/?)(\w+)[^>]*>|[^<]+`).FindAllStringSubmatch(html, -1) {
		over, tag := m[1] != "", m[2]
		parent := ""
		if n := len(open); n > 0 {
			parent = open[n-1]
		}
		where, block := in[tag]
		switch {
		case over:
			if parent != tag {
				return false
			}
			open = open[:len(open)-1]
			continue
		case block && !strings.Contains(" "+where+" ", " "+parent+" "), !block && (parent == "" || parent == "ul" || parent == "ol"):
			return false
		case tag == "a" && strings.Contains(strings.Join(open, " "), "a "):
			return false
		}
		if tag != "" && tag != "br" {
			open = append(open, tag)
		}
	}
	return len(open) == 0
}

func check(t *testing.T, text string) {
	t.Helper()
	got := Clean(text)
	if !allowed.MatchString(got) || !whole(got) || !utf8.ValidString(got) {
		t.Errorf("Clean(%q) is not safe:\n%q", text, got)
	}
	if again := Clean(got); again != got {
		t.Errorf("Clean(%q) changes what it has cleaned:\n%q\n%q", text, got, again)
	}
}

func TestAttacks(t *testing.T) {
	for _, x := range attacks {
		check(t, x)
		for _, y := range attacks {
			check(t, x+y)
			check(t, x[:len(x)/2]+y)
		}
	}
	// It can stand in a template as it is.
	var out bytes.Buffer
	page := template.Must(template.New("").Parse(`<div>{{.}}</div>`))
	if err := page.Execute(&out, template.HTML(Clean(attacks[0]))); err != nil || out.String() != "<div><p>&lt;script&gt;alert(1)&lt;/script&gt;</p></div>" {
		t.Error(err, out.String())
	}
}

func FuzzClean(f *testing.F) {
	for _, x := range attacks {
		f.Add(x)
	}
	f.Fuzz(check)
}

// pieces make texts with much that is special.
var pieces = append([]string{
	"<p>", "</p>", "<h2>", "</h2>", "<h3>", "</h3>", "<ul>", "</ul>", "<ol>", "</ol>", "<li>", "</li>",
	"<strong>", "</strong>", "<em>", "</em>", "<u>", "</u>", "<s>", "</s>", "<br>", "</br>", "</a>",
	`<a href="https://example.org/a?b=1&amp;c=2">`, `<a href="/x">`, `<a href="#">`, `<a href="mailto:a@example.org">`, `<a href="tel:+1">`,
	`<a href="">`, `<a href="http:x">`, `<a href="HTTPS://X">`, `<a href="https://">`, `<a href="mailto:">`, `<a href="x">`, `<a href="/` + strings.Repeat("x", 2100) + `">`, `<a href="/` + strings.Repeat("é", 2100) + `">`,
	" ", "  ", "\n", "\t", "\u00a0", "&nbsp;", "a", "b ", " c", "é", "😀", "\u2028", "<", ">", "&", "&amp;", "&lt;", "&quot;", "&#39;", `"`, "'", "<P>", "<p >", "\x01", "",
}, attacks...)

func random(r *rand.Rand) string {
	var out strings.Builder
	for range r.IntN(12) {
		out.WriteString(pieces[r.IntN(len(pieces))])
	}
	return strings.ToValidUTF8(out.String(), "\uFFFD")
}

func TestRandom(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		check(t, random(r))
	}
}

// What a server gets can be made to take long.
func TestLong(t *testing.T) {
	for _, x := range []string{"<", "<p>", "</a>", " ", "a ", "<br>", "&", "<strong>", "<u>x</u>", `<a href="/">`, `<a href="`, "<li>"} {
		start := time.Now()
		Clean(strings.Repeat(x, 1<<20/len(x)))
		if took := time.Since(start); took > 5*time.Second {
			t.Errorf("a MB of %q takes %v", x, took)
		}
	}
}

// The browser adapter cleans a text in the same way.
func TestSame(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("this test needs Node")
	}
	code, err := os.ReadFile("rich.js")
	if err != nil {
		t.Fatal(err)
	}
	const before, after = "	// walk reads what an element shows.", "export default ("
	part, _, ok := strings.Cut(string(code), before)
	_, part, found := strings.Cut(part, after)
	if !ok || !found {
		t.Fatal("rich.js doesn't look like before")
	}
	var texts, want []string
	r := rand.New(rand.NewPCG(3, 4))
	for _, x := range attacks {
		texts = append(texts, strings.ToValidUTF8(x, "\uFFFD"))
	}
	for range 30000 {
		texts = append(texts, random(r))
	}
	for _, x := range texts {
		want = append(want, Clean(x))
	}
	in, _ := json.Marshal(texts)
	cmd := exec.Command("node", "-e", "const clean = ("+part+`return (x) => write(tidy(read(x))); };
const texts = JSON.parse(require("fs").readFileSync(0, "utf8"));
console.log(JSON.stringify(texts.map(clean({}))));`)
	cmd.Stdin = bytes.NewReader(in)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	bad := 0
	for i := range texts {
		if got[i] != want[i] {
			if bad++; bad < 5 {
				t.Errorf("%q\nbrowser %q\n server %q", texts[i], got[i], want[i])
			}
		}
	}
}
