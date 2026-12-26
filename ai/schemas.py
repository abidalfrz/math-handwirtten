from pydantic import BaseModel, Field

class ModelResponse(BaseModel):
    prediction: str = Field(..., description="The predicted class label")
    confidence: float = Field(..., description="The confidence score of the prediction")
    model_version: str = "effnet-v1"
