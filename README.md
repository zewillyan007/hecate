# HECATE

Ferramenta CLI de criptografia para Linux, escrita em Go. Criptografa qualquer tipo de arquivo ou texto usando AES-256-GCM, protegendo tanto o conteúdo quanto o nome do arquivo com a mesma chave.

O nome vem de Hecate, deusa grega da magia, dos segredos e da proteção.

---

## Funcionalidades

- Criptografa qualquer tipo de arquivo (PDF, imagens, planilhas, videos, etc.)
- Criptografa textos digitados diretamente no terminal
- O nome do arquivo (com extensao) e criptografado junto com o conteudo, usando a mesma chave
- Auto-deteccao de arquivos criptografados no diretorio, mostrando nomes originais
- CLI pura com subcomandos e flags
- Zero dependencias externas (apenas biblioteca padrao do Go)

---

## Camadas de Seguranca

| Camada | Metodo | Detalhes |
|---|---|---|
| Conteudo | AES-256-GCM | Chave de 32 bytes, nonce de 12 bytes, tag de autenticacao de 16 bytes |
| Nome do arquivo | AES-256-GCM | Mesma chave, resultado hex-encoded para o filesystem |
| Geracao da chave | `crypto/rand` | CSPRNG (gerador criptograficamente seguro) |
| Nonce | `crypto/rand` | Unico por operacao, prepended ao ciphertext |

---

## Instalacao

### Pre-requisitos

- Go 1.21 ou superior

### Build

```bash
cd ~/hecate
go build -o hecate .
```

Gera o binario `hecate` no diretorio do projeto.

---

## Uso

### Ajuda

```bash
./hecate              # Mostra ajuda
./hecate help         # Mostra ajuda
./hecate -h           # Mostra ajuda
```

Cada subcomando tambem possui ajuda contextual. Se chamado sem flags necessarias, exibe suas flags e exemplos:

```bash
./hecate encrypt      # Mostra ajuda do encrypt
./hecate decrypt      # Mostra ajuda do decrypt
./hecate info         # Mostra ajuda do info
```

---

## Comandos

| Comando | Atalho | Descricao |
|---|---|---|
| `encrypt` | `e` | Criptografar |
| `decrypt` | `d` | Descriptografar |
| `info` | `i` | Ver nome original sem descriptografar conteudo |
| `list` | `l` | Listar arquivos criptografados no diretorio |
| `help` | `-h` | Exibir ajuda |

### Flags do encrypt

| Flag | Descricao |
|---|---|
| `-f <caminho>` | Arquivo para criptografar |
| `-t <texto>` | Texto para criptografar |
| `-d <diretorio>` | Diretorio de saida (default: mesmo do arquivo) |

### Flags do decrypt

| Flag | Descricao |
|---|---|
| `-f <caminho>` | Arquivo para descriptografar |
| `-t <hex>` | Texto criptografado (hex) |
| `-k <chave>` | Caminho do arquivo .key OU chave em hex |
| `-d <diretorio>` | Diretorio de saida |
| `-l` | Listar arquivos criptografados |

### Flags do info

| Flag | Descricao |
|---|---|
| `-f <caminho>` | Arquivo para ver informacoes |

---

## Exemplos

### Criptografar um arquivo

```bash
./hecate encrypt -f documento.pdf
```

Saida:

```
Nome original:       documento.pdf
Nome criptografado:  45d830a220060feed9da9b9b...
Arquivo: /path/to/45d830a220060feed9da9b9b...
Chave:   /path/to/45d830a220060feed9da9b9b....key
```

Dois arquivos sao criados no mesmo diretorio do arquivo original:
- `<hex_name>` - conteudo criptografado
- `<hex_name>.key` - chave de 32 bytes

### Criptografar texto

```bash
./hecate encrypt -t "meu segredo"
```

Exibe no terminal a chave e o texto criptografado em hex.

### Descriptografar arquivo (auto-detecta chave)

```bash
./hecate decrypt -f 45d830a220060feed9da9b9b...
```

O script procura automaticamente o arquivo `.key` correspondente, descriptografa o conteudo e salva com o nome original restaurado (`documento.pdf`).

### Descriptografar texto

```bash
./hecate decrypt -t "2098eed14ad7..." -k "0ac0462a8e1a..."
```

Exibe o texto descriptografado no terminal.

### Ver informacoes do arquivo (sem descriptografar)

```bash
./hecate info -f 45d830a220060feed9da9b9b...
```

Saida:

```
Nome no disco:  45d830a220060feed9da9b9b...
Nome original:  documento.pdf
Tamanho:        41 bytes
Chave:          /path/to/45d830a220060feed9da9b9b....key
```

