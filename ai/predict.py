import torch
from torch import nn
from torchvision.models import efficientnet_v2_s, EfficientNet_V2_S_Weights
import pickle 
from ai.preprocessing import preprocess_image
from ai.config import config

class EfficientNetV2Model(nn.Module):
    def __init__(self, num_classes):
        super(EfficientNetV2Model, self).__init__()
        self.model = efficientnet_v2_s(weights=EfficientNet_V2_S_Weights.DEFAULT)
        self.model.classifier[1] = nn.Sequential(
            nn.Linear(self.model.classifier[1].in_features, 128),
            nn.BatchNorm1d(128),
            nn.ReLU(inplace=True),
            nn.Dropout(0.3),
            nn.Linear(128, num_classes)
        )


    def forward(self, x):
        return self.model(x)


class Predictor:
    def __init__(self, model_path=config.MODEL_PATH, encoder_path=config.ENCODER_PATH):
        self.device = torch.device("cuda" if torch.cuda.is_available() else "cpu")
        self.encoder = self.load_encoder(encoder_path)
        self.model = self.load_model(model_path, num_classes=len(self.encoder.classes_))

    def load_model(self, model_path, num_classes):
        model = EfficientNetV2Model(num_classes=num_classes)
        model.load_state_dict(torch.load(model_path, map_location=self.device))
        model.to(self.device)
        model.eval()
        return model

    def load_encoder(self, encoder_path):
        with open(encoder_path, 'rb') as f:
            encoder = pickle.load(f)
        return encoder

    def predict(self, image):
        image = preprocess_image(image).unsqueeze(0).to(self.device)
        with torch.no_grad():
            outputs = self.model(image)
            probs = torch.softmax(outputs, dim=1)
            conf, predicted = torch.max(probs, dim=1)
            predicted_label = self.encoder.inverse_transform(predicted.cpu().numpy())
        return predicted_label[0], float(conf.item())

predictor = Predictor()