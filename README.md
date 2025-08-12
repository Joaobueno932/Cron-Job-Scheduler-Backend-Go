# Cron Job Scheduler – Backend (Go)

## Visão Geral
Agendador de tarefas HTTP simples usando robfig/cron.

## Funcionalidades
- Registrar tarefas por query string
- Suporte a expressões padrão e @every

## Tecnologias Utilizadas
- net/http
- github.com/robfig/cron

## Pré-requisitos
- Go 1.22+

## Como Executar
Clone o repositório:
```bash
git clone https://github.com/seu-usuario/cron-job-scheduler.git
cd cron-job-scheduler
```

Instale dependências e rode em dev:
```bash
go mod tidy
go run ./...
```

Acesse no navegador/cliente:
```text
http://localhost:8083/add?spec=@every+5s&msg=Hello
```

## Scripts Disponíveis
- `go run ./...` – executa em modo de desenvolvimento
- `go build` – gera binário de produção
- `go test ./...` – executa testes (se houver)

## Estrutura do Projeto
```
main.go
go.mod
```

## Habilidades Demonstradas
Agendamento de tarefas, concorrência segura com mutex, serviços utilitários.
