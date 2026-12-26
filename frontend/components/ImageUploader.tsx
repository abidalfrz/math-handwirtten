"use client";

import { useRef, useState } from "react";
import { UploadCloud, Sparkles, X } from "lucide-react";

interface ImageUploaderProps {
  onPredict: (file: File) => void;
  loading: boolean;
}

export default function ImageUploader({
  onPredict,
  loading,
}: ImageUploaderProps) {
  const inputRef = useRef<HTMLInputElement | null>(null);
  const [file, setFile] = useState<File | null>(null);
  const [preview, setPreview] = useState<string | null>(null);
  const [isDragging, setIsDragging] = useState(false);

  const selectFile = (selected: File | undefined) => {
    if (!selected || !selected.type.startsWith("image/")) return;
    setFile(selected);
    setPreview(URL.createObjectURL(selected));
  };

  const clearFile = () => {
    if (preview) URL.revokeObjectURL(preview);
    setFile(null);
    setPreview(null);
    if (inputRef.current) inputRef.current.value = "";
  };

  return (
    <div className="space-y-4">
      <div
        onClick={() => !preview && inputRef.current?.click()}
        onDragOver={(e) => {
          e.preventDefault();
          setIsDragging(true);
        }}
        onDragLeave={() => setIsDragging(false)}
        onDrop={(e) => {
          e.preventDefault();
          setIsDragging(false);
          selectFile(e.dataTransfer.files[0]);
        }}
        className={`relative flex h-72 w-full flex-col items-center justify-center overflow-hidden rounded-2xl border-2 border-dashed transition sm:h-80 ${
          isDragging
            ? "border-indigo-400 bg-indigo-500/10"
            : "border-slate-700 bg-slate-900/60 hover:border-slate-500"
        } ${!preview ? "cursor-pointer" : ""}`}
      >
        <input
          ref={inputRef}
          type="file"
          accept="image/*"
          className="hidden"
          onChange={(e) => selectFile(e.target.files?.[0])}
        />

        {preview ? (
          <>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img
              src={preview}
              alt="Preview"
              className="h-full w-full object-contain bg-white p-4"
            />
            <button
              type="button"
              onClick={clearFile}
              className="absolute right-3 top-3 rounded-full bg-slate-900/80 p-1.5 text-slate-200 transition hover:bg-rose-500 hover:text-white"
            >
              <X className="h-4 w-4" />
            </button>
          </>
        ) : (
          <div className="flex flex-col items-center px-6 text-center">
            <div className="mb-3 rounded-2xl bg-slate-800 p-3 text-indigo-400">
              <UploadCloud className="h-7 w-7" />
            </div>
            <p className="text-sm font-medium text-slate-200">
              Click to upload or drag & drop
            </p>
            <p className="mt-1 text-xs text-slate-400">
              PNG, JPG, or WEBP (max. 5 MB)
            </p>
          </div>
        )}
      </div>

      <button
        type="button"
        onClick={() => file && onPredict(file)}
        disabled={!file || loading}
        className="flex w-full items-center justify-center gap-2 rounded-xl bg-indigo-500 px-5 py-3 text-sm font-semibold text-white shadow-lg shadow-indigo-500/25 transition hover:bg-indigo-400 disabled:cursor-not-allowed disabled:opacity-50"
      >
        <Sparkles className="h-4 w-4" />
        {loading ? "Analyzing..." : "Predict Uploaded Image"}
      </button>
    </div>
  );
}