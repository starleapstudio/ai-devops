export class ApiError extends Error {
  status: number;
  body: unknown;

  constructor(status: number, message: string, body?: unknown) {
    super(message);
    this.status = status;
    this.body = body;
  }
}

async function parseError(res: Response): Promise<ApiError> {
  let body: unknown;
  let message = `API ${res.status}`;
  try {
    body = await res.json();
    if (
      body &&
      typeof body === "object" &&
      "error" in body &&
      typeof (body as { error: unknown }).error === "string"
    ) {
      message = (body as { error: string }).error;
    }
  } catch {
    /* ignore */
  }
  return new ApiError(res.status, message, body);
}

export async function apiGet<T = unknown>(path: string): Promise<T> {
  const res = await fetch(path, {
    credentials: "include",
    headers: { Accept: "application/json" },
  });
  if (!res.ok) {
    throw await parseError(res);
  }
  return res.json() as Promise<T>;
}

export async function apiSend<T = unknown>(
  path: string,
  method: string,
  body?: unknown,
): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: "include",
    headers: {
      Accept: "application/json",
      "Content-Type": "application/json",
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    throw await parseError(res);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return res.json() as Promise<T>;
}

export type User = {
  id: number;
  username: string;
  email: string;
  displayName: string;
  createdAt: string;
  updatedAt: string;
};

export type Project = {
  id: number;
  key: string;
  name: string;
  description: string;
  createdAt: string;
  myRole?: string;
};

export type Member = {
  userId: number;
  username: string;
  displayName: string;
  email: string;
  role: string;
};

export type PAT = {
  id: number;
  name: string;
  tokenPrefix: string;
  scopes: string[];
  expiresAt?: string;
  lastUsedAt?: string;
  createdAt: string;
};

export type CreatedPAT = PAT & { token: string };
