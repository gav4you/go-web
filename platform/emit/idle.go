package emit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
)

// Go runs the start-up code of all packages in a program, also for variables that
// a page never uses, such as
//
//	var pattern = regexp.MustCompile("[a-z]+")
//
// in a package that a page and its server share. Page code leaves such a variable
// out if nobody can notice that it is missing.

// idle reports whether evaluating e only makes a value. Then it ends, it can't
// panic, and it changes nothing that the page's code could look at.
func (p *pkg) idle(e ast.Expr) bool {
	if p.plain(e) {
		return true
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		s := p.info.Selections[x]
		return s == nil || s.Kind() == types.FieldVal && !s.Indirect() && p.idle(x.X)
	case *ast.CompositeLit:
		_, table := p.literal(x).(*types.Map)
		for _, el := range x.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				// The keys of the map can be interfaces, and the one that stands here a number.
				if table && (!canCompare(p.info.TypeOf(kv.Key)) || !p.idle(kv.Key)) {
					return false
				}
				el = kv.Value
			}
			if !p.idle(el) {
				return false
			}
		}
		return true
	case *ast.UnaryExpr:
		switch x.Op {
		case token.ARROW:
			return false
		case token.AND:
			switch ast.Unparen(x.X).(type) {
			case *ast.CompositeLit, *ast.Ident:
			default:
				return false
			}
		}
		return p.idle(x.X)
	case *ast.BinaryExpr:
		switch x.Op {
		case token.QUO, token.REM: // a constant that divides isn't zero
			if b, ok := types.Unalias(p.info.TypeOf(x)).Underlying().(*types.Basic); !ok || b.Info()&types.IsInteger != 0 && p.info.Types[x.Y].Value == nil {
				return false
			}
		case token.SHL, token.SHR: // and one that shifts isn't negative
			if p.info.Types[x.Y].Value == nil {
				return false
			}
		case token.EQL, token.NEQ:
			if !canCompare(p.info.TypeOf(x.X)) || !canCompare(p.info.TypeOf(x.Y)) {
				return false
			}
		}
		return p.idle(x.X) && p.idle(x.Y)
	case *ast.IndexExpr:
		m, ok := types.Unalias(p.info.TypeOf(x.X)).Underlying().(*types.Map)
		return ok && canCompare(m.Key()) && p.idle(x.X) && p.idle(x.Index)
	case *ast.CallExpr:
		return (!x.Ellipsis.IsValid() || p.anew(x)) && p.idleCall(x)
	}
	return false
}

// anew reports whether e makes a list that nobody else has. What append writes behind
// the end of another list can change one that has the same memory.
func (p *pkg) anew(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.CompositeLit:
		return true
	case *ast.CallExpr:
		if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && p.info.Types[x.Fun].IsBuiltin() {
			return id.Name == "make" || id.Name == "append" && p.anew(x.Args[0])
		}
	}
	return false
}

// literal returns the type that x stands for. In a list of pointers the & can be
// left out, and then go/types gives x the type of the pointer.
func (p *pkg) literal(x *ast.CompositeLit) types.Type {
	t := types.Unalias(p.info.TypeOf(x)).Underlying()
	if to, ok := t.(*types.Pointer); ok {
		t = types.Unalias(to.Elem()).Underlying()
	}
	return t
}

// canCompare reports whether comparing two values of type t can't panic, as it can
// for interfaces.
func canCompare(t types.Type) bool {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Basic, *types.Pointer, *types.Chan:
		return true
	case *types.Struct:
		for i := range u.NumFields() {
			if !canCompare(u.Field(i).Type()) {
				return false
			}
		}
		return true
	case *types.Array:
		return canCompare(u.Elem())
	}
	return false
}

// Functions of the standard library that only make something from their arguments.
// Those of quiet can call the methods of an argument.
var (
	harmless = map[string]bool{
		"bufio.NewReader": true, "bufio.NewScanner": true, "bufio.NewWriter": true,
		"bytes.NewBuffer": true, "bytes.NewBufferString": true, "bytes.NewReader": true, "context.Background": true, "context.TODO": true,
		"crypto/md5.New": true, "crypto/sha1.New": true, "crypto/sha256.New": true, "crypto/sha512.New": true, "encoding/csv.NewReader": true, "encoding/csv.NewWriter": true, "encoding/hex.EncodeToString": true,
		"errors.Join": true, "errors.New": true, "hash/crc32.MakeTable": true, "hash/crc32.New": true, "hash/crc32.NewIEEE": true, "hash/crc64.MakeTable": true, "hash/crc64.New": true, "hash/fnv.New32": true,
		"hash/fnv.New32a": true, "hash/fnv.New64": true, "hash/fnv.New64a": true, "image.NewUniform": true, "image.Pt": true, "image.Rect": true, "log.Default": true, "log.New": true, "log/slog.NewJSONHandler": true,
		"log/slog.NewTextHandler": true, "math/big.NewInt": true, "net.CIDRMask": true, "net.IPv4": true, "net.ParseIP": true, "os.Getenv": true, "os.Getpid": true, "os.Getwd": true,
		"os.Hostname": true, "os.LookupEnv": true, "os.TempDir": true, "os.UserHomeDir": true, "path.Join": true, "path/filepath.Join": true, "reflect.TypeOf": true, "regexp.Compile": true, "regexp.QuoteMeta": true,
		"strconv.Atoi": true, "strconv.Itoa": true, "strconv.Quote": true, "strings.Contains": true, "strings.Fields": true, "strings.HasPrefix": true, "strings.HasSuffix": true,
		"strings.Index": true, "strings.Join": true, "strings.NewReader": true, "strings.Replace": true, "strings.ReplaceAll": true, "strings.Split": true, "strings.ToLower": true,
		"strings.ToUpper": true, "strings.TrimPrefix": true, "strings.TrimSpace": true, "strings.TrimSuffix": true, "sync.OnceFunc": true, "sync.OnceValue": true, "sync.OnceValues": true,
		"time.FixedZone": true, "time.Now": true, "time.Unix": true, "time.UnixMilli": true, "uuid.New": true,
	}
	quiet = map[string]bool{"fmt.Errorf": true, "fmt.Sprint": true, "fmt.Sprintf": true, "fmt.Sprintln": true}
)

