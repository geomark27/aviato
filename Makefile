.PHONY: help info demo compress-rle compress-lz77 compare decompress-rle decompress-lz77 build clean run-test push pull status sync

# Variables
BINARY_NAME=rle
GO_CMD=go
GO_RUN=$(GO_CMD) run .
TEST_FILE=datos.txt
BRANCH := $(shell git branch --show-current)

help:
	@echo "╔══════════════════════════════════════════════════════════════╗"
	@echo "║         COMANDOS DISPONIBLES - COMPRESOR RLE/LZ77            ║"
	@echo "╚══════════════════════════════════════════════════════════════╝"
	@echo ""
	@echo "📖 INFORMACIÓN Y DEMOSTRACIÓN:"
	@echo "  make info          → Ver información detallada de algoritmos"
	@echo "  make demo          → Ejecutar demostración comparativa RLE vs LZ77"
	@echo ""
	@echo "🔨 COMPRESIÓN:"
	@echo "  make compress-rle  → Comprimir con RLE (entrada.txt → entrada.rle)"
	@echo "  make compress-lz77 → Comprimir con LZ77 (entrada.txt → entrada.lz77)"
	@echo ""
	@echo "🔄 DESCOMPRESIÓN:"
	@echo "  make decompress-rle   → Descomprimir RLE (archivo.rle)"
	@echo "  make decompress-lz77  → Descomprimir LZ77 (archivo.lz77)"
	@echo ""
	@echo "📊 COMPARACIÓN:"
	@echo "  make compare       → Comparar ambos métodos con entrada.txt"
	@echo ""
	@echo "🛠️  UTILIDAD:"
	@echo "  make build         → Compilar el proyecto"
	@echo "  make clean         → Limpiar archivos generados"
	@echo "  make run-test      → Ejecutar demo con datos.txt"
	@echo ""
	@echo "📦 GIT (rama actual: $(BRANCH)):"
	@echo "  make push m='mensaje' → Add + Commit + Push a $(BRANCH)"
	@echo "  make pull             → Pull desde origin/$(BRANCH)"
	@echo "  make status           → Ver estado de git"
	@echo "  make sync m='mensaje' → Pull + Push (sincronizar)"
	@echo ""

# INFORMACIÓN Y DEMOSTRACIÓN
info:
	@echo "📖 Mostrando información de algoritmos disponibles..."
	@$(GO_RUN) -info

demo:
	@echo "📊 Ejecutando demostración comparativa RLE vs LZ77..."
	@$(GO_RUN) -demo

# COMPRESIÓN RLE
compress-rle:
	@if [ ! -f "$(TEST_FILE)" ]; then \
		echo "❌ Error: Archivo '$(TEST_FILE)' no encontrado"; \
		exit 1; \
	fi
	@echo "🔨 Comprimiendo con RLE..."
	@$(GO_RUN) -c -i $(TEST_FILE)

# COMPRESIÓN LZ77
compress-lz77:
	@if [ ! -f "$(TEST_FILE)" ]; then \
		echo "❌ Error: Archivo '$(TEST_FILE)' no encontrado"; \
		exit 1; \
	fi
	@echo "🔨 Comprimiendo con LZ77..."
	@$(GO_RUN) -c -i $(TEST_FILE) -m lz77

# DESCOMPRESIÓN RLE
decompress-rle:
	@if [ ! -f "entrada.rle" ]; then \
		echo "❌ Error: Archivo 'entrada.rle' no encontrado"; \
		echo "   Primero crea el archivo con: make compress-rle"; \
		exit 1; \
	fi
	@echo "🔄 Descomprimiendo RLE..."
	@$(GO_RUN) -d -i entrada.rle -m rle

# DESCOMPRESIÓN LZ77
decompress-lz77:
	@if [ ! -f "entrada.lz77" ]; then \
		echo "❌ Error: Archivo 'entrada.lz77' no encontrado"; \
		echo "   Primero crea el archivo con: make compress-lz77"; \
		exit 1; \
	fi
	@echo "🔄 Descomprimiendo LZ77..."
	@$(GO_RUN) -d -i entrada.lz77 -m lz77

# COMPARACIÓN
compare:
	@if [ ! -f "$(TEST_FILE)" ]; then \
		echo "❌ Error: Archivo '$(TEST_FILE)' no encontrado"; \
		exit 1; \
	fi
	@echo "📊 Comparando métodos RLE vs LZ77..."
	@$(GO_RUN) -compare -i $(TEST_FILE)

# UTILIDAD
build:
	@echo "🔨 Compilando proyecto..."
	@$(GO_CMD) build -o $(BINARY_NAME) .
	@echo "✅ Compilación completada: ./$(BINARY_NAME)"

clean:
	@echo "🧹 Limpiando archivos generados..."
	@rm -f $(BINARY_NAME) entrada.rle entrada.lz77 datos.rle datos.lz77 *.decompressed
	@echo "✅ Limpieza completada"

run-test: demo compare compress-rle compress-lz77
	@echo "✅ Pruebas completadas"

# ============================================
# COMANDOS GIT
# ============================================

# Push rápido: make push m="tu mensaje"
push:
	@if [ -z "$(m)" ]; then \
		echo "❌ Error: Debes proporcionar un mensaje"; \
		echo "   Uso: make push m='tu mensaje de commit'"; \
		exit 1; \
	fi
	@echo "📦 Agregando archivos..."
	@git add .
	@echo "✍️  Commiteando: $(m)"
	@git commit -m "$(m)"
	@echo "🚀 Pusheando a origin/$(BRANCH)..."
	@git push origin $(BRANCH)
	@echo "✅ Push completado exitosamente!"

# Pull desde origin
pull:
	@echo "⬇️  Pulling desde origin/$(BRANCH)..."
	@git fetch origin
	@git pull origin $(BRANCH)
	@echo "✅ Pull completado!"

# Ver estado de git
status:
	@echo "📊 Estado de Git (rama: $(BRANCH)):"
	@echo ""
	@git status

# Sincronizar (pull + push)
sync:
	@if [ -z "$(m)" ]; then \
		echo "❌ Error: Debes proporcionar un mensaje"; \
		echo "   Uso: make sync m='tu mensaje de commit'"; \
		exit 1; \
	fi
	@echo "⬇️  Pulling cambios..."
	@git pull origin $(BRANCH)
	@echo "📦 Agregando archivos..."
	@git add .
	@echo "✍️  Commiteando: $(m)"
	@git commit -m "$(m)"
	@echo "🚀 Pusheando a origin/$(BRANCH)..."
	@git push origin $(BRANCH)
	@echo "✅ Sincronización completada!"

# Por defecto, mostrar ayuda
.DEFAULT_GOAL := help
