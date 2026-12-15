"use client";

import { ProjectShell } from "@/components/ProjectShell";
import { useParams } from "next/navigation";
import type { ReactNode } from "react";

export default function ProjectLayout({ children }: { children: ReactNode }) {
  const params = useParams<{ projectKey: string }>();
  return <ProjectShell projectKey={params.projectKey}>{children}</ProjectShell>;
}
