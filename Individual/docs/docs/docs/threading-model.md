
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
