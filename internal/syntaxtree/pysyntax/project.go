package pysyntax

import (
	"strconv"
	"strings"

	"github.com/berquerant/agent-skills/internal/syntaxtree"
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

// collectImports performs a full-tree pre-pass to populate moduleAliases
// (`import mod as alias`) and symbolAliases (`from mod import sym as alias`)
// before projecting calls, so aliased calls inside functions resolve accurately
// even when imports appear later in the file.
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

// projectTopLevel projects direct children of the Python module root with
// isTopLevel=true so only top-level `if __name__ == "__main__":` guards qualify
// for nesting exemption.
func (p *projector) projectTopLevel(root *gotreesitter.Node) []syntaxtree.Node {
	if root == nil {
		return nil
	}
	var out []syntaxtree.Node
	for _, ch := range root.Children() {
		out = append(out, p.projectNodeWithScope(ch, true)...)
	}
	return out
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
	return p.projectNodeWithScope(n, false)
}

func (p *projector) projectNodeWithScope(n *gotreesitter.Node, isTopLevel bool) []syntaxtree.Node {
	if n == nil || !n.IsNamed() {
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
		return p.projectIfStmt(n, isTopLevel)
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

// projectFunctionDef emits a KindFunction node and wraps it in KindAsync when
// declared with `async def`, so both helper count and concurrency are recorded.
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

// projectIfStmt unwraps a top-level `if __name__ == "__main__":` guard only
// when it has no else/elif alternative; otherwise it emits a normal
// KindBranchBlock so hazards in alternative branches or nested guards are never
// dropped.
func (p *projector) projectIfStmt(n *gotreesitter.Node, isTopLevel bool) []syntaxtree.Node {
	if isTopLevel && p.isMainGuard(n) && !p.hasIfAlternative(n) {
		consequence := n.ChildByFieldName("consequence", p.lang)
		return p.projectChildren(consequence)
	}
	return []syntaxtree.Node{
		syntaxtree.NewNode(syntaxtree.KindBranchBlock, p.spanOf(n), syntaxtree.NodeDetail{}, p.projectChildren(n)...),
	}
}

func (p *projector) hasIfAlternative(n *gotreesitter.Node) bool {
	for _, ch := range n.Children() {
		switch p.nodeType(ch) {
		case "else_clause", "elif_clause":
			return true
		}
	}
	return false
}

func (p *projector) isMainGuard(n *gotreesitter.Node) bool {
	cond := p.text(n.ChildByFieldName("condition", p.lang))
	normalized := strings.ReplaceAll(cond, " ", "")
	return normalized == `__name__=="__main__"` ||
		normalized == `__name__=='__main__'` ||
		normalized == `"__main__"==__name__` ||
		normalized == `'__main__'==__name__`
}

// projectSubscript detects 1-based positional CLI argument references via
// sys.argv[N] (including module aliases such as `import sys as s`).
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
