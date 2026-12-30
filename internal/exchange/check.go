package exchange

import (
	"bytes"
	"errors"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"
)

// Check reads and validates an exchange file, every issue placed at its line
// and column. The file is nil when it could not be read at all.
func Check(data []byte) (*File, []Issue) {
	// Des éditeurs Windows ajoutent une marque d'ordre des octets, que le lecteur
	// YAML prendrait pour le début de la première clé.
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	f, err := Parse(data)
	if err != nil {
		issue := Issue{Severity: "error", Message: err.Error()}
		var ye yaml.Error
		if errors.As(err, &ye) {
			issue.Message = ye.GetMessage()
			if tk := ye.GetToken(); tk != nil {
				issue.Line, issue.Column = tk.Position.Line, tk.Position.Column
			}
		}
		return nil, []Issue{issue}
	}
	issues := Validate(f)
	locate(data, issues)
	return f, issues
}

// locate places each issue at the line and column of its YAML path.
//
// Une anomalie peut désigner un champ absent, « obligatoire » : elle prend alors
// la position du plus proche parent présent dans le fichier.
func locate(data []byte, issues []Issue) {
	if len(issues) == 0 {
		return
	}
	file, err := parser.ParseBytes(data, 0)
	if err != nil {
		return
	}
	for i := range issues {
		for loc := issues[i].Location; loc != ""; loc = parent(loc) {
			if node := find(file, loc); node != nil {
				pos := start(node).GetToken().Position
				issues[i].Line, issues[i].Column = pos.Line, pos.Column
				break
			}
		}
	}
}

func find(file *ast.File, loc string) ast.Node {
	p, err := yaml.PathString("$." + loc)
	if err != nil {
		return nil
	}
	node, err := p.FilterFile(file)
	if err != nil || node == nil || node.GetToken() == nil {
		return nil
	}
	return node
}

// start is where a node begins for the reader. Le jeton d'une table est son
// premier « : », là où le joueur cherche la première clé.
func start(node ast.Node) ast.Node {
	switch n := node.(type) {
	case *ast.MappingNode:
		if len(n.Values) > 0 {
			return n.Values[0].Key
		}
	case *ast.MappingValueNode:
		return n.Key
	}
	return node
}

// parent drops the last segment of a location: a.b[2].c → a.b[2] → a.b → a.
func parent(loc string) string {
	if strings.HasSuffix(loc, "]") {
		return loc[:strings.LastIndexByte(loc, '[')]
	}
	if i := strings.LastIndexByte(loc, '.'); i >= 0 {
		return loc[:i]
	}
	return ""
}
