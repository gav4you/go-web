package pages

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gav4you/go-web/platform/internal/asset"
	"github.com/gav4you/go-web/platform/internal/sourcemap"
)

// Each browser writes the stack of an error in its own way.
func TestWhere(t *testing.T) {
	files := built()
	const shop, cart = "example.org/shop/shop.go", "example.org/shop/cart/cart.go"
	files[name("shop", "open")+".map"] = file(sourcemap.Encode([]sourcemap.Piece{
		{Column: 0, File: shop, Line: 12, Name: "shop.Open"},
		{Column: 40, File: shop, Line: 14},
		{Column: 90},
		{Row: 1, Column: 0, File: "example.org/shop/player.js", Line: 7},
	}))
	files[name("shop", "old")+".map"] = file(sourcemap.Encode([]sourcemap.Piece{{File: cart, Line: 3, Name: "cart.Add"}}))
	files[name("news", "open")+".map"] = file([]byte("damaged"))
	const code = "x;\nf(\"é😀\");function $a(){}function*$w(){}"
	var list asset.List
	if err := json.Unmarshal(files[asset.ListName].Data, &list); err != nil {
		t.Fatal(err)
	}
	list.Earlier[name("shop-cart", code)] = "2026-12-01"
	files[asset.ListName].Data, _ = json.Marshal(list)
	files[name("shop-cart", code)] = file([]byte(code))
	files[name("shop-cart", code)+".map"] = file(sourcemap.Encode([]sourcemap.Piece{
		{Row: 1, Column: 0, File: cart, Line: 5, Name: "cart.Open"},
		{Row: 1, Column: 9, File: cart, Line: 7, Name: "cart.Count"},
		{Row: 1, Column: 24, File: cart, Line: 9, Name: "cart.Wait"},
	}))
	s, err := Read(files, "/static/")
	if err != nil {
		t.Fatal(err)
	}
	shopJS, oldJS, newsJS, cartJS := name("shop", "open"), name("shop", "old"), name("news", "open"), name("shop-cart", code)
	for _, c := range []struct{ stack, want string }{
		{ // Chrome and Edge
			"Error: index out of range [5] with length 3\n" +
				"    at $panic (https://example.org/static/" + shopJS + ":1:95)\n" +
				"    at A (https://example.org/static/" + shopJS + ":1:41)\n" +
				"    at new B (https://example.org/static/" + shopJS + "?retry=1766650000000:1:2)\n" +
				"    at https://example.org/static/" + oldJS + ":1:907\n" +
				"    at async run (https://example.org/static/" + shopJS + ":2:300)\n" +
				"    at https://example.org/other.js:1:907",
			"Error: index out of range [5] with length 3\n" +
				"    at shop.Open (" + shop + ":14)\n" +
				"    at shop.Open (" + shop + ":12)\n" +
				"    at cart.Add (" + cart + ":3)\n" +
				"    at example.org/shop/player.js:7\n" +
				"    at https://example.org/other.js:1:907",
		},
		{ // Firefox and Safari
			"A@https://example.org/static/" + shopJS + ":1:41\n" +
				"@http://localhost:8080/static/" + oldJS + ":1:1\n" +
				"https://example.org/static/" + shopJS + ":1:1\n" +
				"dispatchEvent@[native code]\n",
			"    at shop.Open (" + shop + ":14)\n" +
				"    at cart.Add (" + cart + ":3)\n" +
				"    at shop.Open (" + shop + ":12)\n" +
				"dispatchEvent@[native code]\n",
		},
		{ // Chrome after calls without an end
			"RangeError: Maximum call stack size exceeded\n" +
				"    at $a (https://example.org/static/" + cartJS + ":1:1)\n" +
				"    at $b (https://example.org/static/" + cartJS + ":1:1)\n" +
				"    at $a (https://example.org/static/" + cartJS + ":2:3)\n",
			"RangeError: Maximum call stack size exceeded\n" +
				"    at cart.Count (" + cart + ":7)\n" +
				"    at cart.Open (" + cart + ":5)\n",
		},
		{ // Chrome, with functions that can wait
			"RangeError: Maximum call stack size exceeded\n" +
				"    at $w (https://example.org/static/" + cartJS + ":1:1)\n" +
				"    at $w.next (<anonymous>)\n" +
				"    at Generator.next (<anonymous>)\n" +
				"    at next (<anonymous>)\n" +
				"    at Object.next (https://example.org/other.js:1:907)\n",
			"RangeError: Maximum call stack size exceeded\n" +
				"    at cart.Wait (" + cart + ":9)\n" +
				"    at Object.next (https://example.org/other.js:1:907)\n",
		},
		{ // Safari, too
			"A@https://example.org/static/" + shopJS + ":1:41\nnext@[native code]\n",
			"    at shop.Open (" + shop + ":14)\n",
		},
		{"", ""},
		{"nothing went wrong", "nothing went wrong"},
		// Without a map, or with a damaged one, and with numbers that no browser sends.
		{"A@/static/" + name("shop-cart", "x") + ":1:1\nA@/static/" + newsJS + ":1:1\n", "A@/static/" + name("shop-cart", "x") + ":1:1\nA@/static/" + newsJS + ":1:1\n"},
		{shopJS + ":0:0\n" + shopJS + ":99999999999999999999:1\n", ""},
	} {
		if got := s.Where(c.stack); got != c.want {
			t.Errorf("got\n%s\nwant\n%s", got, c.want)
		}
	}
	if long := strings.Repeat("a", 1<<20); s.Where(long) != long {
		t.Error("a long text was changed")
	}
	if s.files[shopJS+".map"].Fixed || !asset.IsCode(shopJS) {
		t.Error("browsers would keep a map that can change")
	}
}
