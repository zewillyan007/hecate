package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ===== CORES ANSI =====

const (
	cRed    = "\033[31m"
	cGreen  = "\033[32m"
	cYellow = "\033[33m"
	cCyan   = "\033[36m"
	cBold   = "\033[1m"
	cReset  = "\033[0m"
)

// ===== ENTRY POINT =====

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	switch os.Args[1] {
	case "encrypt", "e":
		runEncryptCLI(os.Args[2:])
	case "decrypt", "d":
		runDecryptCLI(os.Args[2:])
	case "info", "i":
		runInfoCLI(os.Args[2:])
	case "list", "l":
		runListCLI()
	case "help", "--help", "-h":
		printHelp()
	default:
		fmt.Printf("%sComando desconhecido: %s%s\n\n", cRed, os.Args[1], cReset)
		printHelp()
		os.Exit(1)
	}
}

// ===== HELP =====

func printHelp() {
	fmt.Printf(`%s%sHECATE — Criptografia AES-256-GCM%s

%sCOMANDOS:%s
  hecate                           Mostra esta ajuda
  hecate help | -h                 Mostra esta ajuda
  hecate encrypt [flags]           Criptografar
  hecate decrypt [flags]           Descriptografar
  hecate info    [flags]           Ver info do arquivo (nome original)
  hecate list                      Listar arquivos criptografados

%sENCRYPT FLAGS:%s
  -f <caminho>   Arquivo para criptografar
  -t <texto>     Texto para criptografar
  -d <dir>       Diretório de saída (default: mesmo do arquivo)

%sDECRYPT FLAGS:%s
  -f <caminho>   Arquivo para descriptografar
  -t <hex>       Texto criptografado (hex)
  -k <chave>     Caminho do arquivo .key OU chave em hex
  -d <dir>       Diretório de saída (default: mesmo do arquivo)
  -l             Listar arquivos criptografados no diretório

%sINFO FLAGS:%s
  -f <caminho>   Arquivo para ver info (mostra nome original)

%sEXEMPLOS:%s
  hecate encrypt -f documento.pdf          # Criptografa arquivo
  hecate encrypt -t "meu segredo"          # Criptografa texto
  hecate decrypt -f <hex_name>             # Descriptografa (auto-deteta chave)
  hecate decrypt -t "hex..." -k "hex..."   # Descriptografa texto
  hecate decrypt -l                        # Lista arquivos criptografados
  hecate info -f <hex_name>                # Mostra nome original
`,
		cBold, cCyan, cReset,
		cBold, cReset,
		cBold, cReset,
		cBold, cReset,
		cBold, cReset,
		cBold, cReset)
}

// ===== HELP DOS SUBCOMANDOS =====

func printEncryptHelp() {
	fmt.Printf(`%shecate encrypt — Criptografar%s

  %sFLAGS:%s
    -f <caminho>   Arquivo para criptografar
    -t <texto>     Texto para criptografar
    -d <dir>       Diretório de saída (default: mesmo do arquivo)

  %sEXEMPLOS:%s
    hecate encrypt -f documento.pdf
    hecate encrypt -t "meu segredo"
    hecate encrypt -f foto.jpg -d /tmp/saida/
`, cBold+cCyan, cReset, cBold, cReset, cBold, cReset)
}

func printDecryptHelp() {
	fmt.Printf(`%shecate decrypt — Descriptografar%s

  %sFLAGS:%s
    -f <caminho>   Arquivo para descriptografar
    -t <hex>       Texto criptografado (hex)
    -k <chave>     Caminho do arquivo .key OU chave em hex
    -d <dir>       Diretório de saída (default: mesmo do arquivo)
    -l             Listar arquivos criptografados no diretório

  %sEXEMPLOS:%s
    hecate decrypt -f <hex_name>             # Auto-deteta chave
    hecate decrypt -f <hex_name> -k chave.key
    hecate decrypt -t "hex..." -k "hex..."
    hecate decrypt -l
`, cBold+cCyan, cReset, cBold, cReset, cBold, cReset)
}

