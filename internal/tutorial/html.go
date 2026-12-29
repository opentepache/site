package tutorial

import (
	"bytes"
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Labels son los textos de los bloques de código, en el idioma de la página.
type Labels struct{ Terminal, Output, Copy, Copied string }

var internalRE = regexp.MustCompile(`^\.\./([a-z0-9-]+)/$`)

func parse(src []byte) ast.Node {
	md := goldmark.New(goldmark.WithExtensions(extension.Table))
	return md.Parser().Parse(text.NewReader(src))
}

// check rechaza lo que la guía no admite: HTML, imágenes, títulos fuera de ##
// y ###, bloques de código sin lenguaje y enlaces que no sean https o a otro
// tutorial (FR-016).
func check(src []byte) error {
	return ast.Walk(parse(src), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.HTMLBlock, *ast.RawHTML:
			return ast.WalkStop, fmt.Errorf("el texto no admite HTML")
		case *ast.Image:
			return ast.WalkStop, fmt.Errorf("el texto no admite imágenes")
		case *ast.CodeBlock:
			return ast.WalkStop, fmt.Errorf("los bloques de código van entre ``` y con su lenguaje, no con sangría")
		case *ast.FencedCodeBlock:
			if len(n.Language(src)) == 0 {
				return ast.WalkStop, fmt.Errorf("hay un bloque de código sin lenguaje (sh, text, yaml…)")
			}
		case *ast.Heading:
			if n.Level != 2 && n.Level != 3 {
				return ast.WalkStop, fmt.Errorf("título de nivel %d; solo se usan ## y ###", n.Level)
			}
		case *ast.Link:
			if err := checkLink(string(n.Destination)); err != nil {
				return ast.WalkStop, err
			}
		case *ast.AutoLink:
			if err := checkLink(string(n.URL(src))); err != nil {
				return ast.WalkStop, err
			}
		}
		return ast.WalkContinue, nil
	})
}

func checkLink(dst string) error {
	if strings.HasPrefix(dst, "https://") || internalRE.MatchString(dst) {
		return nil
	}
	return fmt.Errorf("enlace %q; solo https:// o ../<id>/ de otro tutorial", dst)
}

// internalLinks son los id de los tutoriales que enlaza un texto.
func internalLinks(src []byte) []string {
	var out []string
	_ = ast.Walk(parse(src), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if l, ok := n.(*ast.Link); ok && entering {
			if m := internalRE.FindSubmatch(l.Destination); m != nil {
				out = append(out, string(m[1]))
			}
		}
		return ast.WalkContinue, nil
	})
	return out
}

// HTML convierte el texto. goldmark escapa el contenido y omite el HTML crudo
// (que check ya rechazó); aquí solo se cambian los bloques de código, las
// tablas y los enlaces para que usen los estilos del sitio.
func (p *Page) HTML(l Labels) (template.HTML, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.Table),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(&blocks{labels: l}, 100))),
	)
	var b bytes.Buffer
	if err := md.Convert(p.body, &b, parser.WithContext(parser.NewContext(parser.WithIDs(&ids{used: map[string]bool{}})))); err != nil {
		return "", err
	}
	out := strings.ReplaceAll(b.String(), "<table>", `<div class="scroll" tabindex="0"><table>`)
	out = strings.ReplaceAll(out, "</table>", "</table></div>")
	return template.HTML(out), nil
}

// blocks pinta los bloques de código: los sh y los archivos, con botón de
// copiar; los text son la salida de una orden.
type blocks struct {
	labels Labels
	n      int
}

func (r *blocks) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.code)
	reg.Register(extast.KindTableHeader, header)
}

func (r *blocks) code(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)
	var body strings.Builder
	for i := 0; i < n.Lines().Len(); i++ {
		s := n.Lines().At(i)
		body.Write(s.Value(src))
	}
	code := template.HTMLEscapeString(strings.TrimSuffix(body.String(), "\n"))
	lang := string(n.Language(src))
	esc := template.HTMLEscapeString
	if lang == "text" {
		fmt.Fprintf(w, "<pre class=\"cmd out\" tabindex=\"0\" aria-label=\"%s\"><code>%s</code></pre>\n", esc(r.labels.Output), code)
		return ast.WalkSkipChildren, nil
	}
	label := lang
	if lang == "sh" {
		label = r.labels.Terminal
	}
	r.n++
	fmt.Fprintf(w, "<div class=\"block\">\n<div class=\"panel-head\"><p>%s</p><button class=\"copy\" type=\"button\" hidden data-copy=\"code-%d\" data-done=\"%s\">%s</button></div>\n"+
		"<pre class=\"cmd\" tabindex=\"0\" aria-label=\"%s\"><code id=\"code-%d\">%s</code></pre>\n</div>\n",
		esc(label), r.n, esc(r.labels.Copied), esc(r.labels.Copy), esc(label), r.n, code)
	return ast.WalkSkipChildren, nil
}

// header abre la fila de títulos de una tabla; las celdas llevan scope.
func header(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		for c := node.FirstChild(); c != nil; c = c.NextSibling() {
			c.SetAttributeString("scope", []byte("col"))
		}
		_, _ = w.WriteString("<thead>\n<tr>\n")
		return ast.WalkContinue, nil
	}
	_, _ = w.WriteString("</tr>\n</thead>\n")
	if node.NextSibling() != nil {
		_, _ = w.WriteString("<tbody>\n")
	}
	return ast.WalkContinue, nil
}

// ids da a cada título un ancla legible también en español: quita los acentos
// en lugar de las letras.
type ids struct{ used map[string]bool }

var folds = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")

func (s *ids) Generate(value []byte, _ ast.NodeKind) []byte {
	var b strings.Builder
	for _, r := range folds.Replace(strings.ToLower(string(value))) {
		switch {
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	base := "s-" + strings.TrimSuffix(b.String(), "-") // s-: no choca con los id del sitio
	id := base
	for i := 2; s.used[id]; i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}
	s.used[id] = true
	return []byte(id)
}

func (s *ids) Put(value []byte) { s.used[string(value)] = true }
