package emit

import (
	"fmt"
	"go/types"
	"strings"
)

// This file is about package encoding/binary: how a value of a fixed size lies in bytes. Go
// finds that out by reflection. Here the class of a value knows it, see interfaces.go, and
// library/encoding/binary does the rest.
//
// What the class has is a list with the size in bytes, the layout, and more for a pointer or
// a slice, see the constants below. A layout is
//
//	C                 a plain value. C is the class of pointers to its basic type
//	[C,1]             an array of plain values. C is the class of slices of their basic type
//	[C]               a slice of plain values
//	[9,L]             an array of nine other values with the layout L
//	[["A",L],["",2]]  a struct with the field A and then a blank field of two bytes
//	["a",L,"SetInt"]  a field that another package can't set. Reflection panics in this method

const (
	bitBox   = 1 << iota // it is a pointer, and what it leads to is in its property $
	bitList              // it is, or leads to, a slice whose elements have the layout
	bitPlain             // it is, or leads to, a slice of plain values
	bitLeads             // it is a pointer or a slice, so that somebody can read into it
)

func init() {
	special["$layout"] = func(b *builder) *wish {
		look := func(d *decl, t types.Type) string {
			way := 0
			if classOf(t) == pointer {
				way = bitLeads
				if t = pointee(t); !owned(t) {
					way |= bitBox
				}
			}
			if s, ok := types.Unalias(t).Underlying().(*types.Slice); ok {
				way |= bitLeads
				if e, _ := inBytes(s.Elem()); e != nil && classOf(e) != imaginary {
					way |= bitPlain
				} else {
					way |= bitList
				}
				t = s.Elem()
			}
			size := bytesOf(t)
			if d == nil || size < 0 {
				return strings.Repeat("-", min(1, max(0, -size)))
			}
			code := ""
			if way&bitPlain != 0 {
				code = "[" + b.plainClass(d, t, true) + "]"
			} else {
				code, _ = b.layout(d, t)
			}
			if way == 0 {
				return fmt.Sprintf("[%d,%s]", size, code)
			}
			return fmt.Sprintf("[%d,%s,%d]", size, code, way)
		}
		return &wish{
			fits:  func(t types.Type) bool { return classOf(t) != dynamic && look(nil, t) == "" },
			grant: func(t types.Type, g *decl) string { return look(g, t) },
		}
	}
	facts["encoding/binary.complexes"] = facts["fmt.complexes"]
	addPieces(map[string]string{
		"$sizeOf":   `const $sizeOf=(x,r)=>{const[n,,w]=x&&x.$layout||[-1];return n<0||x.$==null||r&&!(w&8)?-1:w&6?n*(w&1?x.$.$:x.$).n:n}`,
		"$leavesOf": `const $leavesOf=(x,r)=>{const[,l,w]=x.$layout,h=w&1?x.$:x,s=h.$,f=[];if(w&2)for(let i=0;i<s.n;i++)$leaves(l,s.a,s.o+i,f,r);else $leaves(l,h,"$",f,r);return $list(f)}`,
		// The plain values in the place k of h, which has the layout l, go to f.
		"$leaves": `const $leaves=(l,h,k,f,r)=>{if(l.call)f.push(new l(new $Ref(h,k)));else if(l[0]&&l[0].call)f.push(new l[0](l[1]?$list(h[k]):h[k]));else if(l[0]>=0)for(let i=0;i<l[0];i++)$leaves(l[1],h[k],i,f,r);else for(const[p,m,s]of l)p?r&&s?f.push($go{encoding/binary.hidden}(s)):$leaves(m,h[k],p,f,r):f.push($go{encoding/binary.blank}(m))}`,
	})
}

// inBytes returns the basic type of t if a value of it has a fixed size, how many bytes that
// is, and nil for another type.
func inBytes(t types.Type) (*types.Basic, int) {
	b, ok := types.Unalias(t).Underlying().(*types.Basic)
	if !ok {
		return nil, -1
	}
	switch b.Kind() {
	case types.Bool, types.Int8, types.Uint8:
		return b, 1
	case types.Int16, types.Uint16:
		return b, 2
	case types.Int32, types.Uint32, types.Float32:
		return b, 4
	case types.Int64, types.Uint64, types.Float64, types.Complex64:
		return b, 8
	case types.Complex128:
		return b, 16
	}
	return nil, -1
}

// bytesOf returns how many bytes a value of type t takes, or -1 if it has no fixed size.
func bytesOf(t types.Type) int {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Array:
		if n := bytesOf(u.Elem()); n >= 0 {
			return n * int(u.Len())
		}
	case *types.Struct:
		sum := 0
		for f := range u.Fields() {
			n := bytesOf(f.Type())
			if n < 0 {
				return -1
			}
			sum += n
		}
		return sum
	case *types.Basic:
		_, n := inBytes(t)
		return n
	}
	return -1
}

// plainClass returns the class of pointers to the basic type of t, or of slices of it.
func (b *builder) plainClass(d *decl, t types.Type, list bool) string {
	basic, _ := inBytes(t)
	if list {
		return b.make(d, types.NewSlice(types.Typ[basic.Kind()]))
	}
	return b.make(d, types.NewPointer(types.Typ[basic.Kind()]))
}

// layout returns the layout of the type t, which has a fixed size, and the method with which
// reflection sets the first plain value in it, or "" if there is none.
func (b *builder) layout(d *decl, t types.Type) (code, set string) {
	switch u := types.Unalias(t).Underlying().(type) {
	case *types.Array:
		if e, _ := inBytes(u.Elem()); e != nil && classOf(e) != imaginary {
			code, set = "["+b.plainClass(d, e, true)+",1]", setter(e)
		} else {
			code, set = b.layout(d, u.Elem())
			code = fmt.Sprintf("[%d,%s]", u.Len(), code)
		}
		if u.Len() == 0 {
			set = ""
		}
		return code, set
	case *types.Struct:
		if b.prog.shortened(t) {
			b.fail(b.now, "page code can't have the bytes of %s", b.prog.goName(t))
			return "[]", ""
		}
		var parts []string
		for f := range u.Fields() {
			if f.Name() == "_" {
				if n := bytesOf(f.Type()); n > 0 {
					parts = append(parts, fmt.Sprintf(`["",%d]`, n))
				}
				continue
			}
			l, first := b.layout(d, f.Type())
			part := "[" + quote(f.Name()) + "," + l
			if first != "" && !f.Exported() && !(f.Embedded() && classOf(f.Type()) == object) {
				part += "," + quote(first)
			}
			if set == "" {
				set = first
			}
			parts = append(parts, part+"]")
		}
		return "[" + strings.Join(parts, ",") + "]", set
	}
	e, _ := inBytes(t)
	return b.plainClass(d, e, false), setter(e)
}

// setter returns the method of reflect.Value that sets a value of this type.
func setter(b *types.Basic) string {
	switch info := b.Info(); {
	case info&types.IsBoolean != 0:
		return "SetBool"
	case info&types.IsUnsigned != 0:
		return "SetUint"
	case info&types.IsInteger != 0:
		return "SetInt"
	case info&types.IsFloat != 0:
		return "SetFloat"
	}
	return "SetComplex"
}
