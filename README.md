SO Final - Gerência de Processos


WINDOWS

Já está compilado. Abra a pasta exec-win e execute o sofinal.exe.


WINDOWS (compilar)

1. Instale o Go 1.26 ou mais novo e o Node.js 20.19 ou mais novo.

2. Instale o Wails:

go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1

3. Abra um novo terminal na pasta do projeto e compile:

wails build -skipbindings

4. Execute:

.\build\bin\sofinal.exe


LINUX (Ubuntu/Debian)

1. Instale o Go 1.26 ou mais novo e o Node.js 20.19 ou mais novo.

2. Instale as dependências:

sudo apt update
sudo apt install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev

3. Instale o Wails:

go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
export PATH="$PATH:$(go env GOPATH)/bin"

4. Na pasta do projeto, compile:

wails build -tags webkit2_41

5. Execute:

./build/bin/sofinal


MACOS

1. Instale o Go 1.26 ou mais novo e o Node.js 20.19 ou mais novo.

2. Instale as ferramentas da Apple:

xcode-select --install

3. Instale o Wails:

go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
export PATH="$PATH:$(go env GOPATH)/bin"

4. Na pasta do projeto, compile:

wails build

5. Execute:

open build/bin/sofinal.app


A listagem de processos e threads funciona somente no Windows.
