/**
 * Client HTTP unique de l'application : tous les appels à l'API passent par apiFetch.
 */

export const API_URL: string = process.env.EXPO_PUBLIC_API_URL ?? "http://localhost:8080";

/** Erreur levée pour toute réponse HTTP non-2xx. `message` = champ `error` du corps JSON. */
export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

export type HttpMethod = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

export interface ApiFetchOptions {
  method?: HttpMethod;
  /** Corps sérialisé en JSON (Content-Type: application/json). */
  body?: unknown;
  headers?: Record<string, string>;
  signal?: AbortSignal;
}

function isErrorBody(value: unknown): value is { error: string } {
  return (
    typeof value === "object" &&
    value !== null &&
    "error" in value &&
    typeof (value as { error: unknown }).error === "string"
  );
}

async function readJson(response: Response): Promise<unknown> {
  const text = await response.text();
  if (text === "") {
    return undefined;
  }
  try {
    return JSON.parse(text) as unknown;
  } catch {
    return undefined;
  }
}

/**
 * Appelle l'API (`path` commence par "/", ex. "/products").
 * - 2xx : renvoie le corps JSON typé `T` (undefined pour 204 ou corps vide) ;
 * - non-2xx : lance une ApiError {status, message}.
 */
export async function apiFetch<T>(path: string, options: ApiFetchOptions = {}): Promise<T> {
  const { method = "GET", body, headers, signal } = options;
  const finalHeaders: Record<string, string> = { Accept: "application/json", ...headers };
  if (body !== undefined) {
    finalHeaders["Content-Type"] = "application/json";
  }

  const response = await fetch(`${API_URL}${path}`, {
    method,
    headers: finalHeaders,
    body: body === undefined ? undefined : JSON.stringify(body),
    signal,
  });

  if (!response.ok) {
    const data = await readJson(response);
    const message = isErrorBody(data) ? data.error : `HTTP ${response.status}`;
    throw new ApiError(response.status, message);
  }

  if (response.status === 204) {
    return undefined as T;
  }
  return (await readJson(response)) as T;
}
