"""Обработка собранных отзывов.

python analyze.py --data ../data --out ../output
"""
import argparse
import sys
import time
from pathlib import Path

import duckdb

from pipeline import aggregate, bench, clean, ingest, persist, sql_report, viz


def section(title: str) -> None:
    print(f"\n--- {title} ---")


def parse_args() -> argparse.Namespace:
    p = argparse.ArgumentParser(description="анализ отзывов")
    p.add_argument("--data", type=Path, default=Path("../data"))
    p.add_argument("--out", type=Path, default=Path("../output"))
    return p.parse_args()


def main() -> int:
    # иначе на Windows вывод с кириллицей в файл/пайп падает с UnicodeEncodeError
    sys.stdout.reconfigure(encoding="utf-8")
    args = parse_args()

    section("загрузка")
    raw = ingest.read_collected(args.data)
    print(raw.head(5))
    info = ingest.profile(raw)
    print(f"строк {info['rows']}, колонок {info['columns']}")
    print("типы:", info["schema"])
    print("пропуски:", info["missing"] or "нет")

    section("очистка")
    df, report = clean.clean(raw)
    for step, n in report.items():
        print(f"{step}: {n}")
    print("осталось строк:", df.height)

    section("агрегаты")
    for title, table in aggregate.aggregations(df).items():
        print(title)
        print(table)

    section("parquet")
    parquet, size = persist.to_parquet(df, args.out / "clean.parquet")
    print(f"{parquet} — {size} байт")

    section("duckdb и polars")
    sql = sql_report.QUERY.format(path=parquet.as_posix())
    con = duckdb.connect()
    print(con.execute(sql).pl())
    polars_ms = bench.best_of(lambda: sql_report.polars_equivalent(df))
    duck_ms = bench.best_of(lambda: con.execute(sql).fetchall())
    print(f"polars {polars_ms:.2f} мс | duckdb {duck_ms:.2f} мс")

    section("графики")
    for chart in viz.make_charts(df, args.out):
        print(chart)
    return 0


if __name__ == "__main__":
    started = time.monotonic()
    code = main()
    print(f"\nвремя: {time.monotonic() - started:.1f} с")
    sys.exit(code)
