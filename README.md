# Лабораторная работа №14 — Сбор и анализ данных

**Студент:** Кучеренко Владимир Александрович
**Группа:** 221331
**Вариант:** 15 — отзывы на маркетплейсах

---

## Схема

```
mockserver (Go, :8099) ──HTTP──> harvester (Go) ──.jsonl──> analyze.py (Polars) ──> parquet ──> DuckDB
                                                                         └──> графики PNG
```

Данные — отзывы с двух маркетплейсов (`/api/wb/reviews`, `/api/ozon/reviews`): id, товар, оценка (бывает
`null`), текст, дата. Интернет не нужен — мок-сервер из `collector/cmd/mockserver` отдаёт часть отзывов без оценки,
с оценкой вне 1..5 или без текста; при повторных опросах приходят те же отзывы — это дубли для очистки.

## Задания

| № | Задание | Статус | Где |
|---|---|---|---|
| 1 | Сборщик на Go, источники опрашиваются параллельно, JSON Lines | ✅ | `collector/harvester.go`, `source.go` |
| 2 | Очередь-канал и запись пачками (N строк или раз в T) | ✅ | `collector/sink.go` |
| 3 | Остановка по SIGINT/SIGTERM без потери данных | ✅ | `collector/main.go`, `Harvester.Start` |
| 4 | Импорт в Polars, типы, пропуски | ✅ | `analysis/pipeline/ingest.py` |
| 5 | Очистка | ✅ | `analysis/pipeline/clean.py` |
| 6 | Агрегаты | ✅ | `analysis/pipeline/aggregate.py` |
| 7 | Parquet | ✅ | `analysis/pipeline/persist.py` |
| 8 | DuckDB и сравнение с Polars по времени | ✅ | `sql_report.py`, `bench.py` |
| 9 | Графики | ✅ | `analysis/pipeline/viz.py` |
| 10 | README | ✅ | этот файл |

## Как работает сборщик

Каждый источник опрашивается в своей горутине, записи идут в буферизованный канал. Из канала читает `sink`:
копит строки в `bufio.Writer` и сбрасывает на диск, когда набралось `-batch` строк или прошло `-flush`.
По сигналу новые опросы не начинаются, начатые запросы дорабатывают (у них свой таймаут, не связанный с
сигналом), канал закрывается, остаток пачки записывается — и только потом программа выходит.

Флаги: `-sources`, `-out`, `-interval`, `-batch`, `-flush`, `-once`, `-duration`, `-timeout`.

## Запуск

```bash
git clone https://github.com/kucerenkovova12-tech/LR14_15.git
cd LR14_15
pip install -r analysis/requirements.txt
python run_demo.py
```

`run_demo.py` собирает мок-сервер и сборщик, 20 секунд собирает данные в `data/`, потом запускает
`analysis/analyze.py`. Результат — `output/clean.parquet`, `output/rating_distribution.png`,
`output/avg_rating_by_product.png`.

Графики одного из прогонов (копии лежат в `docs/`):

![Распределение оценок](docs/rating_distribution.png)

![Средняя оценка по товарам на площадках](docs/avg_rating_by_product.png)

По отдельности:

```bash
cd collector
go run ./cmd/mockserver &
go run . -duration 30s -out ../data
cd ../analysis
python analyze.py --data ../data --out ../output
```

## Тесты

```bash
cd collector && go test ./... && cd ..
cd analysis && pytest && cd ..
```

**Результат:** go test — 6 тестов, pytest — 4 passed.
