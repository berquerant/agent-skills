package pysyntax

import (
	"slices"
	"strings"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
	"github.com/odvcencio/gotreesitter"
)

// projectCall normalizes a Python call expression and traverses both arguments
// and non-identifier callees (attribute objects, lambda IIFEs, chained calls)
// so nested hazards cannot hide inside the callee expression.
func (p *projector) projectCall(n *gotreesitter.Node) []syntaxtree.Node {
	fnNode := n.ChildByFieldName("function", p.lang)
	argsNode := n.ChildByFieldName("arguments", p.lang)
	qualifier, name, isDyn := p.resolveCallee(fnNode)
	args := p.extractCallArgs(qualifier, name, argsNode)
	children := p.projectChildren(argsNode)
	switch p.nodeType(fnNode) {
	case "identifier":
		// Identifier callee has no nested sub-expressions.
	case "attribute":
		children = append(children, p.projectNode(fnNode.ChildByFieldName("object", p.lang))...)
	default:
		children = append(children, p.projectNode(fnNode)...)
	}

	return []syntaxtree.Node{
		syntaxtree.NewNode(
			syntaxtree.KindCall,
			p.spanOf(n),
			syntaxtree.NodeDetail{
				Call: &syntaxtree.CallDetail{
					Name:            name,
					Qualifier:       qualifier,
					IsDynamicCallee: isDyn,
					Args:            args,
				},
			},
			children...,
		),
	}
}

// resolveCallee returns (qualifier, name, isDynamic) for a call target,
// expanding `from mod import sym` aliases and `import mod as alias` qualifiers.
func (p *projector) resolveCallee(fn *gotreesitter.Node) (string, string, bool) {
	if fn == nil {
		return "", "", true
	}
	switch p.nodeType(fn) {
	case "identifier":
		ident := p.text(fn)
		if sym, ok := p.symbolAliases[ident]; ok {
			return sym.module, sym.name, false
		}
		return "", ident, false
	case "attribute":
		obj := p.text(fn.ChildByFieldName("object", p.lang))
		attr := p.text(fn.ChildByFieldName("attribute", p.lang))
		if mod, ok := p.moduleAliases[obj]; ok {
			return mod, attr, false
		}
		return obj, attr, false
	default:
		return "", p.text(fn), true
	}
}

// extractCallArgs extracts normalized positional and keyword arguments. For
// subprocess.* execution calls, both positional arg 0 and keyword `args=`
// list/tuple literals are flattened into positional ArgInfo entries so shared
// dynamic-command rules inspect them uniformly with shell command lines.
func (p *projector) extractCallArgs(qualifier, name string, argsNode *gotreesitter.Node) []syntaxtree.ArgInfo {
	if argsNode == nil {
		return nil
	}
	flattenCmdList := qualifier == "subprocess" && isSubprocessExecFunc(name)
	var out []syntaxtree.ArgInfo
	posIdx := 0
	for _, ch := range argsNode.Children() {
		if ch == nil || !ch.IsNamed() {
			continue
		}
		nt := p.nodeType(ch)
		if nt == "keyword_argument" {
			out = append(out, p.extractKeywordArg(ch, flattenCmdList)...)
			continue
		}
		// Fail closed on **kwargs in subprocess.* calls because it may conceal shell=True.
		if flattenCmdList && nt == "dictionary_splat" {
			out = append(out, syntaxtree.ArgInfo{Keyword: "shell", Value: "**kwargs", IsDynamic: true})
			continue
		}
		if flattenCmdList && nt == "list_splat" {
			out = append(out, syntaxtree.ArgInfo{Value: "*args", IsDynamic: true})
			posIdx++
			continue
		}
		if flattenCmdList && posIdx == 0 {
			out = append(out, p.extractFlattenedOrSingle(ch)...)
			posIdx++
			continue
		}
		out = append(out, p.extractExprArg(ch))
		posIdx++
	}
	return out
}

func (p *projector) extractKeywordArg(ch *gotreesitter.Node, flattenCmdList bool) []syntaxtree.ArgInfo {
	key := p.text(ch.ChildByFieldName("name", p.lang))
	valNode := ch.ChildByFieldName("value", p.lang)
	if flattenCmdList && key == "args" {
		return p.extractFlattenedOrSingle(valNode)
	}
	arg := p.extractExprArg(valNode)
	arg.Keyword = key
	return []syntaxtree.ArgInfo{arg}
}

func (p *projector) extractFlattenedOrSingle(n *gotreesitter.Node) []syntaxtree.ArgInfo {
	if t := p.nodeType(n); t == "list" || t == "tuple" {
		var out []syntaxtree.ArgInfo
		for _, elem := range n.Children() {
			if elem != nil && elem.IsNamed() {
				out = append(out, p.extractExprArg(elem))
			}
		}
		return out
	}
	return []syntaxtree.ArgInfo{p.extractExprArg(n)}
}

// extractExprArg classifies a Python expression argument as static (plain
// string or scalar literal) or dynamic (f-strings with interpolation,
// variables, or compound expressions).
func (p *projector) extractExprArg(n *gotreesitter.Node) syntaxtree.ArgInfo {
	if n == nil {
		return syntaxtree.ArgInfo{IsDynamic: true}
	}
	switch p.nodeType(n) {
	case "string":
		if p.hasInterpolation(n) {
			return syntaxtree.ArgInfo{Value: p.text(n), IsDynamic: true}
		}
		return syntaxtree.ArgInfo{Value: unquotePythonString(p.text(n)), IsDynamic: false}
	case "true", "false", "none", "integer", "float":
		return syntaxtree.ArgInfo{Value: p.text(n), IsDynamic: false}
	default:
		return syntaxtree.ArgInfo{Value: p.text(n), IsDynamic: true}
	}
}

func (p *projector) hasInterpolation(n *gotreesitter.Node) bool {
	if n == nil {
		return false
	}
	if p.nodeType(n) == "interpolation" {
		return true
	}
	return slices.ContainsFunc(n.Children(), p.hasInterpolation)
}

func unquotePythonString(raw string) string {
	s := strings.TrimLeft(raw, "rRuUbBfF")
	for _, q := range []string{`"""`, `'''`, `"`, `'`} {
		if len(s) >= 2*len(q) && strings.HasPrefix(s, q) && strings.HasSuffix(s, q) {
			return s[len(q) : len(s)-len(q)]
		}
	}
	return raw
}

func isSubprocessExecFunc(name string) bool {
	switch name {
	case "run", "Popen", "call", "check_call", "check_output":
		return true
	default:
		return false
	}
}
