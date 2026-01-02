# 🗜️ Aviato - Compresor de Archivos

Herramienta de compresión de datos en Go que implementa dos algoritmos clásicos de compresión sin pérdida: **RLE (Run-Length Encoding)** y **LZ77 (Lempel-Ziv 77)**.

## 📋 Características

- ✅ **Compresión con RLE**: Algoritmo simple y eficiente para datos repetitivos
- ✅ **Compresión con LZ77**: Algoritmo más sofisticado basado en ventanas deslizantes
- ✅ **Descompresión**: Recupera los archivos originales sin pérdida de datos
- ✅ **Modo comparativo**: Evalúa ambos métodos en los mismos datos
- ✅ **Demostración interactiva**: Incluye casos de prueba predefinidos
- ✅ **Información detallada**: Documentación integrada de cada algoritmo

## 🚀 Instalación

### Requisitos
- Go 1.16 o superior

### Compilación
```bash
make build
```

O simplemente usa:
```bash
go run .
```

## 📖 Uso

### Comandos principales

#### 📊 Ver información de algoritmos
```bash
go run . -info
```

#### 🎬 Ejecutar demostración
```bash
go run . -demo
```

#### 🔨 Comprimir archivo con RLE
```bash
go run . -c -i archivo.txt -o archivo.rle -m rle
```

#### 🔨 Comprimir archivo con LZ77
```bash
go run . -c -i archivo.txt -o archivo.lz77 -m lz77
```

#### 📂 Descomprimir archivo
```bash
go run . -d -i archivo.rle -o recuperado.txt -m rle
```

#### 📊 Comparar ambos métodos
```bash
go run . -compare -i archivo.txt
```

### Flags disponibles
| Flag | Descripción |
|------|-------------|
| `-c` | Modo compresión |
| `-d` | Modo descompresión |
| `-i <archivo>` | Archivo de entrada |
| `-o <archivo>` | Archivo de salida |
| `-m <método>` | Método: `rle` o `lz77` (default: rle) |
| `-demo` | Ejecutar demostración comparativa |
| `-compare` | Comparar todos los métodos disponibles |
| `-info` | Mostrar información detallada |

## 🔧 Comandos Make

```bash
make help          # Mostrar todos los comandos disponibles
make info          # Información sobre algoritmos
make demo          # Demostración comparativa
make compare       # Comparar métodos en archivo de prueba
make compress-rle  # Comprimir con RLE
make compress-lz77 # Comprimir con LZ77
make build         # Compilar el proyecto
make clean         # Limpiar archivos generados
```

## 🧠 Algoritmos implementados

### RLE (Run-Length Encoding)
- **Descripción**: Reemplaza secuencias de caracteres idénticos con un contador seguido del carácter
- **Ejemplo**: `"AAABBB"` → `"3A3B"`
- **Ventajas**: Simple, muy eficiente para datos altamente repetitivos
- **Desventajas**: Ineficiente para datos aleatorios (puede aumentar el tamaño)

### LZ77 (Lempel-Ziv 77)
- **Descripción**: Utiliza una ventana deslizante para buscar secuencias coincidentes en el historial y las reemplaza por referencias (distancia, longitud, siguiente carácter)
- **Ejemplo**: `"abacabadabacaba"` → Tokens con referencias a coincidencias previas
- **Ventajas**: Más eficiente en datos diversos, mejor ratio de compresión general
- **Desventajas**: Más complejo, requiere más procesamiento

## 📁 Estructura del proyecto

```
aviato/
├── main.go         # Punto de entrada y lógica principal
├── rle.go          # Implementación de RLE
├── lz77.go         # Implementación de LZ77
├── utils.go        # Funciones auxiliares
├── Makefile        # Automatización de comandos
├── go.mod          # Definición del módulo Go
├── datos.txt       # Archivo de prueba
└── README.md       # Este archivo
```

## 💡 Ejemplos de uso

### Ejemplo 1: Comprimir con RLE
```bash
go run . -c -i datos.txt -o datos.rle -m rle
```

### Ejemplo 2: Ver información de algoritmos
```bash
go run . -info
```

### Ejemplo 3: Ejecutar demostración
```bash
go run . -demo
```

### Ejemplo 4: Comparar métodos en archivo
```bash
go run . -compare -i datos.txt
```

## 📊 Resultados esperados

La herramienta muestra estadísticas de compresión incluyendo:
- Tamaño original (en bytes)
- Tamaño comprimido (en bytes)
- Ratio de compresión (porcentaje)
- Tiempo de procesamiento

## 🔍 Notas técnicas

- **Codificación**: UTF-8
- **Ventana deslizante LZ77**: Hasta 256 caracteres de historial
- **Máxima longitud de coincidencia LZ77**: 255 caracteres
- **Recuperación sin pérdidas**: Ambos algoritmos implementan descompresión exacta

## 📝 Licencia

Este proyecto es de código abierto. Úsalo libremente para fines educativos y comerciales.

## 👨‍💻 Autor

Desarrollo en Go como herramienta educativa sobre algoritmos de compresión.

---

**Última actualización**: Enero 2026
