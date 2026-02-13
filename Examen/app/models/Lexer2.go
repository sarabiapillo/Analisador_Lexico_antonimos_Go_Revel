package models

import (
	"strings"
	"unicode"
)

// PalabraConAntonimo representa una palabra encontrada y su antónimo
type PalabraConAntonimo struct {
	Palabra       string
	Antonimo      string
	Linea         int
	Posicion      int
	TieneAntonimo bool
	EsVerbo       bool
}

// AnalizadorAntonimos analiza texto buscando palabras con antónimos
type AnalizadorAntonimos struct {
	texto     string
	antonimos map[string]string
	verbos    map[string]bool
}

// NuevoAnalizadorAntonimos crea una nueva instancia
func NuevoAnalizadorAntonimos(texto string) *AnalizadorAntonimos {
	// Definir antónimos (mínimo 10)
	antonimos := map[string]string{
		// Verbos
		"abrir":     "cerrar",
		"cerrar":    "abrir",
		"subir":     "bajar",
		"bajar":     "subir",
		"entrar":    "salir",
		"salir":     "entrar",
		"encender":  "apagar",
		"apagar":    "encender",
		"comenzar":  "terminar",
		"terminar":  "comenzar",
		"empezar":   "finalizar",
		"finalizar": "empezar",
		"aumentar":  "disminuir",
		"disminuir": "aumentar",
		"crecer":    "decrecer",
		"decrecer":  "crecer",

		// Adjetivos
		"grande":  "pequeño",
		"pequeño": "grande",
		"alto":    "bajo",
		"bajo":    "alto",
		"bueno":   "malo",
		"malo":    "bueno",
		"feliz":   "triste",
		"triste":  "feliz",
		"rápido":  "lento",
		"lento":   "rápido",
		"fácil":   "difícil",
		"difícil": "fácil",
		"claro":   "oscuro",
		"oscuro":  "claro",
		"nuevo":   "viejo",
		"viejo":   "nuevo",
		"limpio":  "sucio",
		"sucio":   "limpio",
	}

	// Definir cuáles son verbos
	verbos := map[string]bool{
		"abrir": true, "cerrar": true, "subir": true, "bajar": true,
		"entrar": true, "salir": true, "encender": true, "apagar": true,
		"comenzar": true, "terminar": true, "empezar": true, "finalizar": true,
		"aumentar": true, "disminuir": true, "crecer": true, "decrecer": true,
	}

	return &AnalizadorAntonimos{
		texto:     texto,
		antonimos: antonimos,
		verbos:    verbos,
	}
}

// Analizar procesa el texto y encuentra palabras con antónimos
func (a *AnalizadorAntonimos) Analizar() []PalabraConAntonimo {
	resultado := []PalabraConAntonimo{}
	lineas := strings.Split(a.texto, "\n")

	for numLinea, linea := range lineas {
		palabras := a.extraerPalabras(linea)

		for posicion, palabra := range palabras {
			palabraLower := strings.ToLower(palabra)

			if antonimo, existe := a.antonimos[palabraLower]; existe {
				esVerbo := a.verbos[palabraLower]

				resultado = append(resultado, PalabraConAntonimo{
					Palabra:       palabra,
					Antonimo:      antonimo,
					Linea:         numLinea + 1,
					Posicion:      posicion + 1,
					TieneAntonimo: true,
					EsVerbo:       esVerbo,
				})
			}
		}
	}

	return resultado
}

// extraerPalabras divide el texto en palabras
func (a *AnalizadorAntonimos) extraerPalabras(texto string) []string {
	palabras := []string{}
	palabra := ""

	for _, char := range texto {
		if unicode.IsLetter(char) || char == 'ñ' || char == 'Ñ' || char == 'á' || char == 'é' || char == 'í' || char == 'ó' || char == 'ú' {
			palabra += string(char)
		} else {
			if palabra != "" {
				palabras = append(palabras, palabra)
				palabra = ""
			}
		}
	}

	if palabra != "" {
		palabras = append(palabras, palabra)
	}

	return palabras
}

// ContarPalabras cuenta el total de palabras en el texto
func (a *AnalizadorAntonimos) ContarPalabras() int {
	total := 0
	lineas := strings.Split(a.texto, "\n")

	for _, linea := range lineas {
		palabras := a.extraerPalabras(linea)
		total += len(palabras)
	}

	return total
}

// ContarPalabrasConAntonimo cuenta cuántas palabras tienen antónimo
func (a *AnalizadorAntonimos) ContarPalabrasConAntonimo() int {
	contador := 0
	lineas := strings.Split(a.texto, "\n")

	for _, linea := range lineas {
		palabras := a.extraerPalabras(linea)

		for _, palabra := range palabras {
			palabraLower := strings.ToLower(palabra)
			if _, existe := a.antonimos[palabraLower]; existe {
				contador++
			}
		}
	}

	return contador
}

// ContarVerbosConAntonimo cuenta verbos que tienen antónimo
func (a *AnalizadorAntonimos) ContarVerbosConAntonimo() int {
	contador := 0
	lineas := strings.Split(a.texto, "\n")

	for _, linea := range lineas {
		palabras := a.extraerPalabras(linea)

		for _, palabra := range palabras {
			palabraLower := strings.ToLower(palabra)
			if _, tieneAntonimo := a.antonimos[palabraLower]; tieneAntonimo {
				if a.verbos[palabraLower] {
					contador++
				}
			}
		}
	}

	return contador
}

// ObtenerEstadisticas obtiene estadísticas del análisis
func (a *AnalizadorAntonimos) ObtenerEstadisticas() map[string]int {
	return map[string]int{
		"TotalPalabras":        a.ContarPalabras(),
		"ConAntonimo":          a.ContarPalabrasConAntonimo(),
		"VerbosConAntonimo":    a.ContarVerbosConAntonimo(),
		"AdjetivosConAntonimo": a.ContarPalabrasConAntonimo() - a.ContarVerbosConAntonimo(),
		"TotalLineas":          len(strings.Split(a.texto, "\n")),
	}
}
