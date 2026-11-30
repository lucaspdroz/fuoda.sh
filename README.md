<p align="center">
  <img src="./assets/fuoda.sh.png" alt="fuoda.sh" width="200">
</p>

# fuoda.sh

CLI em Go que unifica efeitos sonoros para terminal/scripts com um servidor SSH interativo protegido por sequência de teclas (*handshake*) e feedback sonoro em tempo real.

## Estrutura

```text
fuoda.sh/
├── Makefile
├── go.mod
├── cmd/
│   └── fuoda.sh/
│       ├── main.go
│       ├── assets/          # Coloque seus arquivos .mp3 aqui antes de compilar
│       └── themes/
│         ├── Default/
│         └── [custom-theme]/ 
└── internal/
    ├── audio/
    │   ├── player.go        # Player MP3 via malgo (otimizado para Linux e Mac M1)
    │   └── timer.go
    ├── config/
    │   └── config.go        # Mapeamento de eventos e leitura de events.conf
    ├── shell/
    │   ├── shell.go         # fuoda.sh shell: wrapper de PTY em volta do $SHELL
    │   └── detector.go      # Detecta "[play <evento>]" e OSC 777 na saída
    └── sshserver/
        └── server.go        # Servidor SSH (Wish + Bubbletea) com triggers sonoros
```

## Instalação

1. Coloque seus arquivos `.mp3` (`success.mp3`, `error.mp3`, `faaah.mp3`, `notification.mp3`) dentro de `cmd/fuoda.sh/assets/` ou em `~/.local/share/fuoda.sh/theme/[theme-name]`.
2. Sincronize as dependências e instale (funciona no Linux e macOS):

```bash
go mod tidy
make install
```

## Uso

### Efeitos Sonoros no Terminal
```bash
fuoda.sh error
fuoda.sh -volume 12 success  
fuoda.sh list
```

### Shell com sons (`fuoda.sh shell`)

Abre o seu shell de sempre (zsh, bash, fish…) dentro de um wrapper de PTY. Tudo funciona como antes; a diferença é que qualquer saída com um marcador toca o som do evento:

```bash
fuoda.sh shell                       # usa o $SHELL
fuoda.sh shell --shell /bin/zsh      # outro shell
fuoda.sh shell --volume 40 -- -l     # args depois de "--" vão para o shell
```

Dentro dele:

```bash
make && echo "[play success]" || echo "[play error]"   # marcador visível
printf '\e]777;fuoda;success\a'                       # marcador invisível (OSC)
```

- Vale para a saída de **qualquer programa**, inclusive de um `ssh` para outra máquina: o som toca na máquina onde o `fuoda.sh shell` está rodando.
- O nome do evento é o mesmo de `fuoda.sh list`. Eventos sem som mapeado são ignorados.
- A saída não é alterada: o marcador visível continua aparecendo na tela. Use a versão OSC para não mostrar nada.
- Cores no meio do marcador e marcadores divididos entre pedaços da saída são detectados.
- O mesmo evento toca no máximo uma vez a cada `--interval` (padrão 300ms), para um `cat` de um arquivo cheio de marcadores não virar uma rajada.
- O shell filho recebe `FUODA_SHELL=1`. Abrir um `fuoda.sh shell` dentro de outro é recusado (tocaria cada som duas vezes).
- Sem terminal (pipe, script), o comando vira o shell direto, sem wrapper.
- Para usar sempre, prefira configurar o emulador de terminal para abrir `fuoda.sh shell`, em vez de `chsh`: se o wrapper falhar, o login continua funcionando.

### Servidor SSH com Handshake Sonoro
1. Gere sua sequência secreta de teclas (toca `success` ao salvar ou `warning` ao cancelar):
```bash
fuoda.sh ssh --keygen
```

2. Inicie o servidor SSH:
```bash
fuoda.sh ssh --serve :2222
```

3. Conecte via SSH:
```bash
ssh localhost -p 2222
```

### Eventos Sonoros Disparados no SSH
| Situação | Evento Disparado | Áudio Padrão |
| :--- | :--- | :--- |
| Sequência de handshake correta | `success` | `success.mp3` |
| Sequência errada ou cancelada (`Esc`/`Ctrl+C`) | `error` | `error.mp3` |
| Tempo esgotado (10s) no handshake | `error` | `error.mp3` |
| Conexão sem PTY / keygen cancelado | `error` | `error.mp3` |


