package main

import (
	"fmt"
	"io/ioutil"
	"strings"
	"time"
)

// ProcessFile procesa un archivo aplicando compresión o descompresión
func ProcessFile(inputPath, outputPath string, compress bool, method string) error {
	// Leer archivo
	data, err := ioutil.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("error al leer archivo: %v", err)
	}

	input := string(data)
	var result string

	// Procesar según el método elegido
	if compress {
		switch method {
		case "rle":
			result = CompressRLE(input)
		case "lz77":
			result = CompressLZ77(input)
		default:
			return fmt.Errorf("método desconocido: %s", method)
		}
	} else {
		switch method {
		case "rle":
			var err error
			result, err = DecompressRLE(input)
			if err != nil {
				return err
			}
		case "lz77":
			var err error
			result, err = DecompressLZ77(input)
			if err != nil {
				return err
			}
		default:
			return fmt.Errorf("método desconocido: %s", method)
		}
	}

	// Guardar resultado
	err = ioutil.WriteFile(outputPath, []byte(result), 0644)
	if err != nil {
		return fmt.Errorf("error al escribir archivo: %v", err)
	}

	return nil
}

// PrintStats muestra estadísticas formateadas de compresión/descompresión
func PrintStats(original, result string, compress bool, method string, duration time.Duration) {
	originalSize := len(original)
	resultSize := len(result)

	fmt.Println("\n" + strings.Repeat("=", 65))
	methodName := strings.ToUpper(method)
	if compress {
		fmt.Printf("  COMPRESIÓN %s\n", methodName)
	} else {
		fmt.Printf("  DESCOMPRESIÓN %s\n", methodName)
	}
	fmt.Println(strings.Repeat("=", 65))

	fmt.Printf("  Tamaño original:   %d bytes\n", originalSize)
	fmt.Printf("  Tamaño resultado:  %d bytes\n", resultSize)

	if compress {
		ratio := float64(resultSize) / float64(originalSize) * 100
		saved := originalSize - resultSize
		fmt.Printf("  Ratio:             %.2f%%\n", ratio)
		if saved > 0 {
			fmt.Printf("  Bytes ahorrados:   %d (%.2f%% de mejora)\n", saved, float64(saved)/float64(originalSize)*100)
		} else {
			increase := resultSize - originalSize
			fmt.Printf("  ⚠️  Tamaño aumentó: %d bytes (%.2f%% más)\n", increase, float64(increase)/float64(originalSize)*100)
		}
	}

	fmt.Printf("  Tiempo:            %.3f ms\n", duration.Seconds()*1000)
	fmt.Println(strings.Repeat("=", 65))
}

// PrintMethodInfo muestra información detallada sobre un método
func PrintMethodInfo(method string) {
	var info map[string]string

	switch method {
	case "rle":
		info = GetRLEInfo()
	case "lz77":
		info = GetLZ77Info()
	default:
		return
	}

	fmt.Println("\n" + strings.Repeat("─", 65))
	fmt.Printf("  📘 %s\n", info["name"])
	fmt.Println(strings.Repeat("─", 65))
	fmt.Printf("  Descripción:  %s\n", info["description"])
	fmt.Printf("  Ideal para:   %s\n", info["best_for"])
	fmt.Printf("  Evitar en:    %s\n", info["worst_for"])
	fmt.Printf("  Complejidad:  %s\n", info["complexity"])
	fmt.Printf("  Ejemplo:      %s\n", info["example"])
	fmt.Println(strings.Repeat("─", 65))
}
