"""Запись очищенной таблицы в Parquet."""
from pathlib import Path

import polars as pl

PARQUET_CODEC = "zstd"


def to_parquet(df: pl.DataFrame, target: str | Path) -> tuple[Path, int]:
    target = Path(target)
    target.parent.mkdir(parents=True, exist_ok=True)
    df.write_parquet(target, compression=PARQUET_CODEC)
    return target, target.stat().st_size
