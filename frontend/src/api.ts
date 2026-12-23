export class APIError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;

    this.name = "API Error";
  }
}

const BASE_URL = "http://localhost:8000";

export type ErrorBody = { error: string; code: string };

export async function apiFetch<T>(path: string): Promise<T> {
  const response = await fetch(BASE_URL + path);
  if (response.ok) {
    return await response.json();
  }
  let body: ErrorBody | null = null;
  try {
    body = await response.json();
  } catch {} // Body wasn't JSON, so use the fallbacks below
  throw new APIError(
    response.status,
    body?.code ?? "UNKNOWN",
    body?.error ?? "Something went wrong",
  );
}
