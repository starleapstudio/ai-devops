"use client";

import Link from "next/link";
import type { ReactNode } from "react";

const HASH_RE = /(^|[^A-Za-z0-9_])#(\d+)\b/g;

/** Renders plain text with #123 → work item links. Does not change work-item state. */
export function HashText({
  text,
  projectKey,
}: {
  text: string;
  projectKey: string;
}) {
  if (!text) {
    return null;
  }
  const nodes: ReactNode[] = [];
  let last = 0;
  let m: RegExpExecArray | null;
  const re = new RegExp(HASH_RE);
  while ((m = re.exec(text)) !== null) {
    const prefix = m[1] || "";
    const id = m[2];
    const start = m.index;
    if (start > last) {
      nodes.push(text.slice(last, start));
    }
    if (prefix) {
      nodes.push(prefix);
    }
    nodes.push(
      <Link key={`${start}-${id}`} href={`/p/${projectKey}/boards/${id}`}>
        #{id}
      </Link>,
    );
    last = start + m[0].length;
  }
  if (last < text.length) {
    nodes.push(text.slice(last));
  }
  return <span style={{ whiteSpace: "pre-wrap" }}>{nodes}</span>;
}
