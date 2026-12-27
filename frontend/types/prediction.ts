export interface Prediction {
    id: number;
    filename: string;
    predicted_label: string;
    confidence: number;
    created_at: string; 
}