"""Шаг 9. Графики: распределение оценок и средняя оценка по товарам."""
from pathlib import Path

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt
import polars as pl


def make_charts(df: pl.DataFrame, out: Path) -> list[Path]:
    out.mkdir(parents=True, exist_ok=True)
    paths = []

    dist = df.group_by("rating").agg(pl.len().alias("n")).sort("rating")
    fig, ax = plt.subplots(figsize=(7, 4.5))
    colors = ["#c0392b", "#e67e22", "#f1c40f", "#7fb069", "#2e8b57"]
    ax.bar(dist["rating"].cast(pl.Utf8), dist["n"], color=[colors[r - 1] for r in dist["rating"]])
    ax.set_title("Распределение оценок")
    ax.set_xlabel("оценка")
    ax.set_ylabel("отзывов")
    fig.tight_layout()
    paths.append(out / "rating_distribution.png")
    fig.savefig(paths[-1], dpi=130)
    plt.close(fig)

    avg = df.group_by(["product", "marketplace"]).agg(pl.col("rating").mean().alias("avg")).sort("avg")
    pivot = avg.pivot(on="marketplace", index="product", values="avg").sort("product")
    fig, ax = plt.subplots(figsize=(9, 5))
    markets = [c for c in pivot.columns if c != "product"]
    width = 0.8 / max(len(markets), 1)
    for i, mp in enumerate(markets):
        ys = [y + i * width for y in range(pivot.height)]
        ax.barh(ys, pivot[mp].fill_null(0), height=width, label=mp)
    ax.set_yticks([y + width * (len(markets) - 1) / 2 for y in range(pivot.height)])
    ax.set_yticklabels(pivot["product"])
    ax.set_xlim(0, 5)
    ax.set_xlabel("средняя оценка")
    ax.set_title("Средняя оценка товаров по маркетплейсам")
    ax.legend()
    fig.tight_layout()
    paths.append(out / "avg_rating_by_product.png")
    fig.savefig(paths[-1], dpi=130)
    plt.close(fig)
    return paths
