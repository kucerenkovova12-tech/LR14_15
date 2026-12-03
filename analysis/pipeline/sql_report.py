"""Шаг 8. Запрос DuckDB к Parquet: фильтрация + группировка + сортировка."""
import polars as pl

QUERY = """
SELECT product,
       COUNT(*)                 AS reviews,
       ROUND(AVG(rating), 2)    AS avg_rating,
       CAST(SUM(CASE WHEN is_negative THEN 1 ELSE 0 END) AS INTEGER) AS negative
FROM '{path}'
WHERE text <> '(без текста)'
GROUP BY product
HAVING COUNT(*) >= 3
ORDER BY avg_rating DESC, product
LIMIT 10
"""


def polars_equivalent(df: pl.DataFrame) -> pl.DataFrame:
    return (
        df.filter(pl.col("text") != "(без текста)")
        .group_by("product")
        .agg(pl.len().alias("reviews"), pl.col("rating").mean().round(2).alias("avg_rating"), pl.col("is_negative").sum().alias("negative"))
        .filter(pl.col("reviews") >= 3)
        .sort(["avg_rating", "product"], descending=[True, False])
        .head(10)
    )
