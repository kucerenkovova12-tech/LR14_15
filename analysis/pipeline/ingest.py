"""Чтение .jsonl, которые пишет Go-сборщик."""
from pathlib import Path

import polars as pl


def read_collected(folder: str | Path) -> pl.DataFrame:
    folder = Path(folder)
    parts = [p for p in sorted(folder.glob("*.jsonl")) if p.stat().st_size]
    if not parts:
        raise FileNotFoundError(f"{folder}: нет непустых .jsonl, запусти сборщик")
    # схема может отличаться между файлами (rating бывает null), поэтому diagonal_relaxed
    return pl.concat(
        (pl.read_ndjson(p, infer_schema_length=None) for p in parts),
        how="diagonal_relaxed",
    )


def profile(df: pl.DataFrame) -> dict:
    missing = {name: cnt for name, cnt in zip(df.columns, df.null_count().row(0)) if cnt}
    return {
        "rows": df.height,
        "columns": df.width,
        "schema": {k: str(v) for k, v in df.schema.items()},
        "missing": missing,
    }
