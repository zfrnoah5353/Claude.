package main

import "strings"

// vdf is a node of Valve's KeyValues text format. Keys are lower-cased.
type vdf struct {
	keys []string
	strs map[string]string
	objs map[string]*vdf
}

func newVDF() *vdf {
	return &vdf{strs: map[string]string{}, objs: map[string]*vdf{}}
}

func (v *vdf) Get(k string) *vdf {
	if v == nil {
		return nil
	}
	return v.objs[strings.ToLower(k)]
}

func (v *vdf) Str(k string) string {
	if v == nil {
		return ""
	}
	return v.strs[strings.ToLower(k)]
}

func (v *vdf) Keys() []string {
	if v == nil {
		return nil
	}
	return v.keys
}

func parseVDF(src string) *vdf {
	p := &vdfParser{s: src}
	root := newVDF()
	p.parseInto(root)
	return root
}

type vdfParser struct {
	s string
	i int
}

// token returns the next token; kind is 's' string, '{', '}' or 0 at EOF.
func (p *vdfParser) token() (byte, string) {
	for p.i < len(p.s) {
		c := p.s[p.i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			p.i++
		case c == '/' && p.i+1 < len(p.s) && p.s[p.i+1] == '/':
			for p.i < len(p.s) && p.s[p.i] != '\n' {
				p.i++
			}
		case c == '{' || c == '}':
			p.i++
			return c, ""
		case c == '"':
			p.i++
			var b strings.Builder
			for p.i < len(p.s) {
				c = p.s[p.i]
				if c == '\\' && p.i+1 < len(p.s) {
					n := p.s[p.i+1]
					switch n {
					case 'n':
						b.WriteByte('\n')
					case 't':
						b.WriteByte('\t')
					default:
						b.WriteByte(n)
					}
					p.i += 2
					continue
				}
				if c == '"' {
					p.i++
					break
				}
				b.WriteByte(c)
				p.i++
			}
			return 's', b.String()
		case c == '[': // conditional like [$WIN32]
			for p.i < len(p.s) && p.s[p.i] != ']' {
				p.i++
			}
			p.i++
		default:
			st := p.i
			for p.i < len(p.s) {
				c = p.s[p.i]
				if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '{' || c == '}' || c == '"' {
					break
				}
				p.i++
			}
			return 's', p.s[st:p.i]
		}
	}
	return 0, ""
}

func (p *vdfParser) parseInto(node *vdf) {
	for {
		k, key := p.token()
		if k == 0 || k == '}' {
			return
		}
		if k != 's' {
			continue
		}
		lk := strings.ToLower(key)
		t, val := p.token()
		switch t {
		case 's':
			if _, ok := node.strs[lk]; !ok {
				node.keys = append(node.keys, lk)
			}
			node.strs[lk] = val
		case '{':
			child := newVDF()
			p.parseInto(child)
			if old, ok := node.objs[lk]; ok {
				// merge duplicates
				for _, ck := range child.keys {
					if o, ok := child.objs[ck]; ok {
						old.objs[ck] = o
					} else {
						old.strs[ck] = child.strs[ck]
					}
					old.keys = append(old.keys, ck)
				}
			} else {
				node.keys = append(node.keys, lk)
				node.objs[lk] = child
			}
		default:
			return
		}
	}
}
