from pathlib import Path

CURR_DIR = Path(__file__).parent
ROOT_DIR = CURR_DIR.parent

class Config:
    MODEL_PATH: Path = CURR_DIR / "artifacts/eff_model.pth"
    ENCODER_PATH: Path = CURR_DIR / "artifacts/encoder.pkl"

config = Config()

if __name__ == "__main__":
    print(ROOT_DIR)