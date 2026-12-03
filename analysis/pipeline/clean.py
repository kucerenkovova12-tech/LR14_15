"""Шаг 5. Очистка отзывов."""
import polars as pl

ISO_UTC = "%Y-%m-%dT%H:%M:%SZ"
MIN_RATING, MAX_RATING = 1, 5
NEGATIVE_MAX = 2
EMPTY_TEXT = "(без текста)"


def clean(df: pl.DataFrame) -> tuple[pl.DataFrame, dict[str, int]]:
    report: dict[str, int] = {"исходно строк": df.height}

    # 1. типы
    df = df.with_columns(
        pl.col("rating").cast(pl.Int64, strict=False),
        pl.col("date").str.to_date("%Y-%m-%d", strict=False),
        pl.col("collected_at").str.to_datetime(ISO_UTC, strict=False),
    )

    # 2. оценка обязана быть в диапазоне 1..5: пропуски и значения вне диапазона удаляем
    before = df.height
    df = df.filter(pl.col("rating").is_between(MIN_RATING, MAX_RATING))
    report["удалено с некорректной оценкой"] = before - df.height

    # 3. дубликаты: один отзыв приходит при каждом опросе — оставляем последнюю версию
    before = df.height
    df = df.sort("collected_at").unique(subset=["marketplace", "review_id"], keep="last", maintain_order=True)
    report["удалено дубликатов отзывов"] = before - df.height

    # 4. пустой текст заменяем значением по умолчанию
    report["пустых текстов"] = df.filter(pl.col("text").is_null() | (pl.col("text") == "")).height
    df = df.with_columns(
        pl.when(pl.col("text").is_null() | (pl.col("text") == "")).then(pl.lit(EMPTY_TEXT)).otherwise(pl.col("text")).alias("text")
    )

    # 5. производные признаки
    df = df.with_columns(
        pl.col("text").str.len_chars().alias("text_len"),
        (pl.col("rating") <= NEGATIVE_MAX).alias("is_negative"),
    )
    return df, report
