"""Сравнение скорости: один и тот же отчёт через Polars и через DuckDB."""
import time
from statistics import median
from typing import Callable

RUNS = 15


def best_of(action: Callable[[], object], runs: int = RUNS) -> float:
    """Медиана времени в миллисекундах; первый прогон не считается."""
    action()
    times = []
    for _ in range(runs):
        t0 = time.perf_counter_ns()
        action()
        times.append((time.perf_counter_ns() - t0) / 1e6)
    return median(times)
