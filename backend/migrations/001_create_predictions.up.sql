CREATE TABLE IF NOT EXISTS predictions (
    id BIGSERIAL PRIMARY KEY,
    filename VARCHAR(255),
    predicted_label VARCHAR(3) NOT NULL,
    confidence DOUBLE PRECISION NOT NULL,
    model_version VARCHAR(50) DEFAULT 'effnet-v1',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);