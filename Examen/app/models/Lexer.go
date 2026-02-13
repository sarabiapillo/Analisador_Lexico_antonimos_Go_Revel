package models

import (
	"fmt"
	"strings"
	"unicode"
)

// TipoToken representa el tipo de token
type TipoToken int

const (
	TOKEN_PALABRA_RESERVADA TipoToken = iota
	TOKEN_IDENTIFICADOR
	TOKEN_NUMERO
	TOKEN_PARENTESIS_APERTURA
	TOKEN_PARENTESIS_CIERRE
	TOKEN_LLAVE_APERTURA
	TOKEN_LLAVE_CIERRE
	TOKEN_PUNTO_COMA
	TOKEN_OPERADOR
	TOKEN_CADENA
	TOKEN_COMENTARIO
	TOKEN_DESCONOCIDO
	TOKEN_EOF
)

// Token representa un token identificado
type Token struct {
	Tipo     TipoToken
	Valor    string
	Linea    int
	Column   int
	Lenguaje string // PHP, Java, Común, etc.
}

// AnalizadorLexico es el analizador léxico principal
type AnalizadorLexico struct {
	codigo             string
	posicion           int
	linea              int
	columna            int
	palabrasReservadas map[string]bool
	lenguajePalabra    map[string]string // Mapa palabra -> lenguaje
}

// NuevoAnalizadorLexico crea una nueva instancia del analizador
func NuevoAnalizadorLexico(codigo string) *AnalizadorLexico {
	palabras := map[string]bool{
		// PHP específico
		"echo": true, "print": true, "namespace": true,
		"use": true, "trait": true, "yield": true,
		"clone": true, "instanceof": true,
		"require": true, "require_once": true, "include": true, "include_once": true,
		"elseif": true, "endif": true, "endwhile": true,
		"endfor": true, "foreach": true, "endforeach": true,
		"callable": true, "iterable": true,
		"global": true, "unset": true, "isset": true,
		"empty": true, "list": true,
		// Java específico
		"void": true, "import": true, "package": true,
		"synchronized": true, "volatile": true, "transient": true,
		"extends": true, "implements": true,
		// Común a ambos
		"function": true, "class": true,
		"public": true, "private": true, "protected": true,
		"static": true, "const": true,
		"abstract": true, "final": true, "interface": true,
		"return": true, "new": true,
		// Estructuras de control (comunes)
		"if": true, "else": true,
		"while": true, "do": true, "for": true,
		"switch": true, "case": true, "default": true, "break": true,
		"continue": true, "goto": true,
		// Tipos de datos (comunes)
		"int": true, "float": true, "string": true, "bool": true,
		"array": true, "object": true,
		"null": true, "true": true, "false": true,
		// Manejo de errores (comunes)
		"try": true, "catch": true, "finally": true, "throw": true,
		"var": true,
	}

	// Clasificación por lenguaje
	lenguaje := map[string]string{
		// PHP específico
		"echo": "PHP", "print": "PHP", "namespace": "PHP",
		"use": "PHP", "trait": "PHP", "yield": "PHP",
		"clone": "PHP", "instanceof": "PHP",
		"require": "PHP", "require_once": "PHP", "include": "PHP", "include_once": "PHP",
		"elseif": "PHP", "endif": "PHP", "endwhile": "PHP",
		"endfor": "PHP", "foreach": "PHP", "endforeach": "PHP",
		"callable": "PHP", "iterable": "PHP",
		"global": "PHP", "unset": "PHP", "isset": "PHP",
		"empty": "PHP", "list": "PHP",
		// Java específico
		"void": "Java", "import": "Java", "package": "Java",
		"synchronized": "Java", "volatile": "Java", "transient": "Java",
		"extends": "Java", "implements": "Java",
		// Común
		"if": "Común", "else": "Común", "while": "Común", "do": "Común", "for": "Común",
		"switch": "Común", "case": "Común", "default": "Común", "break": "Común",
		"continue": "Común", "return": "Común",
		"try": "Común", "catch": "Común", "finally": "Común", "throw": "Común",
		"int": "Común", "float": "Común", "string": "Común", "bool": "Común",
		"null": "Común", "true": "Común", "false": "Común",
		"function": "Común", "class": "Común",
		"public": "Común", "private": "Común", "protected": "Común",
		"static": "Común", "const": "Común", "abstract": "Común",
		"final": "Común", "interface": "Común", "new": "Común",
		"array": "Común", "object": "Común", "var": "Común",
		"goto": "Común",
	}

	return &AnalizadorLexico{
		codigo:             codigo,
		posicion:           0,
		linea:              1,
		columna:            1,
		palabrasReservadas: palabras,
		lenguajePalabra:    lenguaje,
	}
}