// idleCall does the same for calls and conversions.
func (p *pkg) idleCall(x *ast.CallExpr) bool {
	for _, a := range x.Args {
		if p.info.Types[a].IsType() {
			continue
		}
		if _, several := p.info.TypeOf(a).(*types.Tuple); several || !p.idle(a) {
			return false
		}
	}
	if tv := p.info.Types[x.Fun]; tv.IsType() {
		return p.converts(x)
	} else if tv.IsBuiltin() {
		id, _ := ast.Unparen(x.Fun).(*ast.Ident)
		switch {
		case id == nil:
			return false
		case id.Name == "append":
			return p.anew(x)
		case id.Name == "make":
			for _, size := range x.Args[1:] {
				if v := p.info.Types[size].Value; v == nil || constant.Compare(v, token.GTR, constant.MakeInt64(1<<20)) {
					return false
				}
			}
			return true
		}
		return id.Name == "cap" || id.Name == "complex" || id.Name == "imag" || id.Name == "len" || id.Name == "max" || id.Name == "min" || id.Name == "new" || id.Name == "real"
	}
	fn := named(p, x.Fun)
	if fn == nil || fn.Signature().Recv() != nil {
		return false
	}
	text := func(i int) (string, bool) {
		if v := p.info.Types[x.Args[i]].Value; v != nil && v.Kind() == constant.String {
			return constant.StringVal(v), true
		}
		return "", false
	}
	switch name := fn.FullName(); name {
	case "log/slog.New": // it panics without a handler
		h, ok := ast.Unparen(x.Args[0]).(*ast.CallExpr)
		if !ok {
			return false
		}
		makes := named(p, h.Fun)
		return makes != nil && (makes.FullName() == "log/slog.NewJSONHandler" || makes.FullName() == "log/slog.NewTextHandler")
	case "math/big.NewFloat", "math/big.NewRat": // and these with NaN or a zero
		v := p.info.Types[x.Args[len(x.Args)-1]].Value
		return v != nil && (name == "math/big.NewFloat" || constant.Sign(v) != 0)
	case "regexp.MustCompile", "regexp.MustCompilePOSIX":
		pattern, known := text(0)
		if !known {
			return false
		}
		compile := regexp.Compile
		if name == "regexp.MustCompilePOSIX" {
			compile = regexp.CompilePOSIX
		}
		_, err := compile(pattern)
		return err == nil
	case "strings.NewReplacer":
		return len(x.Args)%2 == 0
	case "strings.Repeat":
		v := p.info.Types[x.Args[1]].Value
		return v != nil && constant.Sign(v) >= 0 && constant.Compare(v, token.LEQ, constant.MakeInt64(1<<20))
	case "time.Date":
		zone, ok := ast.Unparen(x.Args[len(x.Args)-1]).(*ast.SelectorExpr) // it panics without one
		return ok && p.info.Uses[zone.Sel].Pkg().Path() == "time"
	default:
		if quiet[name] {
			for _, a := range x.Args {
				if t := p.info.TypeOf(a); !basic(t) || types.NewMethodSet(t).Len() > 0 {
					return false
				}
			}
			return true
		}
		return harmless[name]
	}
}

// converts reports whether x is a conversion that can't panic, as it can when a
// slice is too short for an array.
func (p *pkg) converts(x *ast.CallExpr) bool {
	to := p.info.Types[x.Fun]
	if !to.IsType() || len(x.Args) != 1 {
		return false
	}
	switch types.Unalias(to.Type).Underlying().(type) {
	case *types.Array, *types.Pointer:
		_, slice := types.Unalias(p.info.TypeOf(x.Args[0])).Underlying().(*types.Slice)
		return !slice
	}
	return true
}

func basic(t types.Type) bool {
	_, ok := types.Unalias(t).Underlying().(*types.Basic)
	return ok
}
