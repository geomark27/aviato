package main

import (
	"fmt"
	"strconv"
	"strings"
)

// FindBestMatch busca la coincidencia más larga en el historial (ventana deslizante)
// Implementa la búsqueda en el Search Buffer (historial) del algoritmo LZ77
func FindBestMatch(history, future string, maxLen int) (distance, length int) {
	bestDist, bestLen := 0, 0

	// Limitar búsqueda a no más de maxLen caracteres del future
	searchLen := maxLen
	if searchLen > len(future) {
		searchLen = len(future)
	}

	// Intentamos encontrar prefijos del 'future' dentro del 'history'
	// Buscamos la coincidencia más larga posible
	for i := 1; i <= searchLen; i++ {
		target := future[:i]
		idx := strings.LastIndex(history, target)

		if idx != -1 {
			bestDist = len(history) - idx
			bestLen = i
		} else {
			break // Ya no hay coincidencias más largas
		}
	}
	return bestDist, bestLen
}

// CompressLZ77 implementa Lempel-Ziv 77 (LZ77)
// Busca secuencias en una ventana deslizante y las reemplaza por referencias
// Formato: [Distance:Length:NextChar] donde:
//   - Distance: cuántos caracteres atrás está la coincidencia
//   - Length: cuántos caracteres se repiten
//   - NextChar: el siguiente carácter después de la coincidencia
func CompressLZ77(input string) string {
	if len(input) == 0 {
		return ""
	}

	const (
		maxWindowSize = 32768 // 32KB - tamaño máximo de la ventana histórica
		maxMatchLen   = 258   // Longitud máxima de una coincidencia
	)

	var sb strings.Builder
	pos := 0

	for pos < len(input) {
		// Definir el buffer de historial (Search Buffer)
		startHist := 0
		if pos > maxWindowSize {
			startHist = pos - maxWindowSize
		}
		history := input[startHist:pos]

		// Buscar la mejor coincidencia en el futuro (Look-ahead Buffer)
		future := input[pos:]
		distance, length := FindBestMatch(history, future, maxMatchLen)

		// Si encontramos una coincidencia significativa (al menos 3 caracteres)
		if length >= 3 {
			// Escribir: [D:L:C] donde D=distance, L=length, C=next character
			nextChar := byte(0)
			if pos+length < len(input) {
				nextChar = input[pos+length]
			}
			sb.WriteString(fmt.Sprintf("[%d:%d:%c]", distance, length, nextChar))
			pos += length
		} else {
			// No hay buena coincidencia, escribir el carácter literal
			ch := input[pos]
			// Escapar caracteres especiales para evitar conflictos con referencias
			if ch == '[' || ch == ']' || ch == ':' {
				sb.WriteString(fmt.Sprintf("\\%c", ch))
			} else {
				sb.WriteByte(ch)
			}
			pos++
		}
	}

	return sb.String()
}

// DecompressLZ77 descomprime datos codificados con LZ77
// Interpreta las referencias [D:L:C] y copia datos del historial
func DecompressLZ77(input string) (string, error) {
	if len(input) == 0 {
		return "", nil
	}

	var sb strings.Builder
	i := 0

	for i < len(input) {
		if input[i] == '[' {
			// Encontramos una referencia [D:L:C]
			j := i + 1
			for j < len(input) && input[j] != ']' {
				j++
			}

			if j >= len(input) {
				return "", fmt.Errorf("referencia malformada en posición %d", i)
			}

			// Parsear [D:L:C]
			refStr := input[i+1 : j]
			parts := strings.Split(refStr, ":")

			if len(parts) < 2 {
				return "", fmt.Errorf("formato de referencia inválido: %s", refStr)
			}

			distance, err1 := strconv.Atoi(parts[0])
			length, err2 := strconv.Atoi(parts[1])

			if err1 != nil || err2 != nil {
				return "", fmt.Errorf("error al parsear referencia: %s", refStr)
			}

			// Obtener la posición en el buffer actual
			currentPos := sb.Len()
			if distance > currentPos {
				return "", fmt.Errorf("distancia inválida: %d (pos: %d)", distance, currentPos)
			}

			// Copiar desde el historial
			startPos := currentPos - distance
			buffer := sb.String()
			for k := 0; k < length; k++ {
				sb.WriteByte(buffer[startPos+k])
			}

			i = j + 1
		} else if input[i] == '\\' && i+1 < len(input) {
			// Carácter escapado
			sb.WriteByte(input[i+1])
			i += 2
		} else {
			// Carácter literal
			sb.WriteByte(input[i])
			i++
		}
	}

	return sb.String(), nil
}

// GetLZ77Info retorna información sobre el algoritmo LZ77
func GetLZ77Info() map[string]string {
	return map[string]string{
		"name":        "Lempel-Ziv 77 (LZ77)",
		"description": "Busca secuencias repetidas en una ventana deslizante y las reemplaza por referencias",
		"best_for":    "Datos con patrones repetitivos (JSON, XML, código fuente)",
		"worst_for":   "Datos completamente aleatorios",
		"complexity":  "O(n*w) tiempo (w=tamaño ventana), O(n) espacio",
		"example":     "abacaba -> a b [4:3:$] (referencia a 'aba')",
	}
}
