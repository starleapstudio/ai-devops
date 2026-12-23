"use client";

import { HashText } from "@/components/HashText";
import type { ReactNode } from "react";

const INLINE =
  /(`[^`]+`|\*\*[^*]+\*\*|__[^_]+__|\[[^\]]+\]\([^)]+\))/g;

function safeHref(href: string): string | null {
  const t = href.trim();
  if (t.startsWith("/") || t.startsWith("#")) return t;
  if (/^https?:\/\//i.test(t)) return t;
  return null;
}

function Inline({ text, projectKey }: { text: string; projectKey: string }) {
  const nodes: ReactNode[] = [];
  let last = 0;
  let m: RegExpExecArray | null;
  const re = new RegExp(INLINE);
  while ((m = re.exec(text)) !== null) {
    if (m.index > last) {
      nodes.push(
        <HashText key={`t-${last}`} text={text.slice(last, m.index)} projectKey={projectKey} />,
      );
    }
    const tok = m[0];
    if (tok.startsWith("`")) {
      nodes.push(
        <code
          key={`c-${m.index}`}
          style={{
            background: "#f0f0f0",
            padding: "0 4px",
            borderRadius: 4,
            fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
          }}
        >
          {tok.slice(1, -1)}
        </code>,
      );
    } else if (tok.startsWith("**") || tok.startsWith("__")) {
      nodes.push(
        <strong key={`b-${m.index}`}>
          <HashText text={tok.slice(2, -2)} projectKey={projectKey} />
        </strong>,
      );
    } else {
      const lm = tok.match(/^\[([^\]]+)\]\(([^)]+)\)$/);
      const href = lm ? safeHref(lm[2]) : null;
      if (lm && href) {
        nodes.push(
          <a key={`a-${m.index}`} href={href} target={href.startsWith("http") ? "_blank" : undefined} rel="noreferrer">
            {lm[1]}
          </a>,
        );
      } else {
        nodes.push(<HashText key={`x-${m.index}`} text={tok} projectKey={projectKey} />);
      }
    }
    last = m.index + tok.length;
  }
  if (last < text.length) {
    nodes.push(<HashText key={`e-${last}`} text={text.slice(last)} projectKey={projectKey} />);
  }
  return <>{nodes}</>;
}

/** Minimal Markdown: headings, lists, fenced code, inline code/bold/links, plus #id links. */
export function MarkdownText({
  text,
  projectKey,
}: {
  text: string;
  projectKey: string;
}) {
  if (!text) return null;
  const parts = text.split(/(```[\s\S]*?```)/g);
  const blocks: ReactNode[] = [];
  parts.forEach((part, i) => {
    if (part.startsWith("```") && part.endsWith("```")) {
      const inner = part.slice(3, -3).replace(/^[a-zA-Z0-9_-]*\n/, "");
      blocks.push(
        <pre
          key={`f-${i}`}
          style={{
            background: "#0d1117",
            color: "#e6edf3",
            padding: 12,
            borderRadius: 6,
            overflow: "auto",
          }}
        >
          {inner}
        </pre>,
      );
      return;
    }
    const lines = part.split("\n");
    let list: string[] = [];
    const flushList = (key: string) => {
      if (!list.length) return;
      blocks.push(
        <ul key={key} style={{ margin: "8px 0", paddingLeft: 20 }}>
          {list.map((item, j) => (
            <li key={j}>
              <Inline text={item} projectKey={projectKey} />
            </li>
          ))}
        </ul>,
      );
      list = [];
    };
    lines.forEach((line, j) => {
      const li = line.match(/^\s*[-*]\s+(.*)$/);
      if (li) {
        list.push(li[1]);
        return;
      }
      flushList(`ul-${i}-${j}`);
      if (!line.trim()) {
        blocks.push(<div key={`sp-${i}-${j}`} style={{ height: 8 }} />);
        return;
      }
      const h = line.match(/^(#{1,3})\s+(.*)$/);
      if (h) {
        const Tag = (`h${h[1].length + 2}` as "h3" | "h4" | "h5");
        blocks.push(
          <Tag key={`h-${i}-${j}`} style={{ margin: "12px 0 4px" }}>
            <Inline text={h[2]} projectKey={projectKey} />
          </Tag>,
        );
        return;
      }
      blocks.push(
        <p key={`p-${i}-${j}`} style={{ margin: "4px 0" }}>
          <Inline text={line} projectKey={projectKey} />
        </p>,
      );
    });
    flushList(`ul-${i}-end`);
  });
  return <div>{blocks}</div>;
}
