import { useEffect, useState } from "react";

/**
 * An error from the backend, carrying its status, code and message
 */
export class APIError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;

    this.name = "APIError";
  }
}

const BASE_URL = "http://localhost:8000";

export type ErrorBody = { error: string; code: string };

/**
 * Fetch from path and saves the parsed JSON as T
 * Throw API error if serverside error, otherwise throw its own error
 *
 * @param path
 * @returns
 */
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

/**
 * Fetches a path when the page loads, and changes
 * Returns data, loading and err, and resets all during each new fetch
 * @param path
 * @returns
 */
export function useFetch<T>(path: string) {
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [err, setErr] = useState<Error | null>(null);

  useEffect(() => {
    setData(null);
    setLoading(true);
    setErr(null);

    apiFetch<T>(path)
      .then((data) => setData(data))
      .catch((e) => {
        console.error(e);
        setErr(e);
      })
      .finally(() => setLoading(false));
  }, [path]);

  return { data, loading, err };
}