func printInfoHelp() {
	fmt.Printf(`%shecate info — Informações do arquivo%s

  %sFLAGS:%s
    -f <caminho>   Arquivo para ver info (mostra nome original)

  %sEXEMPLOS:%s
    hecate info -f <hex_name>
`, cBold+cCyan, cReset, cBold, cReset, cBold, cReset)
}

// ===== ENCRYPT CLI =====

func runEncryptCLI(args []string) {
	fs := flag.NewFlagSet("encrypt", flag.ContinueOnError)
	fs.Usage = func() {} // Silencia o usage padrão do flag
	fileFlag := fs.String("f", "", "Arquivo para criptografar")
	textFlag := fs.String("t", "", "Texto para criptografar")
	dirFlag := fs.String("d", "", "Diretório de saída")

	if err := fs.Parse(args); err != nil {
		fmt.Printf("%s❌ Flag inválida.%s\n\n", cRed, cReset)
		printEncryptHelp()
		os.Exit(1)
	}

	if *fileFlag == "" && *textFlag == "" {
		fmt.Printf("%s❌ Use -f <arquivo> ou -t <texto>%s\n\n", cRed, cReset)
		printEncryptHelp()
		os.Exit(1)
	}

	if *fileFlag != "" {
		encryptFileCLI(*fileFlag, *dirFlag)
	} else {
		encryptTextCLI(*textFlag)
	}
}

