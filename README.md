# 🧠 Smart Automation Engine

Automação web modular com arquitetura resiliente, estratégia HTTP-first, modelo multi-thread e sistema de validação controlada.

---

## 📌 Visão Geral

Smart Automation Engine é um framework de automação projetado para:

- Alta eficiência
- Baixo consumo de recursos
- Execução resiliente
- Controle de uso
- Arquitetura escalável

Ele prioriza requisições HTTP diretas antes de utilizar automação baseada em navegador, reduzindo drasticamente custo computacional.

---

## 🚀 Filosofia do Projeto

> Automação profissional não é apenas fazer funcionar.

É:

- Projetar corretamente
- Minimizar consumo
- Evitar bloqueios
- Controlar execução
- Monitorar continuamente

---

## 🏗 Arquitetura Geral


            ┌────────────────────┐
            │   License Check    │
            └─────────┬──────────┘
                      │
            ┌─────────▼──────────┐
            │  Webhook Validation │
            └─────────┬──────────┘
                      │
            ┌─────────▼──────────┐
            │   Thread Monitor   │
            └─────────┬──────────┘
                      │
            ┌─────────▼──────────┐
            │ Automation Engine  │
            └────────────────────┘


---

## 🌐 Estratégia de Automação

### 1️⃣ HTTP First

Antes de utilizar Selenium:

- Requisições GET/POST
- Gerenciamento de sessão
- Controle de cookies
- Envio de headers corretos
- Manipulação de tokens CSRF

Selenium é utilizado apenas quando necessário.

---

### 2️⃣ Selenium (Fallback Strategy)

Utilizado quando:

- O site depende fortemente de JavaScript
- Tokens são dinâmicos
- Fluxo depende do DOM renderizado
- Há autenticação multi-etapas

Edge WebDriver é o navegador padrão para melhor compatibilidade entre máquinas Windows.

---

## 🧵 Modelo de Threads

O sistema utiliza múltiplas threads para:

- Evitar travamento global
- Melhorar desempenho
- Permitir monitoramento contínuo
- Implementar validação periódica

Estrutura típica:

- Main Thread → Orquestração
- Worker Threads → Execução
- Monitor Thread → Health check
- License Thread → Validação periódica

Timers são utilizados para evitar loops agressivos e alto consumo de CPU.

---

## 🔐 Sistema de Validação

O mecanismo de controle de execução inclui:

- Identificação baseada na máquina
- Validação via webhook remoto
- Verificação inicial ao iniciar
- Revalidação periódica (ex: a cada 6h)
- Encerramento automático se inválido

---

## 📂 Estrutura do Projeto



project-root/
│
├── unico.md
├── README.md
├── docs/
│ ├── architecture.md
│ ├── automation-strategy.md
│ ├── threading-model.md
│ ├── license-system.md
│ └── security-notes.md