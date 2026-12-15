package render

import (
	"encoding/json"
	"fmt"
	"strings"

	"opentepache-site/internal/model"
)

// El buscador de la portada, del catálogo y de las categorías
// (specs/015-site-catalog de debfactory, research D5) filtra en el navegador
// con site.js. Cada fila lleva en data-q lo que el buscador compara y la fila
// no muestra, ya normalizado como lo normaliza site.js.

// unaccent quita los diacríticos del español y de los nombres de paquete:
// lo mismo que normalize("NFD") y quitar las marcas combinantes en site.js,
// para los caracteres que aparecen en los textos del sitio.
var unaccent = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u", "ö", "o", "ä", "a", "ç", "c",
)

// normalize pasa un texto a minúsculas y sin diacríticos.
func normalize(s string) string {
	return unaccent.Replace(strings.ToLower(s))
}

// searchText es el data-q de una fila: los identificadores de sus
// categorías, que site.js traduce con catIndex (va una sola vez en el
// formulario). El nombre y el resumen visibles los lee site.js de la fila.
func searchText(p model.Package) string {
	return strings.Join(p.Categories, " ")
}

// catIndex es el data-cats del formulario de búsqueda: por cada categoría con
// paquetes, sus nombres en todos los idiomas, normalizados, en JSON.
func catIndex(pg page) (string, error) {
	idx := map[string]string{}
	for _, c := range pg.M.CategoryIDs() {
		var names []string
		for _, lang := range Langs {
			names = append(names, catName(pg.I18n[lang], c))
		}
		idx[c] = normalize(strings.Join(names, " "))
	}
	b, err := json.Marshal(idx)
	return string(b), err
}

// catName es el nombre traducido de una categoría; una que esta versión no
// conoce se muestra con su identificador (contracts/site-data.md de la fase
// 015: no rompe el render).
func catName(t Strings, id string) string {
	if v, ok := t["cat_"+id]; ok {
		return v
	}
	return id
}

// catLede es la descripción de una categoría y su número de paquetes: el
// primer párrafo de su página y su meta descripción. Una categoría
// desconocida solo lleva el número.
func catLede(t Strings, id string, n int) string {
	count := fmt.Sprintf(t["cat_count"], n)
	if d, ok := t["cat_"+id+"_desc"]; ok {
		return d + " " + count
	}
	return count
}