func encryptFileCLI(filePath, outDir string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("%s❌ Erro ao ler arquivo: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	originalName := filepath.Base(filePath)

	key, err := generateKey()
	if err != nil {
		fmt.Printf("%s❌ Erro ao gerar chave: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	encryptedContent, err := aesEncrypt(content, key)
	if err != nil {
		fmt.Printf("%s❌ Erro ao criptografar: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	encryptedName, err := encryptFilename(originalName, key)
	if err != nil {
		fmt.Printf("%s❌ Erro ao criptografar nome: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	if outDir == "" {
		outDir = filepath.Dir(filePath)
	}
	outDir, _ = filepath.Abs(outDir)

	contentPath := filepath.Join(outDir, encryptedName)
	keyPath := filepath.Join(outDir, encryptedName+".key")

	if err := os.WriteFile(contentPath, encryptedContent, 0644); err != nil {
		fmt.Printf("%s❌ Erro ao salvar arquivo: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}
	if err := os.WriteFile(keyPath, key, 0600); err != nil {
		fmt.Printf("%s❌ Erro ao salvar chave: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	fmt.Printf("%s✅ ARQUIVO CRIPTOGRAFADO COM SUCESSO!%s\n", cGreen, cReset)
	fmt.Printf("\n  📝 Nome original:       %s\n", originalName)
	fmt.Printf("  🔐 Nome criptografado:  %s\n", encryptedName)
	fmt.Printf("  📁 Arquivo: %s\n", contentPath)
	fmt.Printf("  🔑 Chave:   %s\n", keyPath)
}

func encryptTextCLI(text string) {
	key, err := generateKey()
	if err != nil {
		fmt.Printf("%s❌ Erro ao gerar chave: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	encrypted, err := aesEncrypt([]byte(text), key)
	if err != nil {
		fmt.Printf("%s❌ Erro ao criptografar: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	fmt.Printf("%s🔐 RESULTADO DA CRIPTOGRAFIA%s\n", cBold+cCyan, cReset)
	fmt.Printf("\n  🔑 Chave:\n    %s\n", hexEncode(key))
	fmt.Printf("\n  🔒 Texto criptografado:\n    %s\n", hexEncode(encrypted))
}

// ===== DECRYPT CLI =====

func runDecryptCLI(args []string) {
	fs := flag.NewFlagSet("decrypt", flag.ContinueOnError)
	fs.Usage = func() {} // Silencia o usage padrão do flag
	fileFlag := fs.String("f", "", "Arquivo para descriptografar")
	textFlag := fs.String("t", "", "Texto criptografado (hex)")
	keyFlag := fs.String("k", "", "Caminho da chave (.key) ou chave hex")
	dirFlag := fs.String("d", "", "Diretório de saída")
	listFlag := fs.Bool("l", false, "Listar arquivos criptografados")

	if err := fs.Parse(args); err != nil {
		fmt.Printf("%s❌ Flag inválida.%s\n\n", cRed, cReset)
		printDecryptHelp()
		os.Exit(1)
	}

	if *listFlag {
		runListCLI()
		return
	}

	if *fileFlag == "" && *textFlag == "" {
		fmt.Printf("%s❌ Use -f <arquivo> ou -t <texto>%s\n\n", cRed, cReset)
		printDecryptHelp()
		os.Exit(1)
	}

	if *fileFlag != "" {
		decryptFileCLI(*fileFlag, *keyFlag, *dirFlag)
	} else {
		decryptTextCLI(*textFlag, *keyFlag)
	}
}

func decryptFileCLI(filePath, keyInput, outDir string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("%s❌ Erro ao ler arquivo: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	// Determinar chave
	var key []byte
	if keyInput != "" {
		if _, statErr := os.Stat(keyInput); statErr == nil {
			key, err = os.ReadFile(keyInput)
			if err != nil {
				fmt.Printf("%s❌ Erro ao ler chave: %s%s\n", cRed, err, cReset)
				os.Exit(1)
			}
		} else {
			key, err = hexDecodeStr(keyInput)
			if err != nil {
				fmt.Printf("%s❌ Chave inválida: %s%s\n", cRed, err, cReset)
				os.Exit(1)
			}
		}
	} else {
		keyPath := filePath + ".key"
		key, err = os.ReadFile(keyPath)
		if err != nil {
			fmt.Printf("%s❌ Chave não encontrada em '%s'. Use -k para especificar.%s\n", cRed, keyPath, cReset)
			os.Exit(1)
		}
	}

	decrypted, err := aesDecrypt(content, key)
	if err != nil {
		fmt.Printf("%s❌ Erro ao descriptografar: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	diskName := filepath.Base(filePath)
	originalName, err := decryptFilename(diskName, key)
	if err != nil {
		fmt.Printf("%s⚠️ Não foi possível recuperar o nome original: %s%s\n", cYellow, err, cReset)
		originalName = "decrypted_file"
	}

	if outDir == "" {
		outDir = filepath.Dir(filePath)
	}
	outPath := filepath.Join(outDir, originalName)

	// Verificar sobrescrita
	if _, err := os.Stat(outPath); err == nil {
		fmt.Printf("%s⚠️ '%s' já existe. Sobrescrever? (s/N): %s", cYellow, originalName, cReset)
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		if strings.TrimSpace(strings.ToLower(answer)) != "s" {
			fmt.Println("Operação cancelada.")
			os.Exit(0)
		}
	}

	if err := os.WriteFile(outPath, decrypted, 0644); err != nil {
		fmt.Printf("%s❌ Erro ao salvar: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	fmt.Printf("%s✅ ARQUIVO DESCRIPTOGRAFADO COM SUCESSO!%s\n", cGreen, cReset)
	fmt.Printf("\n  📝 Nome original: %s\n", originalName)
	fmt.Printf("  📁 Salvo como:    %s\n", outPath)
}

func decryptTextCLI(hexText, hexKey string) {
	if hexKey == "" {
		fmt.Printf("%s❌ Use -k <chave_hex> para descriptografar texto%s\n\n", cRed, cReset)
		printDecryptHelp()
		os.Exit(1)
	}

	key, err := hexDecodeStr(hexKey)
	if err != nil {
		fmt.Printf("%s❌ Chave hex inválida: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	ciphertext, err := hexDecodeStr(hexText)
	if err != nil {
		fmt.Printf("%s❌ Texto hex inválido: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	plaintext, err := aesDecrypt(ciphertext, key)
	if err != nil {
		fmt.Printf("%s❌ Erro ao descriptografar: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	fmt.Printf("%s✅ TEXTO DESCRIPTOGRAFADO%s\n", cGreen+cBold, cReset)
	fmt.Printf("\n  📝 Conteúdo:\n    %s\n", string(plaintext))
}

// ===== INFO CLI =====

func runInfoCLI(args []string) {
	fs := flag.NewFlagSet("info", flag.ContinueOnError)
	fs.Usage = func() {} // Silencia o usage padrão do flag
	fileFlag := fs.String("f", "", "Arquivo para ver info")

	if err := fs.Parse(args); err != nil {
		fmt.Printf("%s❌ Flag inválida.%s\n\n", cRed, cReset)
		printInfoHelp()
		os.Exit(1)
	}

	if *fileFlag == "" {
		fmt.Printf("%s❌ Use -f <arquivo>%s\n\n", cRed, cReset)
		printInfoHelp()
		os.Exit(1)
	}

	keyPath := *fileFlag + ".key"
	key, err := os.ReadFile(keyPath)
	if err != nil {
		fmt.Printf("%s❌ Chave não encontrada: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	diskName := filepath.Base(*fileFlag)
	originalName, err := decryptFilename(diskName, key)
	if err != nil {
		fmt.Printf("%s❌ Não foi possível decodificar o nome: %s%s\n", cRed, err, cReset)
		os.Exit(1)
	}

	fi, _ := os.Stat(*fileFlag)

	fmt.Printf("%s📋 INFORMAÇÕES DO ARQUIVO%s\n", cBold+cCyan, cReset)
	fmt.Printf("\n  🔐 Nome no disco:  %s\n", diskName)
	fmt.Printf("  📝 Nome original:  %s\n", originalName)
	if fi != nil {
		fmt.Printf("  📦 Tamanho:        %d bytes\n", fi.Size())
	}
	fmt.Printf("  🔑 Chave:          %s\n", keyPath)
}

// ===== LIST CLI =====

func runListCLI() {
	dir, _ := os.Getwd()
	files := scanEncryptedFiles(dir)

	if len(files) == 0 {
		fmt.Printf("%s⚠️ Nenhum arquivo criptografado encontrado em: %s%s\n", cYellow, dir, cReset)
		return
	}

	fmt.Printf("%s📋 Arquivos criptografados em: %s%s\n\n", cBold+cCyan, dir, cReset)
	for i, f := range files {
		status := fmt.Sprintf("%s✅ OK%s", cGreen, cReset)
		if !f.HasContent {
			status = fmt.Sprintf("%s⚠️ sem conteúdo%s", cYellow, cReset)
		}
		fmt.Printf("  [%d] %-30s %s\n", i+1, f.OriginalName, status)
	}
}

// ===== SCAN DE ARQUIVOS (movido de interactive.go) =====

// EncryptedFileInfo guarda informações sobre um arquivo criptografado encontrado no disco.
type EncryptedFileInfo struct {
	OriginalName string
	DiskName     string
	KeyPath      string
	ContentPath  string
	HasContent   bool
}

func scanEncryptedFiles(dir string) []EncryptedFileInfo {
	var files []EncryptedFileInfo

	entries, err := os.ReadDir(dir)
	if err != nil {
		return files
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()

		if !strings.HasSuffix(name, ".key") {
			continue
		}
		if strings.HasPrefix(name, ".") {
			continue
		}

		hexName := strings.TrimSuffix(name, ".key")
		keyPath := filepath.Join(dir, name)
		contentPath := filepath.Join(dir, hexName)

		hasContent := false
		if _, err := os.Stat(contentPath); err == nil {
			hasContent = true
		}

		keyData, err := os.ReadFile(keyPath)
		if err != nil || len(keyData) != keySize {
			continue
		}

		origName, err := decryptFilename(hexName, keyData)
		if err != nil {
			origName = "?? (erro ao decodificar)"
		}

		files = append(files, EncryptedFileInfo{
			OriginalName: origName,
			DiskName:     hexName,
			KeyPath:      keyPath,
			ContentPath:  contentPath,
			HasContent:   hasContent,
		})
	}

	return files
}
