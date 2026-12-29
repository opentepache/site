package tutorial

import (
	"strings"
	"testing"
	"testing/fstest"

	"opentepache-site/tutorials"
)

const head = `---
title: Prueba
description: Una descripción de prueba que tiene el largo que pide la guía de estilo del sitio.
packages: [fnm]
tested: {fnm: 1.39.0}
updated: 2026-12-28
---
`

func load(files map[string]string) ([]*Tutorial, error) {
	fsys := fstest.MapFS{}
	for n, s := range files {
		fsys[n] = &fstest.MapFile{Data: []byte(s)}
	}
	return Load(fsys, []string{"en", "es"})
}

// TestRepoTutorials: los tutoriales del repositorio cumplen el formato y se
// convierten (FR-018).
func TestRepoTutorials(t *testing.T) {
	all, err := Load(tutorials.FS, []string{"en", "es"})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range all {
		for lang, p := range tt.Pages {
			if _, err := p.HTML(Labels{}); err != nil {
				t.Errorf("%s/%s: %v", tt.ID, lang, err)
			}
		}
	}
}

func TestLoadRejects(t *testing.T) {
	body := "\nTexto.\n"
	cases := map[string]struct {
		files map[string]string
		want  string
	}{
		"sin metadatos":     {map[string]string{"a/en.md": body}, "faltan los metadatos"},
		"campo desconocido": {map[string]string{"a/en.md": strings.Replace(head, "title:", "autor: x\ntitle:", 1) + body}, "metadatos"},
		"título largo":      {map[string]string{"a/en.md": strings.Replace(head, "Prueba", strings.Repeat("x", 61), 1) + body}, "title"},
		"descripción corta": {map[string]string{"a/en.md": strings.Replace(head, "Una descripción de prueba que tiene el largo que pide la guía de estilo del sitio.", "Corta.", 1) + body}, "description"},
		"sin versión":       {map[string]string{"a/en.md": strings.Replace(head, "{fnm: 1.39.0}", "{bob: 1.0.0}", 1) + body}, "tested"},
		"fecha":             {map[string]string{"a/en.md": strings.Replace(head, "2026-12-28", "28/12/2026", 1) + body}, "updated"},
		"idioma":            {map[string]string{"a/fr.md": head + body}, "idioma desconocido"},
		"id":                {map[string]string{"A_b/en.md": head + body}, "identificador"},
		"idiomas distintos": {map[string]string{"a/en.md": head + body, "a/es.md": strings.Replace(head, "1.39.0", "1.38.0", 1) + body}, "no coinciden"},
		"html":              {map[string]string{"a/en.md": head + "\n<script>alert(1)</script>\n"}, "HTML"},
		"html en línea":     {map[string]string{"a/en.md": head + "\nHola <b>x</b>.\n"}, "HTML"},
		"imagen":            {map[string]string{"a/en.md": head + "\n![x](https://example.com/x.png)\n"}, "imágenes"},
		"h1":                {map[string]string{"a/en.md": head + "\n# X\n"}, "nivel 1"},
		"bloque sin tipo":   {map[string]string{"a/en.md": head + "\n```\nls\n```\n"}, "sin lenguaje"},
		"enlace javascript": {map[string]string{"a/en.md": head + "\n[x](javascript:alert(1))\n"}, "enlace"},
		"enlace roto":       {map[string]string{"a/en.md": head + "\n[x](../b/)\n"}, "no existe"},
		"enlace a un idioma que falta": {map[string]string{"a/en.md": head + "\n[x](../b/)\n", "b/es.md": head + body},
			"no existe en ese idioma"},
	}
	for name, c := range cases {
		if _, err := load(c.files); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %v; se esperaba %q", name, err, c.want)
		}
	}
}

func TestHTML(t *testing.T) {
	all, err := load(map[string]string{"a/es.md": head + "\n## Qué archivos **ñ**\n\n## Qué archivos ñ\n\n```sh norun\necho \"<b>\" && ls\n```\n\n```text\na < b\n```\n\n" +
		"| Tecla | Qué hace |\n|---|---|\n| `q` | Sale |\n\n[otro](../a/)\n"})
	if err != nil {
		t.Fatal(err)
	}
	h, err := all[0].Pages["es"].HTML(Labels{Terminal: "terminal", Output: "Resultado", Copy: "copiar", Copied: "copiado"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<h2 id="s-que-archivos-n">`, `<h2 id="s-que-archivos-n-2">`,
		`<code id="code-1"><span class="l" data-p="$ ">echo &#34;&lt;b&gt;&#34; &amp;&amp; ls</span></code>`, `data-copy="code-1" data-done="copiado">copiar</button>`,
		`<pre class="cmd out" tabindex="0" aria-label="Resultado"><code>a &lt; b</code></pre>`,
		`<div class="scroll" tabindex="0"><table>`, `<th scope="col">Tecla</th>`, "</tbody>\n</table></div>", `<a href="../a/">`,
	} {
		if !strings.Contains(string(h), want) {
			t.Errorf("falta %q en\n%s", want, h)
		}
	}
	if strings.Count(string(h), `class="copy"`) != 1 {
		t.Error("la salida de una orden no lleva botón de copiar")
	}
}