// caracterActual obtiene el carácter actual
func (a *AnalizadorLexico) caracterActual() rune {
	if a.posicion >= len(a.codigo) {
		return 0
	}
	return rune(a.codigo[a.posicion])
}

// avanzar avanza a la siguiente posición
func (a *AnalizadorLexico) avanzar() {
	if a.posicion < len(a.codigo) {
		if a.codigo[a.posicion] == '\n' {
			a.linea++
			a.columna = 1
		} else {
			a.columna++
		}
		a.posicion++
	}
}

// saltarEspacios salta espacios en blanco y tabulaciones
func (a *AnalizadorLexico) saltarEspacios() {
	for a.caracterActual() == ' ' || a.caracterActual() == '\t' ||
		a.caracterActual() == '\n' || a.caracterActual() == '\r' {
		a.avanzar()
	}
}

// leerIdentificadorOPalabraReservada lee un identificador o palabra reservada
func (a *AnalizadorLexico) leerIdentificadorOPalabraReservada() Token {
	inicio := a.posicion
	lineaInicio := a.linea
	columnaInicio := a.columna

	// Leer mientras sea letra, dígito o guión bajo
	for unicode.IsLetter(a.caracterActual()) || unicode.IsDigit(a.caracterActual()) ||
		a.caracterActual() == '_' || a.caracterActual() == '$' {
		a.avanzar()
	}

	valor := a.codigo[inicio:a.posicion]
	valorLower := strings.ToLower(valor)

	// Verificar si es palabra reservada
	if a.palabrasReservadas[valorLower] {
		lenguaje := a.lenguajePalabra[valorLower]
		if lenguaje == "" {
			lenguaje = "Desconocido"
		}
		return Token{
			Tipo:     TOKEN_PALABRA_RESERVADA,
			Valor:    valor,
			Linea:    lineaInicio,
			Column:   columnaInicio,
			Lenguaje: lenguaje,
		}
	}

	return Token{
		Tipo:     TOKEN_IDENTIFICADOR,
		Valor:    valor,
		Linea:    lineaInicio,
		Column:   columnaInicio,
		Lenguaje: "",
	}
}

// leerNumero lee un número
func (a *AnalizadorLexico) leerNumero() Token {
	inicio := a.posicion
	lineaInicio := a.linea
	columnaInicio := a.columna

	for unicode.IsDigit(a.caracterActual()) || a.caracterActual() == '.' {
		a.avanzar()
	}

	return Token{
		Tipo:     TOKEN_NUMERO,
		Valor:    a.codigo[inicio:a.posicion],
		Linea:    lineaInicio,
		Column:   columnaInicio,
		Lenguaje: "",
	}
}

// leerCadena lee una cadena entre comillas
func (a *AnalizadorLexico) leerCadena(comilla rune) Token {
	inicio := a.posicion
	lineaInicio := a.linea
	columnaInicio := a.columna

	a.avanzar() // Saltar comilla inicial

	for a.caracterActual() != comilla && a.caracterActual() != 0 {
		if a.caracterActual() == '\\' {
			a.avanzar() // Saltar carácter de escape
		}
		a.avanzar()
	}

	if a.caracterActual() == comilla {
		a.avanzar() // Saltar comilla final
	}

	return Token{
		Tipo:     TOKEN_CADENA,
		Valor:    a.codigo[inicio:a.posicion],
		Linea:    lineaInicio,
		Column:   columnaInicio,
		Lenguaje: "",
	}
}

