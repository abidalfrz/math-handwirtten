# MathVision: Handwritten Math Symbol Recognition

> A full-stack machine learning application for recognizing handwritten mathematical symbols in real time, powered by **PyTorch**, **FastAPI**, **Go**, **PostgreSQL**, **Redis**, and **Next.js**.

[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Python](https://img.shields.io/badge/Python-3.10%2B-3776AB?logo=python&logoColor=white)](https://www.python.org/)
[![FastAPI](https://img.shields.io/badge/FastAPI-Inference_API-009688?logo=fastapi&logoColor=white)](https://fastapi.tiangolo.com/)
[![PyTorch](https://img.shields.io/badge/PyTorch-EfficientNetV2--S-EE4C2C?logo=pytorch&logoColor=white)](https://pytorch.org/)
[![Next.js](https://img.shields.io/badge/Next.js-16-000000?logo=nextdotjs&logoColor=white)](https://nextjs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-Database-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-Caching-DC382D?logo=redis&logoColor=white)](https://redis.io/)

---

## Table of Contents

- [About the Project](#about-the-project)
- [Key Features](#key-features)
- [System Architecture](#system-architecture)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [1. Clone the Repository](#1-clone-the-repository)
  - [2. Database & Redis Setup](#2-database--redis-setup)
  - [3. Run the AI Inference Service](#3-run-the-ai-inference-service)
  - [4. Run the Go Backend](#4-run-the-go-backend)
  - [5. Run the Next.js Frontend](#5-run-the-nextjs-frontend)
- [Environment Variables](#environment-variables)
- [API Reference](#api-reference)
- [Model Overview](#model-overview)
- [Acknowledgments](#acknowledgments)
- [License](#license)

---

## About the Project

An end-to-end machine learning web application that classifies handwritten mathematical symbols from either an interactive browser canvas or uploaded image files.

The system is intentionally split into three decoupled services to mirror production-grade ML engineering:

1. **Next.js Frontend**: Provides an interactive drawing canvas, image uploader, live prediction display, and prediction history table.
2. **Go Backend API**: Acts as the API gateway, caching layer, and persistence layer using Go's standard `net/http` library, clean layered architecture, request validation, Redis caching, and PostgreSQL storage.
3. **FastAPI + PyTorch AI Service**: Hosts the trained `EfficientNetV2-S` model and performs image preprocessing and inference.

### Supported Classes (19 Symbols)

| Category | Classes |
| :--- | :--- |
| **Digits** | `0`, `1`, `2`, `3`, `4`, `5`, `6`, `7`, `8`, `9` |
| **Operators & Symbols** | `add` (`+`), `sub` (`−`), `mul` (`×`), `div` (`÷`), `eq` (`=`), `dec` (`.`) |
| **Variables** | `x`, `y`, `z` |

---

## Key Features

- **Dual Input Modes**: Draw symbols directly on an HTML5 canvas or upload existing image files (up to 5 MB).
- **Deep Learning Inference**: Fine-tuned `EfficientNetV2-S` backbone with a custom classification head running on CPU or CUDA GPU.
- **Clean Go Backend**: Idiomatic layered architecture (`handler` → `service` → `cache` / `repository` / `client` → `domain`) with structured JSON logging (`slog`), CORS middleware, and graceful shutdown.
- **Redis Read Caching**: Cache-aside caching for prediction history (`GET /api/predictions`, TTL 2 min) and individual lookups (`GET /api/predictions/{id}`, TTL 10 min) with automatic list invalidation on new predictions and fail-open fallback to PostgreSQL.
- **Persistent Prediction History**: Every inference result (filename, predicted label, confidence score, and timestamp) is stored in PostgreSQL and viewable in the UI.

---

## System Architecture

```text
┌───────────────────────────────┐
│   Frontend (Next.js :3000)    │
│  Canvas / Upload / History UI │
└───────────────┬───────────────┘
                │ HTTP (REST / multipart/form-data)
                ▼
┌───────────────────────────────┐         ┌──────────────────────────────┐
│     Backend (Go :8080)        │────────▶│        Redis (:6379)         │
│  Validation · Logging · CORS  │ go-redis│  Cache-aside (GET / Invalid.)│
│                               │         └──────────────────────────────┘
│                               │         ┌──────────────────────────────┐
│                               │────────▶│   PostgreSQL (predictions)   │
│                               │  pgx/v5 │  Stores prediction history   │
└───────────────┬───────────────┘         └──────────────────────────────┘
                │ POST /api/predict (multipart)
                ▼
┌───────────────────────────────┐
│  AI Service (FastAPI :8000)   │
│  Preprocessing + PyTorch      │
│  EfficientNetV2-S Inference   │
└───────────────────────────────┘
```

---

## Tech Stack

| Layer | Technologies |
| :--- | :--- |
| **Frontend** | Next.js 16 (App Router), React 19, TypeScript, Tailwind CSS v4, Lucide React |
| **Backend** | Go 1.26+, `net/http`, `database/sql`, `pgx/v5`, `go-redis/v9`, `godotenv`, `log/slog` |
| **AI / ML** | Python 3.10+, PyTorch, Torchvision (`EfficientNetV2-S`), FastAPI, Uvicorn, Pillow, scikit-learn |
| **Database & Cache** | PostgreSQL, Redis |

---

## Project Structure

```text
.
├── ai/                                   # Python FastAPI ML inference service
│   ├── artifacts/
│   │   ├── eff_model.pth                 # Trained EfficientNetV2-S weights
│   │   └── encoder.pkl                   # Fitted label encoder
│   ├── config.py                         # Artifact path configuration
│   ├── main.py                           # FastAPI app & endpoints
│   ├── predict.py                        # Model definition & Predictor class
│   ├── preprocessing.py                  # Image resize & ImageNet normalization
│   ├── requirements.txt                  # Python dependencies for AI service
│   └── schemas.py                        # Pydantic response models
│
├── backend/                              # Go REST API, Redis cache & PostgreSQL persistence
│   ├── cmd/api/main.go                   # Application entry point & wiring
│   ├── internal/
│   │   ├── cache/redis_cache.go          # Redis cache-aside & invalidation implementation
│   │   ├── client/ai_client.go           # HTTP multipart client for AI service
│   │   ├── config/config.go              # Environment variable loader
│   │   ├── domain/prediction.go          # Core entities, errors & interfaces
│   │   ├── handler/prediction_handler.go # HTTP handlers & input validation
│   │   ├── middleware/                   # CORS & request logging middleware
│   │   ├── repository/prediction_repo.go # PostgreSQL queries
│   │   └── service/prediction_service.go # Business logic orchestration
│   ├── migrations/
│   │   └── 001_create_predictions.up.sql # Database table schema
│   ├── pkg/response/json.go              # JSON response helpers
│   ├── .env.example                      # Backend env template
│   └── go.mod
│
├── frontend/                             # Next.js web application
│   ├── app/                              # App Router layout, styles & home page
│   ├── components/
│   │   ├── DrawingCanvas.tsx             # Interactive handwriting canvas
│   │   ├── ImageUploader.tsx             # Image upload component
│   │   ├── PredictionResult.tsx          # Prediction & confidence display
│   │   └── HistoryTable.tsx              # Recent predictions table
│   ├── lib/api.ts                        # Backend API client functions
│   ├── types/prediction.ts               # Shared TypeScript interfaces
│   ├── .env.example                      # Frontend env template
│   └── package.json
│
├── notebook/                             # Model training & experimentation
│   └── main.ipynb
│
├── data/                                 # Local dataset directory (19 class folders)
└── README.md
```

---

## Getting Started

### Prerequisites

Ensure the following tools are installed on your machine:

- **Python** `3.10+`
- **Go** `1.26+`
- **Node.js** `20+` and `npm`
- **PostgreSQL** `14+`
- **Redis** `7+` *(optional — backend runs in fail-open mode if Redis is unavailable)*

### 1. Clone the Repository

```bash
git clone https://github.com/abidalfrz/math-handwirtten.git
cd math-handwirtten
```

### 2. Database & Redis Setup

Create a PostgreSQL database and apply the schema migration:

```bash
createdb mydb
psql -d mydb -f backend/migrations/001_create_predictions.up.sql
```

Start Redis (via WSL/Linux service or Docker):

```bash
# Option A: WSL / Ubuntu
sudo service redis-server start

# Option B: Docker
docker run -d --name mathvision-redis -p 6379:6379 redis:7-alpine
```

### 3. Run the AI Inference Service

From the **repository root**, create a virtual environment, install the Python dependencies, and start FastAPI:

```bash
python -m venv .venv
source .venv/bin/activate  # On Windows: .venv\Scripts\activate

pip install -r ai/requirements.txt

uvicorn ai.main:app --host 127.0.0.1 --port 8000 --reload
```

Verify the AI service is running:

- Health check: `http://127.0.0.1:8000/health`
- Interactive Swagger docs: `http://127.0.0.1:8000/docs`

### 4. Run the Go Backend

Open a new terminal, configure environment variables, and start the Go server:

```bash
cd backend
cp .env.example .env
# Edit .env if your PostgreSQL credentials or ports differ

go mod download
go run ./cmd/api
```

The backend will start on `http://localhost:8080` (health check at `GET /healthz`).

### 5. Run the Next.js Frontend

Open a third terminal, configure the API URL, and start the development server:

```bash
cd frontend
cp .env.example .env.local
```

Update `frontend/.env.local`:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

Install dependencies and run Next.js:

```bash
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000) in your browser.

---

## Environment Variables

### Backend (`backend/.env`)

| Variable | Required | Default | Description |
| :--- | :---: | :--- | :--- |
| `APP_PORT` | No | `8080` | Port for the Go HTTP server |
| `POSTGRES_HOST` | No | `localhost` | PostgreSQL server host |
| `POSTGRES_PORT` | No | `5432` | PostgreSQL server port |
| `POSTGRES_USER` | No | `postgres` | PostgreSQL username |
| `POSTGRES_PASSWORD` | No | `postgres` | PostgreSQL password |
| `DB_NAME` | No | `mydb` | PostgreSQL database name |
| `AI_SERVICE_URL` | No | `http://localhost:8000/api/predict` | FastAPI inference endpoint URL |
| `REDIS_ADDR` | No | `localhost:6379` | Redis server address (`host:port`) |

### Frontend (`frontend/.env.local`)

| Variable | Required | Example | Description |
| :--- | :---: | :--- | :--- |
| `NEXT_PUBLIC_API_URL` | Yes | `http://localhost:8080` | Base URL of the Go backend API |

---

## API Reference

### Go Backend (`http://localhost:8080`)

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/healthz` | Service health check (returns `200 OK` with `ok`) |
| `POST` | `/api/predict` | Upload an image (`multipart/form-data`, field `file`, max `5 MB`), run inference, and save to DB |
| `GET` | `/api/predictions?limit=20` | List recent predictions ordered by `created_at DESC` (`limit`: `1–100`, default `20`) |
| `GET` | `/api/predictions/{id}` | Retrieve a single prediction by ID |

#### Example Request

```bash
curl -X POST http://localhost:8080/api/predict \
  -F "file=@sample.png;type=image/png"
```

#### Example Response (`201 Created`)

```json
{
  "id": 1,
  "filename": "sample.png",
  "predicted_label": "add",
  "confidence": 0.9942,
  "created_at": "2026-12-27T00:30:00Z"
}
```

### AI Inference Service (`http://127.0.0.1:8000`)

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Health check (`{"status": "ok"}`) |
| `POST` | `/api/predict` | Direct image inference returning `prediction` and `confidence` |

---

## Model Overview

- **Backbone**: `torchvision.models.efficientnet_v2_s` (pretrained weights, fine-tuned on handwritten math symbols).
- **Classifier Head**: `Linear(in_features, 128) → BatchNorm1d → ReLU → Dropout(0.3) → Linear(128, 19)`.
- **Preprocessing**: Convert to RGB → Resize to `224 × 224` → Scale to `[0, 1]` → ImageNet normalization (`mean=[0.485, 0.456, 0.406]`, `std=[0.229, 0.224, 0.225]`).
- **Training Notebook**: See [`notebook/main.ipynb`](notebook/main.ipynb) for dataset preparation and training details.

---

## Acknowledgments

- **Dataset**: [Handwritten Math Symbols](https://www.kaggle.com/datasets/sagyamthapa/handwritten-math-symbols) by Sagyam Thapa on Kaggle.

---

## License

This project is open source and available under the [MIT License](LICENSE).
