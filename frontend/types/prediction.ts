export interface Prediction {
    id: number;
    filename: string;
    predicted_label: string;
    confidence: number;
    model_version: string;
    created_at: string; 
}