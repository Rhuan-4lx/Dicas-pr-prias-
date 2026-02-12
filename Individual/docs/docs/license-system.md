# 🔐 License / Key Validation System

## Estratégia

- Identificador: nome da máquina
- Validação via webhook
- Verificação a cada 6 horas
- Encerramento automático se inválido

---

## Fluxo

App Start
    ↓
Key Check
    ↓
Webhook Validation
    ↓
If valid → Run
If invalid → Exit