// leerComentario lee un comentario
func (a *AnalizadorLexico) leerComentario() Token {
	inicio := a.posicion
	lineaInicio := a.linea
	columnaInicio := a.columna

	// Comentario de línea //
	if a.caracterActual() == '/' && a.posicion+1 < len(a.codigo) &&
		rune(a.codigo[a.posicion+1]) == '/' {
		for a.caracterActual() != '\n' && a.caracterActual() != 0 {
			a.avanzar()
		}
	}

	// Comentario de bloque /* */
	if a.caracterActual() == '/' && a.posicion+1 < len(a.codigo) &&
		rune(a.codigo[a.posicion+1]) == '*' {
		a.avanzar() // /
		a.avanzar() // *
		for {
			if a.caracterActual() == 0 {
				break
			}
			if a.caracterActual() == '*' && a.posicion+1 < len(a.codigo) &&
				rune(a.codigo[a.posicion+1]) == '/' {
				a.avanzar() // *
				a.avanzar() // /
				break
			}
			a.avanzar()
		}
	}

	// Comentario PHP #
	if a.caracterActual() == '#' {
		for a.caracterActual() != '\n' && a.caracterActual() != 0 {
			a.avanzar()
		}
	}

	return Token{
		Tipo:     TOKEN_COMENTARIO,
		Valor:    a.codigo[inicio:a.posicion],
		Linea:    lineaInicio,
		Column:   columnaInicio,
		Lenguaje: "",
	}
}

// SiguienteToken obtiene el siguiente token
func (a *AnalizadorLexico) SiguienteToken() Token {
	a.saltarEspacios()

	if a.caracterActual() == 0 {
		return Token{Tipo: TOKEN_EOF, Valor: "", Linea: a.linea, Column: a.columna, Lenguaje: ""}
	}

	lineaActual := a.linea
	columnaActual := a.columna
	c := a.caracterActual()

	// Comentarios
	if c == '/' || c == '#' {
		siguiente := rune(0)
		if a.posicion+1 < len(a.codigo) {
			siguiente = rune(a.codigo[a.posicion+1])
		}
		if c == '/' && (siguiente == '/' || siguiente == '*') {
			return a.leerComentario()
		}
		if c == '#' {
			return a.leerComentario()
		}
	}

	// Cadenas
	if c == '"' || c == '\'' {
		return a.leerCadena(c)
	}

	// Números
	if unicode.IsDigit(c) {
		return a.leerNumero()
	}

	// Identificadores y palabras reservadas
	if unicode.IsLetter(c) || c == '_' || c == '$' {
		return a.leerIdentificadorOPalabraReservada()
	}

	// Paréntesis de apertura
	if c == '(' {
		a.avanzar()
		return Token{
			Tipo:     TOKEN_PARENTESIS_APERTURA,
			Valor:    "(",
			Linea:    lineaActual,
			Column:   columnaActual,
			Lenguaje: "",
		}
	}

	// Paréntesis de cierre
	if c == ')' {
		a.avanzar()
		return Token{
			Tipo:     TOKEN_PARENTESIS_CIERRE,
			Valor:    ")",
			Linea:    lineaActual,
			Column:   columnaActual,
			Lenguaje: "",
		}
	}

	// Llaves
	if c == '{' {
		a.avanzar()
		return Token{
			Tipo:     TOKEN_LLAVE_APERTURA,
			Valor:    "{",
			Linea:    lineaActual,
			Column:   columnaActual,
			Lenguaje: "",
		}
	}

	if c == '}' {
		a.avanzar()
		return Token{
			Tipo:     TOKEN_LLAVE_CIERRE,
			Valor:    "}",
			Linea:    lineaActual,
			Column:   columnaActual,
			Lenguaje: "",
		}
	}

	// Punto y coma
	if c == ';' {
		a.avanzar()
		return Token{
			Tipo:     TOKEN_PUNTO_COMA,
			Valor:    ";",
			Linea:    lineaActual,
			Column:   columnaActual,
			Lenguaje: "",
		}
	}

	// Operadores
	if c == '+' || c == '-' || c == '*' || c == '/' || c == '=' ||
		c == '<' || c == '>' || c == '!' || c == '&' || c == '|' {
		inicio := a.posicion
		a.avanzar()
		// Verificar operadores de dos caracteres
		if a.caracterActual() == '=' || a.caracterActual() == c {
			a.avanzar()
		}
		return Token{
			Tipo:     TOKEN_OPERADOR,
			Valor:    a.codigo[inicio:a.posicion],
			Linea:    lineaActual,
			Column:   columnaActual,
			Lenguaje: "",
		}
	}

	// Token desconocido
	a.avanzar()
	return Token{
		Tipo:     TOKEN_DESCONOCIDO,
		Valor:    string(c),
		Linea:    lineaActual,
		Column:   columnaActual,
		Lenguaje: "",
	}
}

