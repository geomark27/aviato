package main

import (
	"fmt"
	"strconv"
	"strings"
)

// CompressRLE implementa Run-Length Encoding (RLE)
// Transforma secuencias de caracteres idénticos en: contador + carácter
// Ejemplo: "AAAA" -> "4A", "ABBB" -> "1A3B"
func CompressRLE(input string) string {
	if len(input) == 0 {
		return ""
	}

	var sb strings.Builder
	count := 1

	for i := 1; i <= len(input); i++ {
		// Si el carácter actual es igual al anterior, aumentamos el contador
		if i < len(input) && input[i] == input[i-1] {
			count++
		} else {
			// Si cambia el carácter o llegamos al final, escribimos el resultado
			sb.WriteString(strconv.Itoa(count))
			sb.WriteByte(input[i-1])
			count = 1
		}
	}

	return sb.String()
}

// DecompressRLE invierte el proceso de compresión RLE
// Ejemplo: "4A3B" -> "AAABBB"
func DecompressRLE(input string) (string, error) {
	if len(input) == 0 {
		return "", nil
	}

	var sb strings.Builder
	var numStr strings.Builder

	for i := 0; i < len(input); i++ {
		ch := input[i]

		// Si es un dígito, acumularlo
		if ch >= '0' && ch <= '9' {
			numStr.WriteByte(ch)
		} else {
			// Si es letra, leer el contador
			count := 1
			if numStr.Len() > 0 {
				var err error
				count, err = strconv.Atoi(numStr.String())
				if err != nil {
					return "", fmt.Errorf("error al parsear contador: %v", err)
				}
				numStr.Reset()
			}

			// Escribir el carácter 'count' veces
			for j := 0; j < count; j++ {
				sb.WriteByte(ch)
			}
		}
	}

	return sb.String(), nil
}

// GetRLEInfo retorna información sobre el algoritmo RLE
func GetRLEInfo() map[string]string {
	return map[string]string{
		"name":        "Run-Length Encoding (RLE)",
		"description": "Comprime caracteres consecutivos idénticos en contador + carácter",
		"best_for":    "Datos con muchos caracteres repetidos consecutivamente",
		"worst_for":   "Datos sin patrones repetitivos",
		"complexity":  "O(n) tiempo, O(n) espacio",
		"example":     "AAABBB -> 3A3B",
	}
}