### Listar arquivos criptografados

```bash
./hecate list
```

Saida:

```
Arquivos criptografados em: /home/user

  [1] documento.pdf                   OK
  [2] foto.jpg                        OK
  [3] planilha.xlsx                   sem conteudo
```

---

## Fluxo de Dados

```
ARQUIVO ORIGINAL:
  documento.pdf
  [bytes do PDF]

    |  hecate encrypt -f documento.pdf
    v

CRIPTOGRAFADO:
  nome no disco: 45d830a220060feed9da9b9b...  (hex do nome encryptado com AES-256-GCM)
  conteudo:      [nonce 12B][ciphertext][tag 16B]
  chave:         45d830a220060feed9da9b9b....key  (32 bytes raw)

    |  hecate decrypt -f 45d830a220060feed9da9b9b...
    v

ARQUIVO RESTAURADO:
  documento.pdf  (nome original recuperado)
  [bytes originais do PDF]
```

---

## Estrutura do Projeto

```
hecate/
  crypto.go       # Funcoes AES-256-GCM: encrypt, decrypt, nomes de arquivo
  main.go          # Entry point, CLI, subcomandos, help, scan de diretorio
  go.mod           # Modulo Go (module hecate)
  hecate           # Binario compilado (Linux x86-64)
```

### Detalhes dos arquivos

**crypto.go** - Logica criptografica pura:
- `generateKey()` - gera chave de 32 bytes com `crypto/rand`
- `aesEncrypt()` / `aesDecrypt()` - AES-256-GCM sobre bytes
- `encryptFilename()` / `decryptFilename()` - AES-256-GCM sobre nomes, com hex-encoding
- Formato do ciphertext: `nonce (12B) + ciphertext + tag (16B)`

**main.go** - CLI e entry point:
- `main()` - roteia para subcomandos ou help
- Subcomandos: `encrypt`, `decrypt`, `info`, `list`, `help`
- Help contextual para cada subcomando
- `scanEncryptedFiles()` - escaneia diretorio buscando `.key` e decodifica nomes originais
- Auto-deteccao de chave `.key` no modo decrypt

---

## Detalhes Tecnicos

### Formato do ciphertext

```
+------------+---------------------------+--------+
| Nonce (12B)| Ciphertext (N bytes)      | Tag(16B)|
+------------+---------------------------+--------+
```

- Nonce: 12 bytes aleatorios, gerados com `crypto/rand`
- Ciphertext: dados originais criptografados com AES-256-GCM
- Tag: 16 bytes de autenticacao (integridade)

### Formato do nome criptografado

O nome original (incluindo extensao) e criptografado com AES-256-GCM usando a mesma chave do conteudo. O resultado e hex-encoded para ser usado como nome de arquivo valido no filesystem.

Exemplo:
- Nome original: `documento.pdf` (14 bytes)
- Nome criptografado: `45d830a220060feed9da9b9b...` (84 chars hex = 42 bytes = 12 nonce + 14 ciphertext + 16 tag)

### Associacao arquivo-chave

A associacao entre arquivo criptografado e chave e feita pelo nome no disco:
- Arquivo: `<hex_name>`
- Chave: `<hex_name>.key`

Na descriptografia, o script le a chave, decodifica o hex do nome e descriptografa para obter o nome original.

### Deteccao automatica

Quando o comando `list` e acionado:
1. Escaneia o diretorio buscando arquivos `.key`
2. Le os 32 bytes da chave de cada `.key`
3. O nome base (sem `.key`) e o hex do nome criptografado
4. Descriptografa o nome com a chave para mostrar o nome original
5. Verifica se o arquivo de conteudo existe

### Validacao de seguranca

- Nomes de arquivo e chave divergentes: operacao cancelada
- Chave invalida ou dados corrompidos: erro com mensagem clara
- Arquivo de saida ja existe: pergunta se deseja sobrescrever

### Limite de nome

O nome criptografado em hex pode ter no maximo 250 caracteres (limite do filesystem: 255). Isso permite nomes originais de ate aproximadamente 97 bytes. Nomes mais longos geram erro com mensagem explicativa.

---

## Dependencias

Nenhuma. Apenas biblioteca padrao do Go:

- `crypto/aes` - cipher AES
- `crypto/cipher` - modo GCM
- `crypto/rand` - gerador aleatorio criptografico
- `encoding/hex` - codificacao hex
- `flag` - parsing de argumentos
- `bufio` - leitura de input interativo
- `os`, `io`, `fmt`, `path/filepath`, `strings`
