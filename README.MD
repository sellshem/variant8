# Lab 4 – Variant 8 – deliverycalc

Проект реализует расчет стоимости доставки.

# Структура проекта
variant8/
├── go.mod
├── go.sum
├── README.md
├── cmd/
│ └── app/
│ └── main.go
└── pkg/
└── deliverycalc/
└── deliverycalc.go


- `cmd/app/main.go` – точка входа приложения
- `pkg/deliverycalc/deliverycalc.go` – собственный пакет с тремя функциями:
    - `DeliveryCost` – вычисление стоимости доставки
    - `ApplyRemoteAreaFee` – добавление надбавки за удаленный регион
    - `FormatDeliveryReport` – формирование строки отчёта

- В проекте используется внешний пакет: `github.com/fatih/color` для цветного вывода отчёта.

---

# Запуск

В терминале из корня проекта:

```bash
go mod tidy          # подтягиваем зависимости
go run ./cmd/app     # запускаем программу
