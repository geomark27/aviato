package main

import (
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	// Flags
	compressFlag 	:= flag.Bool("c", false, "Comprimir archivo")
	decompressFlag	:= flag.Bool("d", false, "Descomprimir archivo")
	inputFile 		:= flag.String("i", "", "Archivo de entrada")
	outputFile 		:= flag.String("o", "", "Archivo de salida")
	method 			:= flag.String("m", "rle", "Método de compresión: rle, lz77 (default: rle)")
	demo 			:= flag.Bool("demo", false, "Ejecutar demostración comparativa")
	compare 		:= flag.Bool("compare", false, "Comparar todos los métodos disponibles")
	info 			:= flag.Bool("info", false, "Mostrar información sobre métodos disponibles")

	flag.Parse()

	// Modo información
	if *info {
		fmt.Println("\n╔════════════════════════════════════════════════════════════════╗")
		fmt.Println("║      ALGORITMOS DE COMPRESIÓN DISPONIBLES                       ║")
		fmt.Println("╚════════════════════════════════════════════════════════════════╝")
		PrintMethodInfo("rle")
		PrintMethodInfo("lz77")
		return
	}

	// Modo demostración
	if *demo {
		fmt.Println("\n📊 DEMOSTRACIÓN DE COMPRESIÓN - RLE vs LZ77\n")

		testCases := []string{
			"WWWWWWWWWWWWBWWWWWWWWWWWWBBBWWWWWWWWWWWWWWWWWWWWWWWWB",
			"AAAAAABBBBBCCCCCDDD",
			"ABCDEFG",
			"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
			"abacabadabacaba",
		}

		for idx, data := range testCases {
			fmt.Printf("\n--- Caso %d ---\n", idx+1)
			fmt.Printf("Original: %s (%d bytes)\n", data, len(data))

			// RLE
			start 			:= time.Now()
			compressedRLE	:= CompressRLE(data)
			durationRLE 	:= time.Since(start)
			fmt.Printf("RLE:   %s (%d bytes) - %.3fms\n", compressedRLE, len(compressedRLE), durationRLE.Seconds()*1000)

			// LZ77
			start 			= time.Now()
			compressedLZ77 	:= CompressLZ77(data)
			durationLZ77 	:= time.Since(start)
			fmt.Printf("LZ77:  %s (%d bytes) - %.3fms\n", compressedLZ77, len(compressedLZ77), durationLZ77.Seconds()*1000)

			fmt.Printf("✓ RLE ahorra: %.2f%% | LZ77 ahorra: %.2f%%\n",
				float64(len(data)-len(compressedRLE))/float64(len(data))*100,
				float64(len(data)-len(compressedLZ77))/float64(len(data))*100)
		}
		return
	}

	// Modo comparación de archivo
	if *compare {
		if *inputFile == "" {
			fmt.Println("Error: Especifica -i con el archivo para comparar")
			os.Exit(1)
		}

		data, err := ioutil.ReadFile(*inputFile)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		input := string(data)
		fmt.Println("\n📊 COMPARACIÓN DE MÉTODOS DE COMPRESIÓN\n")
		fmt.Printf("Archivo: %s\n", *inputFile)
		fmt.Printf("Tamaño original: %d bytes\n\n", len(input))

		methods := []string{"rle", "lz77"}
		for _, m := range methods {
			start := time.Now()
			var result string
			switch m {
				case "rle":
					result = CompressRLE(input)
				case "lz77":
					result = CompressLZ77(input)
			}
			duration := time.Since(start)
			PrintStats(input, result, true, m, duration)
		}
		return
	}

	// Validación
	if !*compressFlag && !*decompressFlag {
		if *inputFile == "" {
			flag.PrintDefaults()
			fmt.Println("\n╔══════════════════════════════════════════════════════════════╗")
			fmt.Println("║           EJEMPLOS DE USO                                    ║")
			fmt.Println("╚══════════════════════════════════════════════════════════════╝")
			fmt.Println("  Información:")
			fmt.Println("    go run . -info                        # Ver info de métodos")
			fmt.Println()
			fmt.Println("  Demostración:")
			fmt.Println("    go run . -demo                        # Demostración RLE vs LZ77")
			fmt.Println()
			fmt.Println("  Compresión:")
			fmt.Println("    go run . -c -i entrada.txt                  # RLE (default)")
			fmt.Println("    go run . -c -i entrada.txt -m lz77          # LZ77")
			fmt.Println("    go run . -c -i entrada.txt -o salida.cmp    # Guardar en archivo")
			fmt.Println()
			fmt.Println("  Descompresión:")
			fmt.Println("    go run . -d -i salida.cmp -m rle             # Descomprimir RLE")
			fmt.Println("    go run . -d -i salida.cmp -m lz77            # Descomprimir LZ77")
			fmt.Println()
			fmt.Println("  Comparación:")
			fmt.Println("    go run . -compare -i entrada.txt             # Comparar métodos")
			return
		}
		fmt.Println("Error: Especifica -c (comprimir) o -d (descomprimir)")
		os.Exit(1)
	}

	if *compressFlag && *decompressFlag {
		fmt.Println("Error: No puedes usar -c y -d simultáneamente")
		os.Exit(1)
	}

	if *inputFile == "" {
		fmt.Println("Error: Especifica archivo de entrada con -i")
		os.Exit(1)
	}

	// Validar método
	if *method != "rle" && *method != "lz77" {
		fmt.Printf("Error: Método desconocido '%s'. Usa 'rle' o 'lz77'\n", *method)
		os.Exit(1)
	}

	// Establecer salida por defecto
	if *outputFile == "" {
		ext := filepath.Ext(*inputFile)
		base := strings.TrimSuffix(*inputFile, ext)
		if *compressFlag {
			*outputFile = base + "." + *method
		} else {
			*outputFile = base + "_decompressed" + ext
		}
	}

	// Procesar archivo
	start := time.Now()
	err := ProcessFile(*inputFile, *outputFile, *compressFlag, *method)
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// Leer y mostrar estadísticas
	originalData, _	:= ioutil.ReadFile(*inputFile)
	resultData, _ 	:= ioutil.ReadFile(*outputFile)

	PrintStats(string(originalData), string(resultData), *compressFlag, *method, duration)
	fmt.Printf("✅ Archivo guardado en: %s\n", *outputFile)
}
