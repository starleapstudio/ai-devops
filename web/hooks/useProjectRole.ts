"use client";

import { ApiError, apiGet, type Project } from "@/lib/api/client";
import { canWrite } from "@/lib/format";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

export function useProjectRole(projectKey: string) {
  const router = useRouter();
  const [role, setRole] = useState("");
  useEffect(() => {
    let cancelled = false;
    void apiGet<Project>(`/api/v1/projects/${projectKey}`)
      .then((p) => {
        if (!cancelled) setRole(p.myRole || "");
      })
      .catch((e) => {
        if (e instanceof ApiError && e.status === 401) {
          router.replace("/login");
        }
      });
    return () => {
      cancelled = true;
    };
  }, [projectKey, router]);
  return { role, writable: canWrite(role) };
}
