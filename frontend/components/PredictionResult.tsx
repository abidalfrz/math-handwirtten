import { CheckCircle2, Cpu, FileImage, ScanLine } from "lucide-react";
import type { Prediction } from "@/types/prediction";

interface PredictionResultProps {
  result: Prediction | null;
  loading: boolean;
  error: string | null;
}

export default function PredictionResult({
  result,
  loading,
  error,
}: PredictionResultProps) {
  if (error) {
    return (
      <div className="flex h-full min-h-[280px] flex-col items-center justify-center rounded-2xl border border-rose-500/30 bg-rose-500/10 p-6 text-center">
        <p className="text-sm font-semibold text-rose-300">Prediction Failed</p>
        <p className="mt-1 text-xs text-rose-200/80">{error}</p>
      </div>
    );
  }

  if (loading) {
    return (
      <div className="flex h-full min-h-[280px] flex-col items-center justify-center rounded-2xl border border-slate-800 bg-slate-900/50 p-6">
        <div className="h-10 w-10 animate-spin rounded-full border-2 border-slate-700 border-t-indigo-400" />
        <p className="mt-4 text-sm text-slate-400">
          Running PyTorch inference...
        </p>
      </div>
    );
  }

  if (!result) {
    return (
      <div className="flex h-full min-h-[280px] flex-col items-center justify-center rounded-2xl border border-dashed border-slate-800 bg-slate-900/40 p-6 text-center">
        <ScanLine className="mb-3 h-8 w-8 text-slate-600" />
        <p className="text-sm font-medium text-slate-300">No prediction yet</p>
        <p className="mt-1 max-w-xs text-xs text-slate-500">
          Draw a symbol or upload an image on the left to see the model output.
        </p>
      </div>
    );
  }

  const confidencePct = (result.confidence * 100).toFixed(2);

  return (
    <div className="flex h-full flex-col justify-between rounded-2xl border border-slate-800 bg-slate-900/70 p-6">
      <div className="flex items-center justify-between">
        <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-500/10 px-3 py-1 text-xs font-medium text-emerald-400">
          <CheckCircle2 className="h-3.5 w-3.5" />
          Saved #{result.id}
        </span>
        <span className="text-xs text-slate-500">
          {new Date(result.created_at).toLocaleTimeString()}
        </span>
      </div>

      <div className="my-6 flex flex-col items-center justify-center">
        <span className="text-xs uppercase tracking-widest text-slate-400">
          Predicted Label
        </span>
        <div className="mt-2 flex h-28 w-28 items-center justify-center rounded-3xl border border-indigo-500/30 bg-gradient-to-br from-indigo-500/20 to-cyan-500/10 text-6xl font-bold text-white shadow-xl shadow-indigo-500/10">
          {result.predicted_label}
        </div>
      </div>

      <div className="space-y-4">
        <div>
          <div className="mb-1.5 flex items-center justify-between text-xs">
            <span className="text-slate-400">Confidence</span>
            <span className="font-semibold text-indigo-300">
              {confidencePct}%
            </span>
          </div>
          <div className="h-2.5 w-full overflow-hidden rounded-full bg-slate-800">
            <div
              className="h-full rounded-full bg-gradient-to-r from-indigo-500 to-cyan-400 transition-all duration-500"
              style={{ width: `${Math.min(100, result.confidence * 100)}%` }}
            />
          </div>
        </div>

        <div className="grid grid-cols-2 gap-3 border-t border-slate-800 pt-4 text-xs">
          <div className="flex items-center gap-2 text-slate-400">
            <FileImage className="h-4 w-4 shrink-0 text-slate-500" />
            <span className="truncate">{result.filename}</span>
          </div>
          <div className="flex items-center justify-end gap-2 text-slate-400">
            <Cpu className="h-4 w-4 shrink-0 text-slate-500" />
            <span>{result.model_version}</span>
          </div>
        </div>
      </div>
    </div>
  );
}