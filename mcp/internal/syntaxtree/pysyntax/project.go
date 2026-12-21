package pysyntax

import (
	"strconv"
	"strings"

	"github.com/berquerant/agent-skills/mcp/internal/syntaxtree"
	"github.com/odvcencio/gotreesitter"
)

type qualifiedSymbol struct {
	module string
	name   string
}

type projector struct {
	lang          *gotreesitter.Language
	src           []byte
	moduleAliases map[string]string
	symbolAliases map[string]qualifiedSymbol
}

func (p *projector) spanOf(n *gotreesitter.Node) syntaxtree.Span {
	if n == nil {
		return syntaxtree.Span{}
	}
	return syntaxtree.Span{
		StartLine: int(n.StartPoint().Row) + 1,
		EndLine:   int(n.EndPoint().Row) + 1,
	}
}

func (p *projector) nodeType(n *gotreesitter.Node) string {
	if n == nil {
		return ""
	}
	return n.Type(p.lang)
}

func (p *projector) text(n *gotreesitter.Node) string {
	if n == nil {
		return ""
	}
	return strings.TrimSpace(n.Text(p.src))
}

func (p *projector) collectImports(n *gotreesitter.Node) {
	if n == nil {
		return
	}
	switch p.nodeType(n) {
	case "import_statement":
		p.recordImportStmt(n)
	case "import_from_statement":
		p.recordImportFromStmt(n)
	}
	for _, ch := range n.Children() {
		p.collectImports(ch)
	}
}

func (p *projector) recordImportStmt(n *gotreesitter.Node) {
	for _, ch := range n.Children() {
		switch p.nodeType(ch) {
		case "dotted_name":
			mod := p.text(ch)
			if mod != "" {
				p.moduleAliases[mod] = mod
			}
		case "aliased_import":
			nameNode := ch.ChildByFieldName("name", p.lang)
			aliasNode := ch.ChildByFieldName("alias", p.lang)
			mod := p.text(nameNode)
			alias := p.text(aliasNode)
			if mod != "" && alias != "" {
				p.moduleAliases[alias] = mod
			}
		}
	}
}

func (p *projector) recordImportFromStmt(n *gotreesitter.Node) {
	modNode := n.ChildByFieldName("module_name", p.lang)
	mod := p.text(modNode)
	if mod == "" {
		return
	}
	for _, ch := range n.Children() {
		if ch == modNode {
			continue
		}
		switch p.nodeType(ch) {
		case "dotted_name", "identifier":
			sym := p.text(ch)
			if sym != "" {
				p.symbolAliases[sym] = qualifiedSymbol{module: mod, name: sym}
			}
		case "aliased_import":
			nameNode := ch.ChildByFieldName("name", p.lang)
			aliasNode := ch.ChildByFieldName("alias", p.lang)
			sym := p.text(nameNode)
			alias := p.text(aliasNode)
			if sym != "" && alias != "" {
				p.symbolAliases[alias] = qualifiedSymbol{module: mod, name: sym}
			}
		}
	}
}

func (p *projector) projectChildren(n *gotreesitter.Node) []syntaxtree.Node {
	if n == nil {
		return nil
	}
	var out []syntaxtree.Node
	for _, ch := range n.Children() {
		out = append(out, p.projectNode(ch)...)
	}
	return out
}

func (p *projector) projectNode(n *gotreesitter.Node) []syntaxtree.Node {
	if n == nil {
		return nil
	}
	switch p.nodeType(n) {
	case "import_statement", "import_from_statement":
		return p.projectImportConstructs(n)
	case "function_definition":
		return p.projectFunctionDef(n)
	case "lambda":
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindFunction, p.spanOf(n), syntaxtree.NodeDetail{}, p.projectChildren(n)...),
		}
	case "if_statement":
		return p.projectIfStmt(n)
	case "for_statement", "while_statement", "match_statement", "try_statement",
		"list_comprehension", "dictionary_comprehension", "set_comprehension", "generator_expression":
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindBranchBlock, p.spanOf(n), syntaxtree.NodeDetail{}, p.projectChildren(n)...),
		}
	case "elif_clause", "except_clause", "case_clause":
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindBranchArm, p.spanOf(n), syntaxtree.NodeDetail{}, p.projectChildren(n)...),
		}
	case "boolean_operator", "conditional_expression":
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindBranchOp, p.spanOf(n), syntaxtree.NodeDetail{}, p.projectChildren(n)...),
		}
	case "call":
		return p.projectCall(n)
	case "subscript":
		return p.projectSubscript(n)
	default:
		return p.projectChildren(n)
	}
}

func (p *projector) projectImportConstructs(n *gotreesitter.Node) []syntaxtree.Node {
	var out []syntaxtree.Node
	if p.nodeType(n) == "import_from_statement" {
		if mod := p.text(n.ChildByFieldName("module_name", p.lang)); mod != "" {
			out = append(out, p.newImportNode(n, mod))
		}
		return out
	}
	for _, ch := range n.Children() {
		switch p.nodeType(ch) {
		case "dotted_name":
			if mod := p.text(ch); mod != "" {
				out = append(out, p.newImportNode(ch, mod))
			}
		case "aliased_import":
			if mod := p.text(ch.ChildByFieldName("name", p.lang)); mod != "" {
				out = append(out, p.newImportNode(ch, mod))
			}
		}
	}
	return out
}

