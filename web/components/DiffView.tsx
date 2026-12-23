"use client";

import hljs from "highlight.js/lib/common";
import "highlight.js/styles/github-dark.css";
import { detectLanguage } from "@/components/CodeHighlight";
import { useMemo } from "react";

function escapeHtml(s: string): string {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

function highlightLine(code: string, language: string): string {
  if (!code) return "";
  try {
    if (language && language !== "plaintext" && hljs.getLanguage(language)) {
      return hljs.highlight(code, { language, ignoreIllegals: true }).value;
    }
    return escapeHtml(code);
  } catch {
    return escapeHtml(code);
  }
}

function fileFromHeader(line: string): string {
  // +++ b/path or --- a/path
  const m = line.match(/^[+-]{3} [ab]\/(.+)$/);
  if (m) return m[1];
  const git = line.match(/^diff --git a\/(.+) b\/(.+)$/);
  return git ? git[2] : "";
}

export function DiffView({ diff, maxHeight = 560 }: { diff: string; maxHeight?: number }) {
  const html = useMemo(() => {
    const lines = (diff || "").split("\n");
    let language = "plaintext";
    const out: string[] = [];
    for (const line of lines) {
      if (
        line.startsWith("diff --git ") ||
        line.startsWith("index ") ||
        line.startsWith("--- ") ||
        line.startsWith("+++ ") ||
        line.startsWith("new file") ||
        line.startsWith("deleted file") ||
        line.startsWith("similarity ") ||
        line.startsWith("rename ")
      ) {
        const path = fileFromHeader(line);
        if (path) language = detectLanguage(path);
        out.push(
          `<div style="color:#8b949e;white-space:pre">${escapeHtml(line)}</div>`,
        );
        continue;
      }
      if (line.startsWith("@@")) {
        out.push(
          `<div style="color:#79c0ff;white-space:pre">${escapeHtml(line)}</div>`,
        );
        continue;
      }
      if (line.startsWith("+")) {
        out.push(
          `<div style="background:rgba(46,160,67,.18);white-space:pre"><span style="color:#3fb950">+</span>${highlightLine(line.slice(1), language)}</div>`,
        );
        continue;
      }
      if (line.startsWith("-")) {
        out.push(
          `<div style="background:rgba(248,81,73,.18);white-space:pre"><span style="color:#f85149">-</span>${highlightLine(line.slice(1), language)}</div>`,
        );
        continue;
      }
      const body = line.startsWith(" ") ? line.slice(1) : line;
      const prefix = line.startsWith(" ") ? " " : "";
      out.push(
        `<div style="white-space:pre">${escapeHtml(prefix)}${highlightLine(body, language)}</div>`,
      );
    }
    return out.join("");
  }, [diff]);

  return (
    <pre
      style={{
        background: "#0d1117",
        color: "#e6edf3",
        padding: 12,
        borderRadius: 6,
        overflow: "auto",
        maxHeight,
        margin: 0,
        fontSize: 12,
        fontFamily:
          "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
      }}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
