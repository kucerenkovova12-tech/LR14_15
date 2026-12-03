"""Полный прогон без сети: мок-API -> сборщик на Go -> анализ на Python.

python run_demo.py   (из папки lr14)
"""
import subprocess
import sys
import tempfile
import time
from pathlib import Path

HERE = Path(__file__).resolve().parent
COLLECTOR = HERE / "collector"
SUFFIX = ".exe" if sys.platform == "win32" else ""
MOCK_STARTUP_S = 1
# 20 с при опросе раз в 8 с дают три прохода, значит в данных будут дубли для очистки
RUN_ARGS = ["-duration", "20s", "-interval", "8s", "-flush", "2s"]


def go_build(target: str, out: Path) -> None:
    subprocess.run(["go", "build", "-o", str(out), target], cwd=COLLECTOR, check=True)


def main() -> int:
    data, output = HERE / "data", HERE / "output"
    with tempfile.TemporaryDirectory() as tmp:
        mock = Path(tmp, "mockserver" + SUFFIX)
        harvester = Path(tmp, "harvester" + SUFFIX)
        go_build("./cmd/mockserver", mock)
        go_build(".", harvester)

        server = subprocess.Popen([str(mock)], cwd=COLLECTOR)
        try:
            time.sleep(MOCK_STARTUP_S)
            subprocess.run([str(harvester), *RUN_ARGS, "-out", str(data)], cwd=COLLECTOR, check=True)
        finally:
            server.terminate()
            server.wait(timeout=10)

    cmd = [sys.executable, "analyze.py", "--data", str(data), "--out", str(output)]
    return subprocess.run(cmd, cwd=HERE / "analysis").returncode


if __name__ == "__main__":
    sys.exit(main())
