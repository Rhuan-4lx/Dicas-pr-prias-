# 🌐 Automation Strategy

## 1. HTTP First Approach

Antes de utilizar Selenium, sempre tente requisições HTTP diretas.

### Motivos

- Menor consumo de CPU e memória
- Execução mais rápida
- Melhor escalabilidade
- Mais fácil paralelização

---

## 1.1 POST com Contexto Completo

Alguns sites exigem mais do que apenas envio de campos.

É necessário:

- Enviar cookies ativos
- Enviar token CSRF
- Manter Referer correto
- Em alguns casos reenviar a página atual

### Exemplo

```python
session.post(
    url,
    data=payload,
    headers=headers
)

2. Quando usar Selenium

Utilize apenas quando:

Site depende fortemente de JavaScript

Tokens são gerados dinamicamente

Fluxo depende do DOM renderizado

---

## 📄 docs/threading-model.md

```markdown
# 🧵 Threading Model

## Objetivos

- Evitar travamento total
- Melhorar desempenho
- Permitir tolerância a falhas

---

## Estrutura Recomendada

Thread Principal:
- Orquestra execução

Thread de Monitoramento:
- Validação periódica
- Health check

Thread Worker:
- Processamento principal

---

## Regras

- Sempre usar sleep ou Event()
- Evitar loops agressivos
- Implementar timeouts