// Analizar analiza todo el código y devuelve todos los tokens
func (a *AnalizadorLexico) Analizar() []Token {
	tokens := []Token{}
	for {
		token := a.SiguienteToken()
		tokens = append(tokens, token)
		if token.Tipo == TOKEN_EOF {
			break
		}
	}
	return tokens
}

// ObtenerNombreTipo devuelve el nombre del tipo de token
func ObtenerNombreTipo(tipo TipoToken) string {
	nombres := map[TipoToken]string{
		TOKEN_PALABRA_RESERVADA:   "Palabra Reservada",
		TOKEN_IDENTIFICADOR:       "Identificador",
		TOKEN_NUMERO:              "Número",
		TOKEN_PARENTESIS_APERTURA: "Paréntesis de Apertura",
		TOKEN_PARENTESIS_CIERRE:   "Paréntesis de Cierre",
		TOKEN_LLAVE_APERTURA:      "Llave de Apertura",
		TOKEN_LLAVE_CIERRE:        "Llave de Cierre",
		TOKEN_PUNTO_COMA:          "Punto y Coma",
		TOKEN_OPERADOR:            "Operador",
		TOKEN_CADENA:              "Cadena",
		TOKEN_COMENTARIO:          "Comentario",
		TOKEN_DESCONOCIDO:         "Desconocido",
		TOKEN_EOF:                 "Fin de Archivo",
	}
	return nombres[tipo]
}

// ImprimirTokens imprime los tokens de forma legible
func ImprimirTokens(tokens []Token) {
	fmt.Println("\n=== ANÁLISIS LÉXICO ===")
	fmt.Println("Total de tokens encontrados:", len(tokens)-1) // -1 por EOF
	fmt.Println("\nLista de Tokens:")
	fmt.Println("---------------------------------------------------------------")
	fmt.Printf("%-5s %-10s %-25s %-20s\n", "Línea", "Columna", "Tipo", "Valor")
	fmt.Println("---------------------------------------------------------------")

	for _, token := range tokens {
		if token.Tipo == TOKEN_EOF {
			continue
		}
		valor := token.Valor
		if len(valor) > 18 {
			valor = valor[:15] + "..."
		}
		fmt.Printf("%-5d %-10d %-25s %-20s\n",
			token.Linea,
			token.Column,
			ObtenerNombreTipo(token.Tipo),
			valor)
	}
	fmt.Println("---------------------------------------------------------------")
}

// ContarPorTipo cuenta los tokens por tipo
func ContarPorTipo(tokens []Token) map[string]int {
	contador := make(map[string]int)
	for _, token := range tokens {
		if token.Tipo != TOKEN_EOF {
			nombre := ObtenerNombreTipo(token.Tipo)
			contador[nombre]++
		}
	}
	return contador
}
