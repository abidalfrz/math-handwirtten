from fastapi import FastAPI, File, UploadFile, HTTPException, status
import uvicorn
from io import BytesIO
from PIL import Image
from fastapi.concurrency import run_in_threadpool
from ai.schemas import ModelResponse
from ai.predict import predictor

app = FastAPI(title="Math Handwriting Recognition API", version="1.0.0")

@app.get("/health", status_code=status.HTTP_200_OK)
async def health_check():
    return {"status": "ok"}


@app.post("/api/predict", response_model=ModelResponse)
async def predict(file: UploadFile = File(...)):
    if not file.content_type or not file.content_type.startswith("image/"):
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail="Invalid file type. Please upload an image.")
    try:
        contents = await file.read()
        image = Image.open(BytesIO(contents))
        image.load()
    except Exception as e:
        raise HTTPException(status_code=status.HTTP_400_BAD_REQUEST, detail=f"Error processing image: {str(e)}")

    prediction, confidence = await run_in_threadpool(predictor.predict, image)

    return {
        "prediction": prediction,
        "confidence": confidence,
    }

if __name__ == "__main__":
    uvicorn.run("ai.main:app", host="127.0.0.1", port=8000, reload=True, log_level="info")