### Caso de warning por

limpe o registro antigo do SSH:

ssh-keygen -R '[localhost]:2222'
ssh-keygen -f '/home/lodash/.ssh/known_hosts' -R '[localhost]:2222'
ssh localhost -p 2222

## Testando no Windows (Docker)

Requer Docker Desktop com backend WSL2 (o áudio sai pelo PulseAudio do WSLg).

```bash
docker compose build
docker compose run --rm --service-ports fuoda   # abre um shell Linux em /app
make install                                    # dentro do container
fuoda.sh success
fuoda.sh ssh --serve :2222                      # conecte do Windows: ssh localhost -p 2222
```

## Rodando nativo no Windows (.exe)

### Compilar

O áudio (malgo/miniaudio → WASAPI) exige CGO, então é preciso um gcc mingw-w64. O jeito mais simples é compilar dentro do Docker (não precisa de gcc no host). Na raiz do projeto:

```powershell
docker build -f Dockerfile.windows -o dist .    # ou: make windows
.\dist\fuoda.sh.exe play -test success
```

O executável sai em `dist\fuoda.sh.exe`. Feche qualquer `fuoda.sh.exe` em execução antes de recompilar (`Get-Process fuoda.sh`), senão o Windows trava o arquivo e o build falha com `Access is denied`.

Alternativa nativa: instale um gcc mingw-w64 e rode (reabra o terminal depois do `winget` para o gcc entrar no `PATH`):

```powershell
winget install BrechtSanders.WinLibs.POSIX.UCRT
$env:CGO_ENABLED = "1"
go build -trimpath -ldflags="-s -w" -o dist\fuoda.sh.exe .\cmd\fuoda.sh
```

Coloque o `fuoda.sh.exe` numa pasta do `PATH` (ex.: `%USERPROFILE%\bin`). Configurações e temas ficam em `%USERPROFILE%\.config\fuoda.sh` e `%USERPROFILE%\.local\share\fuoda.sh`, igual ao Linux.

### Emojis e acentos no Windows

- **Use o Windows Terminal** (`winget install Microsoft.WindowsTerminal`). O console antigo (conhost), que abre o cmd/PowerShell por padrão no Windows 10, não desenha emojis.
- **Code page:** consoles em 437/850 corrompem o UTF-8 vindo do servidor. O `fuoda.sh connect` troca o console para UTF-8 sozinho enquanto o ssh roda. Para o `ssh` puro, adicione ao `$PROFILE` do PowerShell:
  `[Console]::InputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::new()` (no cmd: `chcp 65001`).
- O Git Bash (mintty) já é UTF-8, mas desenha emojis em preto e branco e com largura errada.

### Servidor SSH no Windows

Use o **Windows Terminal** (o conhost antigo não renderiza bem as bordas/emojis):

```powershell
fuoda.sh.exe ssh --keygen
fuoda.sh.exe ssh --serve :2222
ssh localhost -p 2222          # OpenSSH nativo do Windows
```

Depois do handshake, o shell aberto é o `pwsh.exe` (PowerShell 7) se existir, senão `powershell.exe`, senão `cmd.exe`. Para forçar outro: `$env:FUODA_SHELL="C:\Program Files\Git\bin\bash.exe"`.

### Cliente SSH com som (`connect`)

`fuoda.sh connect` roda o `ssh` do sistema no terminal atual e, quando a sessão termina, toca `success` (saída 0) ou `error` (qualquer outra). O código de saída do ssh é repassado. Todos os argumentos depois das opções do fuoda vão direto para o `ssh`:

```powershell
fuoda.sh.exe connect usuario@servidor
fuoda.sh.exe connect --volume 40 -p 2222 alice@localhost
fuoda.sh.exe connect -- -i ~/.ssh/id_ed25519 -t usuario@servidor "htop"
```

Use `--` quando o primeiro argumento do ssh puder ser confundido com `--volume`. Para usar outro cliente, defina `FUODA_SSH` (ex.: `$env:FUODA_SSH="C:\Windows\System32\OpenSSH\ssh.exe"`). Também funciona no Linux e no macOS.

#### Release (linux & Mac)

```bash
git tag v0.0.3c               
git push origin v0.0.3

./utils/release-macos.sh v0.0.3
```
