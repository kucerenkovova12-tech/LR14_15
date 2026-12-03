from pipeline.aggregate import by_marketplace, by_product
from pipeline.clean import clean
from tests.data import RAW


def test_clean_steps():
    df, report = clean(RAW)
    assert report["удалено с некорректной оценкой"] == 2    # 9 и None
    assert report["удалено дубликатов отзывов"] == 1
    assert df.height == 3
    assert df["rating"].min() >= 1 and df["rating"].max() <= 5
    assert "(без текста)" in set(df["text"])
    assert df.filter(df["review_id"] == "3")["is_negative"][0] is True


def test_aggregations():
    df, _ = clean(RAW)
    prod = by_product(df)
    assert prod["reviews"].sum() == 3
    b = prod.filter(prod["product"] == "B").row(0, named=True)
    assert b["min_rating"] == 1 and b["max_rating"] == 3 and b["rating_sum"] == 4 and b["negative_pct"] == 50.0
    assert by_marketplace(df)["reviews"].sum() == 3


def test_ingest_and_persist(tmp_path):
    import json

    from pipeline.ingest import profile, read_collected
    from pipeline.persist import to_parquet

    (tmp_path / "empty.jsonl").write_text("")
    with open(tmp_path / "a.jsonl", "w", encoding="utf-8") as f:
        f.write(json.dumps({"review_id": "1", "rating": 5}) + "\n")
        f.write(json.dumps({"review_id": "2", "rating": None}) + "\n")
    df = read_collected(tmp_path)
    info = profile(df)
    assert info["rows"] == 2 and info["missing"] == {"rating": 1}
    path, size = to_parquet(df, tmp_path / "out" / "x.parquet")
    assert path.exists() and size > 0


def test_ingest_requires_files(tmp_path):
    import pytest

    from pipeline.ingest import read_collected

    with pytest.raises(FileNotFoundError):
        read_collected(tmp_path)
