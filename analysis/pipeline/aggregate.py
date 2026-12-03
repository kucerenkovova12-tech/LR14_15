"""Шаг 6. Агрегации оценок: SUM / AVG / MIN / MAX / COUNT."""
import polars as pl


def by_product(df: pl.DataFrame) -> pl.DataFrame:
    return (
        df.group_by("product")
        .agg(
            pl.len().alias("reviews"),
            pl.col("rating").sum().alias("rating_sum"),
            pl.col("rating").mean().round(2).alias("avg_rating"),
            pl.col("rating").min().alias("min_rating"),
            pl.col("rating").max().alias("max_rating"),
            (pl.col("is_negative").sum() / pl.len() * 100).round(1).alias("negative_pct"),
        )
        .sort("avg_rating", descending=True)
    )


def by_marketplace(df: pl.DataFrame) -> pl.DataFrame:
    return (
        df.group_by("marketplace")
        .agg(pl.len().alias("reviews"), pl.col("rating").mean().round(2).alias("avg_rating"), pl.col("text_len").mean().round(1).alias("avg_text_len"))
        .sort("marketplace")
    )


def aggregations(df: pl.DataFrame) -> dict[str, pl.DataFrame]:
    return {"Оценки по товарам": by_product(df), "Оценки по маркетплейсам": by_marketplace(df)}
