"use client";

import hljs from "highlight.js/lib/common";
import "highlight.js/styles/github-dark.css";
import { useMemo } from "react";

const EXT_LANG: Record<string, string> = {
  ts: "typescript",
  tsx: "typescript",
  js: "javascript",
  jsx: "javascript",
  mjs: "javascript",
  cjs: "javascript",
  go: "go",
  py: "python",
  yml: "yaml",
  yaml: "yaml",
  json: "json",
  md: "markdown",
  sql: "sql",
  sh: "bash",
  bash: "bash",
  css: "css",
  html: "xml",
  xml: "xml",
  java: "java",
  rs: "rust",
  rb: "ruby",
  php: "php",
  c: "c",
  h: "c",
  cpp: "cpp",
  cc: "cpp",
  cs: "csharp",
  toml: "ini",
  ini: "ini",
  dockerfile: "dockerfile",
};

export function detectLanguage(path?: string, fallback = "plaintext"): string {
  if (!path) return fallback;
  const base = path.split("/").pop() || path;
  if (base.toLowerCase() === "dockerfile") return "dockerfile";
  const ext = base.includes(".") ? base.split(".").pop()!.toLowerCase() : "";
  return EXT_LANG[ext] || fallback;
}

function highlight(code: string, language: string): string {
  try {
    if (language && language !== "plaintext" && hljs.getLanguage(language)) {
      return hljs.highlight(code, { language, ignoreIllegals: true }).value;
    }
    return hljs.highlightAuto(code).value;
  } catch {
    return code
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;");
  }
}

export function CodeHighlight({
  code,
  language,
  filename,
  maxHeight,
}: {
  code: string;
  language?: string;
  filename?: string;
  maxHeight?: number;
}) {
  const lang = language || detectLanguage(filename);
  const html = useMemo(() => highlight(code || "", lang), [code, lang]);
  return (
    <pre
      style={{
        background: "#0d1117",
        color: "#e6edf3",
        padding: 16,
        borderRadius: 6,
        overflow: "auto",
        maxHeight,
        margin: 0,
        fontSize: 13,
        fontFamily:
          "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
      }}
    >
      <code
        className={`hljs language-${lang}`}
        dangerouslySetInnerHTML={{ __html: html }}
      />
    </pre>
  );
}
