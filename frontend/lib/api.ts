import type { Prediction } from "@/types/prediction";

const API_URL = process.env.NEXT_PUBLIC_API_URL

export async function predictImage(file: File): Promise<Prediction> {
  const formData = new FormData();
  formData.append("file", file);

  const res = await fetch(`${API_URL}/api/predict`, {
    method: "POST",
    body: formData,
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: "Prediction failed" }));
    throw new Error(err.error ?? "Prediction failed");
  }

  return res.json();
}

export async function getPredictions(limit = 20): Promise<Prediction[]> {
  const res = await fetch(`${API_URL}/api/predictions?limit=${limit}`, {
    cache: "no-store",
  });

  if (!res.ok) {
    throw new Error("Failed to fetch prediction history");
  }

  const data = await res.json();
  return Array.isArray(data) ? data : [];
}