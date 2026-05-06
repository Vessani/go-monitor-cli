    GoPerf - CLI Performance Monitor

Um monitor de recursos do sistema simples e eficiente escrito em Go. Este projeto utiliza a biblioteca gopsutil para capturar dados em tempo real sobre o hardware do computador diretamente no terminal.
Funcionalidades

    CPU: Uso percentual em tempo real.

    Memória RAM: Percentual de uso, memória livre e total disponível.

    Disco: Espaço utilizado e espaço livre no diretório raiz.

    Interface: Limpeza automática de tela para visualização contínua (estilo top ou htop).

Tecnologias Utilizadas

    Go (Golang)

    gopsutil - Para coleta de métricas de hardware.

Como Rodar o Projeto
1. Pré-requisitos

Certifique-se de ter o Go instalado em sua máquina (versão 1.18 ou superior recomendada).
2. Clonagem e Instalação
Bash

# Clone o repositório
git clone https://github.com/seu-usuario/nome-do-repositorio.git

# Entre na pasta
cd nome-do-repositorio

# Inicialize os módulos e baixe as dependências
go mod tidy

3. Execução

Para rodar sem compilar:
Bash

go run main.go

Para gerar o executável:
Bash

go build -o monitor
./monitor

Exemplo de Saída
Plaintext

=== MONITOR DE DESEMPENHO GO ===
Horário: 14:30:05
---------------------------------
CPU:    12.50%
RAM:    45.20% (Livre: 8192 MB / Total: 16384 MB)
Disco:  60.15% (Livre: 120 GB)
----------------------------------------
Pressione Ctrl + C para sair.
