# Proyecto de Compiladores - Analizador Léxico

## Descripción

Este proyecto implementa un **Analizador Léxico** completo usando Go y el framework Revel. El analizador es capaz de identificar tokens en código PHP, Java y otros lenguajes, clasificándolos por tipo y lenguaje de origen.

## 📚 Documentación

### Guía Técnica Completa en LaTeX

Se incluye una **guía técnica profesional de 25+ páginas** que documenta:
- Arquitectura del sistema (MVC)
- Algoritmos de análisis léxico
- Estructuras de datos
- Ejemplos de uso detallados
- Casos de prueba

**📖 Ver:** [`docs/GUIA_ANALIZADOR_LEXICO.tex`](docs/GUIA_ANALIZADOR_LEXICO.tex)

**🔧 Compilar PDF:**
```powershell
.\compilar_guia.ps1
```

## Características

- ✅ Identifica **palabras reservadas** con clasificación por lenguaje (PHP, Java, Común)
- ✅ Reconoce **paréntesis de apertura** `(` y **paréntesis de cierre** `)`
- ✅ Identifica **llaves** `{   }`
- ✅ Detecta **identificadores** (variables, funciones)
- ✅ Procesa **números** (enteros y decimales)
- ✅ Maneja **operadores** (+, -, *, /, =, ==, !=, <, >, etc.)
- ✅ Identifica **cadenas** de texto ("texto" o 'texto')
- ✅ Procesa **comentarios** (//, /* */, #)
- ✅ Interfaz web moderna con CSS personalizado, iconos Bootstrap
- ✅ Paleta de colores: Azul, Blanco y Negro
- ✅ Resultados con tabla detallada (línea, columna, tipo, lenguaje, valor)

## Requisitos

- Go 1.20.9 o superior
- Revel CLI instalado
- Navegador web

## Instalación

```bash
# Instalar Revel CLI
go install github.com/revel/cmd/revel@latest

# Navegar al directorio del proyecto
cd /ruta/al/proyecto/Examen

# Instalar dependencias
go mod tidy
go mod download
```

## Ejecutar el Proyecto

```bash
# Habilitar módulos Go
$env:GO111MODULE="on"

# Levantar servidor
revel run .
```

Abre tu navegador en: **http://localhost:9000**

## Uso del Analizador Léxico

1. Accede a **http://localhost:9000/lexer**
2. Ingresa código PHP, Java u otro lenguaje en el área de texto
3. Haz clic en "Analizar Código"
4. Revisa los resultados:
   - Resumen estadístico de tokens
   - Código analizado
   - Lista detallada de todos los tokens

## Ejemplos de Código

### Ejemplo PHP

```php
<?php
function suma($a, $b) {
    return $a + $b;
}

$resultado = suma(5, 10);
echo $resultado;
?>
```

### Ejemplo Java

```java
for (int i = 0; i < 10; i++) {
    System.out.println(i);
}
```

## Tokens Identificados

| Tipo | Descripción | Ejemplo |
|------|-------------|---------|
| Palabra Reservada | Palabras clave del lenguaje | `if`, `while`, `for`, `do`, `else`, `echo` |
| Identificador | Variables/funciones | `$usuario`, `miVariable` |
| Número | Valores numéricos | `123`, `45.67` |
| Paréntesis ( | Apertura de paréntesis | `(` |
| Paréntesis ) | Cierre de paréntesis | `)` |
| Llaves | Bloques de código | `{` `}` |
| Operador | Operaciones | `+`, `-`, `*`, `/`, `=`, `==`, `!=` |
| Cadena | Texto | `"hola"`, `'mundo'` |
| Comentario | Anotaciones | `//`, `/* */`, `#` |

## Clasificación de Palabras Reservadas por Lenguaje

### 🔵 Palabras Reservadas PHP
`echo`, `print`, `foreach`, `elseif`, `namespace`, `trait`, `yield`, `clone`, `instanceof`, `require`, `include`, `callable`, `iterable`, `global`, `unset`, `isset`, `empty`, `list`

### 🟠 Palabras Reservadas Java
`void`, `import`, `package`, `synchronized`, `volatile`, `transient`, `extends`, `implements`

### ⚪ Palabras Reservadas Comunes
`if`, `else`, `while`, `for`, `do`, `switch`, `case`, `default`, `break`, `continue`, `return`, `try`, `catch`, `finally`, `throw`, `int`, `float`, `string`, `bool`, `null`, `true`, `false`, `function`, `class`, `public`, `private`, `protected`, `static`, `const`, `abstract`, `final`, `interface`, `new`, `array`, `object`, `var`, `goto`

## Ejemplo de Análisis Completo

**Código de entrada:**
```php
<?php
if ($edad >= 18) {
    echo "Mayor de edad";
} else {
    echo "Menor de edad";
}

for ($i = 0; $i < 10; $i++) {
    echo $i;
}

while ($contador < 100) {
    do {
        $contador++;
    } while ($contador < 50);
}
?>
```

**Resultados del análisis:**
- **Palabras reservadas identificadas:**
  - `if` (Común)
  - `else` (Común)
  - `echo` (PHP) - aparece 3 veces
  - `for` (Común)
  - `while` (Común)
  - `do` (Común)

- **Paréntesis:**
  - Paréntesis de apertura `(` - 7 veces
  - Paréntesis de cierre `)` - 7 veces

- **Total de tokens:** ~45 tokens identificados

## Estructura del Proyecto

```
Examen/
├── app/
│   ├── controllers/
│   │   ├── app.go
│   │   ├── Auth/
│   │   │   └── Auth.go
│   │   └── Lexer/
│   │       └── Lexer.go
│   ├── models/
│   │   └── Lexer.go          # Analizador léxico
│   ├── views/
│   │   ├── Auth/
│   │   │   └── Login.html
│   │   └── Lexer/
│   │       ├── Index.html     # Formulario
│   │       └── Analizar.html  # Resultados
│   └── init.go
├── conf/
│   ├── app.conf
│   └── routes                 # Definición de rutas
├── ejemplos/
│   ├── ejemplo_php.php
│   └── ejemplo_java.java
├── public/                    # CSS, JS, imágenes
├── go.mod
└── README.md
```

## Rutas Disponibles

- `/` - Página principal
- `/login` - Sistema de login
- `/lexer` - Analizador léxico (formulario)
- `/lexer/analizar` - Procesar código y mostrar resultados

## Palabras Reservadas Reconocidas

### PHP
echo, print, function, class, if, else, while, for, foreach, do, switch, case, return, try, catch, throw, namespace, use, public, private, protected, static, const, abstract, final, interface, trait, new, instanceof, require, include, int, float, string, bool, array, object, null, true, false

### Java
import, package, void, synchronized, volatile, transient

### Comunes
if, else, while, for, do, break, continue, return, switch, case, default

## Credenciales de Prueba (Login)

- **Usuario:** admin
- **Contraseña:** admin

## Documentación Adicional

### 📘 Guía Técnica Completa en LaTeX

Consulta [`docs/GUIA_ANALIZADOR_LEXICO.tex`](docs/GUIA_ANALIZADOR_LEXICO.tex) para documentación técnica profesional (25+ páginas) con:
- Arquitectura detallada del sistema (MVC)
- Algoritmos de análisis léxico explicados
- Estructuras de datos completas
- Diagramas TikZ de arquitectura
- Ejemplos de uso con resultados
- Código fuente comentado
- Casos de prueba
- Clasificación completa de palabras reservadas por lenguaje
- Referencias bibliográficas

**Compilar la guía a PDF:**
```powershell
.\compilar_guia.ps1
```

O manualmente:
```bash
cd docs
pdflatex GUIA_ANALIZADOR_LEXICO.tex
pdflatex GUIA_ANALIZADOR_LEXICO.tex
pdflatex GUIA_ANALIZADOR_LEXICO.tex
```

### 📖 Otras Guías

- **INSTRUCCIONES_USO.md:** Guía rápida de uso del analizador
- **docs/README_GUIA.md:** Información sobre la documentación LaTeX
- **GUIA_INSTALACION.tex:** Guía de instalación original del proyecto

## Problemas Comunes

### Puerto 9000 ocupado

```powershell
Get-Process -Id (Get-NetTCPConnection -LocalPort 9000 `
    -ErrorAction SilentlyContinue).OwningProcess `
    -ErrorAction SilentlyContinue | Stop-Process -Force
```

### Error de compilación

```bash
go mod tidy
go mod download
```

## Autor

Juan Diego Sarabia Cadenas

## Fecha

Febrero 2026

## Licencia

Proyecto académico - Curso de Compiladores
