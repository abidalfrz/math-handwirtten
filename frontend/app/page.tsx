"use client";

import { useCallback, useEffect, useState } from "react";
import { PenTool, Upload, Sigma } from "lucide-react";
import DrawingCanvas from "@/components/DrawingCanvas";
import ImageUploader from "@/components/ImageUploader";
import PredictionResult from "@/components/PredictionResult";
import HistoryTable from "@/components/HistoryTable";
import { getPredictions, predictImage } from "@/lib/api";
import type { Prediction } from "@/types/prediction";

type InputMode = "draw" | "upload";

export default function HomePage() {
  const [mode, setMode] = useState<InputMode>("draw");
  const [result, setResult] = useState<Prediction | null>(null);
  const [history, setHistory] = useState<Prediction[]>([]);
  const [loading, setLoading] = useState(false);
  const [historyLoading, setHistoryLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadHistory = useCallback(async () => {
    setHistoryLoading(true);
    try {
      const data = await getPredictions(20);
      setHistory(data);
    } catch {

    } finally {
      setHistoryLoading(false);
    }
  }, []);

  useEffect(() => {
    let cancelled = false;

    getPredictions(20)
      .then((data) => {
        if (!cancelled) {
          setHistory(data);
        }
      })
      .catch(() => {
        
      });

    return () => {
      cancelled = true;
    };
  }, []);

  const handlePredict = async (file: File) => {
    setLoading(true);
    setError(null);
    try {
      const pred = await predictImage(file);
      setResult(pred);
      setHistory((prev) => [pred, ...prev.slice(0, 19)]);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className="bg-grid min-h-screen px-4 py-10 sm:px-6 lg:px-8">
      <div className="mx-auto max-w-5xl space-y-8">
        {/* Header */}
        <header className="flex flex-col items-start justify-between gap-4 sm:flex-row sm:items-center">
          <div className="flex items-center gap-3">
            <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-gradient-to-br from-indigo-500 to-cyan-400 text-white shadow-lg shadow-indigo-500/25">
              <Sigma className="h-6 w-6" />
            </div>
            <div>
              <h1 className="text-xl font-bold tracking-tight text-white sm:text-2xl">
                MathVision
              </h1>
            </div>
          </div>

        </header>

        {/* Main Workspace */}
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
          {/* Input Card */}
          <section className="rounded-3xl border border-slate-800/80 bg-slate-900/60 p-6 backdrop-blur lg:col-span-7">
            <div className="mb-5 flex rounded-xl border border-slate-800 bg-slate-950/70 p-1">
              <button
                type="button"
                onClick={() => setMode("draw")}
                className={`flex flex-1 items-center justify-center gap-2 rounded-lg py-2 text-sm font-medium transition ${
                  mode === "draw"
                    ? "bg-slate-800 text-white shadow"
                    : "text-slate-400 hover:text-slate-200"
                }`}
              >
                <PenTool className="h-4 w-4" />
                Draw Canvas
              </button>
              <button
                type="button"
                onClick={() => setMode("upload")}
                className={`flex flex-1 items-center justify-center gap-2 rounded-lg py-2 text-sm font-medium transition ${
                  mode === "upload"
                    ? "bg-slate-800 text-white shadow"
                    : "text-slate-400 hover:text-slate-200"
                }`}
              >
                <Upload className="h-4 w-4" />
                Upload Image
              </button>
            </div>

            {mode === "draw" ? (
              <DrawingCanvas onPredict={handlePredict} loading={loading} />
            ) : (
              <ImageUploader onPredict={handlePredict} loading={loading} />
            )}
          </section>

          {/* Result Card */}
          <section className="rounded-3xl border border-slate-800/80 bg-slate-900/60 p-6 backdrop-blur lg:col-span-5">
            <PredictionResult result={result} loading={loading} error={error} />
          </section>
        </div>

        {/* History Table */}
        <HistoryTable
          items={history}
          loading={historyLoading}
          onRefresh={loadHistory}
        />
      </div>
    </main>
  );
}