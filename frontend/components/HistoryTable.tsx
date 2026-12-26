import { History, RefreshCw } from "lucide-react";
import type { Prediction } from "@/types/prediction";

interface HistoryTableProps {
  items: Prediction[];
  loading: boolean;
  onRefresh: () => void;
}

export default function HistoryTable({
  items,
  loading,
  onRefresh,
}: HistoryTableProps) {
  return (
    <section className="rounded-3xl border border-slate-800/80 bg-slate-900/60 p-6 backdrop-blur">
      <div className="mb-4 flex items-center justify-between">
        <div className="flex items-center gap-2.5">
          <History className="h-5 w-5 text-indigo-400" />
          <h2 className="text-base font-semibold text-white">
            Recent Predictions
          </h2>
        </div>

        <button
          type="button"
          onClick={onRefresh}
          disabled={loading}
          className="inline-flex items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-800/80 px-3 py-1.5 text-xs font-medium text-slate-300 transition hover:bg-slate-700 disabled:opacity-50"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
          Refresh
        </button>
      </div>

      {items.length === 0 ? (
        <p className="py-10 text-center text-sm text-slate-500">
          No predictions recorded in PostgreSQL yet.
        </p>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-800 text-xs uppercase tracking-wider text-slate-500">
              <tr>
                <th className="py-3 pr-4">ID</th>
                <th className="py-3 pr-4">Symbol</th>
                <th className="py-3 pr-4">Confidence</th>
                <th className="py-3 pr-4">Filename</th>
                <th className="py-3 pr-4">Model</th>
                <th className="py-3 text-right">Time</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {items.map((item) => (
                <tr
                  key={item.id}
                  className="transition hover:bg-slate-800/40"
                >
                  <td className="py-3 pr-4 font-mono text-xs text-slate-400">
                    #{item.id}
                  </td>
                  <td className="py-3 pr-4">
                    <span className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-indigo-500/15 font-bold text-indigo-300">
                      {item.predicted_label}
                    </span>
                  </td>
                  <td className="py-3 pr-4 font-medium text-slate-200">
                    {(item.confidence * 100).toFixed(2)}%
                  </td>
                  <td className="max-w-[180px] truncate py-3 pr-4 text-slate-400">
                    {item.filename}
                  </td>
                  <td className="py-3 pr-4">
                    <span className="rounded-md bg-slate-800 px-2 py-0.5 font-mono text-xs text-slate-300">
                      {item.model_version}
                    </span>
                  </td>
                  <td className="whitespace-nowrap py-3 text-right text-xs text-slate-500">
                    {new Date(item.created_at).toLocaleString()}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}