func (p *projector) newImportNode(n *gotreesitter.Node, mod string) syntaxtree.Node {
	return syntaxtree.NewNode(
		syntaxtree.KindConstruct,
		p.spanOf(n),
		syntaxtree.NodeDetail{
			Construct: &syntaxtree.ConstructDetail{
				Kind: syntaxtree.ConstructImport,
				Name: mod,
			},
		},
	)
}

func (p *projector) projectFunctionDef(n *gotreesitter.Node) []syntaxtree.Node {
	fnNode := syntaxtree.NewNode(
		syntaxtree.KindFunction,
		p.spanOf(n),
		syntaxtree.NodeDetail{},
		p.projectChildren(n)...,
	)
	if hasAsyncToken(n, p.src) {
		return []syntaxtree.Node{
			syntaxtree.NewNode(syntaxtree.KindAsync, p.spanOf(n), syntaxtree.NodeDetail{}, fnNode),
		}
	}
	return []syntaxtree.Node{fnNode}
}

func hasAsyncToken(n *gotreesitter.Node, src []byte) bool {
	for _, ch := range n.Children() {
		if ch != nil && strings.TrimSpace(ch.Text(src)) == "async" {
			return true
		}
	}
	return false
}

func (p *projector) projectIfStmt(n *gotreesitter.Node) []syntaxtree.Node {
	if p.isMainGuard(n) {
		consequence := n.ChildByFieldName("consequence", p.lang)
		return p.projectChildren(consequence)
	}
	return []syntaxtree.Node{
		syntaxtree.NewNode(syntaxtree.KindBranchBlock, p.spanOf(n), syntaxtree.NodeDetail{}, p.projectChildren(n)...),
	}
}

func (p *projector) isMainGuard(n *gotreesitter.Node) bool {
	cond := p.text(n.ChildByFieldName("condition", p.lang))
	normalized := strings.ReplaceAll(cond, " ", "")
	return normalized == `__name__=="__main__"` ||
		normalized == `__name__=='__main__'` ||
		normalized == `"__main__"==__name__` ||
		normalized == `'__main__'==__name__`
}

func (p *projector) projectSubscript(n *gotreesitter.Node) []syntaxtree.Node {
	var out []syntaxtree.Node
	valNode := n.ChildByFieldName("value", p.lang)
	subNode := n.ChildByFieldName("subscript", p.lang)
	if p.isSysArgv(valNode) {
		if idx, err := strconv.Atoi(p.text(subNode)); err == nil && idx > 0 {
			out = append(out, syntaxtree.NewNode(
				syntaxtree.KindParamRef,
				p.spanOf(n),
				syntaxtree.NodeDetail{ParamIndex: idx},
			))
		}
	}
	out = append(out, p.projectChildren(n)...)
	return out
}

func (p *projector) isSysArgv(n *gotreesitter.Node) bool {
	if p.nodeType(n) != "attribute" {
		return false
	}
	obj := p.text(n.ChildByFieldName("object", p.lang))
	attr := p.text(n.ChildByFieldName("attribute", p.lang))
	if attr != "argv" {
		return false
	}
	resolved := p.moduleAliases[obj]
	return obj == "sys" || resolved == "sys"
}

func (p *projector) projectCall(n *gotreesitter.Node) []syntaxtree.Node {
	fnNode := n.ChildByFieldName("function", p.lang)
	argsNode := n.ChildByFieldName("arguments", p.lang)
	qualifier, name, isDyn := p.resolveCallee(fnNode)
	args := p.extractCallArgs(qualifier, name, argsNode)
	children := p.projectChildren(argsNode)
	if p.nodeType(fnNode) == "attribute" {
		children = append(children, p.projectNode(fnNode.ChildByFieldName("object", p.lang))...)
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

func (p *projector) extractCallArgs(qualifier, name string, argsNode *gotreesitter.Node) []syntaxtree.ArgInfo {
	if argsNode == nil {
		return nil
	}
	flattenFirstList := qualifier == "subprocess" && isSubprocessExecFunc(name)
	var out []syntaxtree.ArgInfo
	posIdx := 0
	for _, ch := range argsNode.Children() {
		if ch == nil || !ch.IsNamed() {
			continue
		}
		if p.nodeType(ch) == "keyword_argument" {
			key := p.text(ch.ChildByFieldName("name", p.lang))
			valNode := ch.ChildByFieldName("value", p.lang)
			arg := p.extractExprArg(valNode)
			arg.Keyword = key
			out = append(out, arg)
			continue
		}
		if flattenFirstList && posIdx == 0 && (p.nodeType(ch) == "list" || p.nodeType(ch) == "tuple") {
			for _, elem := range ch.Children() {
				if elem != nil && elem.IsNamed() {
					out = append(out, p.extractExprArg(elem))
				}
			}
			posIdx++
			continue
		}
		out = append(out, p.extractExprArg(ch))
		posIdx++
	}
	return out
}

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
	for _, ch := range n.Children() {
		if p.hasInterpolation(ch) {
			return true
		}
	}
	return false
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
