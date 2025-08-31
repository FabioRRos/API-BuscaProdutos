FROM golang:1.25


WORKDIR /go/src/app

# Copia apenas os arquivos de módulo e baixa dependências
COPY go.mod go.sum ./
RUN go mod download

# Copia todo o código
COPY . .

EXPOSE 8000

# Compila o executável
RUN go build -o main ./cmd/main.go

# Comando para rodar o app
CMD ["./main"]