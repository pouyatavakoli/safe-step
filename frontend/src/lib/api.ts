import { noteAnswer } from "./saved";

export type ApiErrorCode =
  | "invalid"
  | "unauthenticated"
  | "not_allowed"
  | "not_found"
  | "conflict"
  | "too_large"
  | "too_many_attempts"
  | "email_not_verified"
  | "network"
  | "internal";

const codeByStatus: Record<number, ApiErrorCode> = {
  400: "invalid",
  401: "unauthenticated",
  403: "not_allowed",
  404: "not_found",
  409: "conflict",
  413: "too_large",
  429: "too_many_attempts",
};

/** An error answer from the API, or `network` when no answer arrived. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: ApiErrorCode,
    message = code as string,
    /** Seconds to wait, from the Retry-After header. */
    readonly retryAfter?: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

type Method = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

/** A file goes as it is, with its own type. Everything else becomes JSON. */
function asSent(body: unknown): Pick<RequestInit, "headers" | "body"> {
  if (body === undefined) return {};
  if (body instanceof Blob) return { headers: { "Content-Type": body.type }, body };
  return { headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) };
}

async function request<T>(method: Method, path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`/api${path}`, {
      method,
      signal,
      credentials: "same-origin",
      ...asSent(body),
    });
  } catch (error) {
    if (signal?.aborted) throw error;
    throw new ApiError(0, "network");
  }

  if (!response.ok) throw await readError(response);
  if (method === "GET") noteAnswer(path, response.headers.get("X-Saved-At"));
  if (response.status === 204 || response.status === 202) return undefined as T;
  return (await response.json()) as T;
}

async function readError(response: Response): Promise<ApiError> {
  const fallback = codeByStatus[response.status] ?? "internal";
  const retry = Number(response.headers.get("Retry-After")) || undefined;
  try {
    const { error } = (await response.json()) as { error: { code?: string; message?: string } };
    const code = error.code === "email_not_verified" ? error.code : fallback;
    return new ApiError(response.status, code, error.message, retry);
  } catch {
    return new ApiError(response.status, fallback, undefined, retry);
  }
}

export const api = {
  get: <T>(path: string, signal?: AbortSignal) => request<T>("GET", path, undefined, signal),
  post: <T = void>(path: string, body?: unknown) => request<T>("POST", path, body),
  put: <T = void>(path: string, body?: unknown) => request<T>("PUT", path, body),
  patch: <T = void>(path: string, body?: unknown) => request<T>("PATCH", path, body),
  /** Sends a file, such as a picture, as the whole body. */
  upload: <T>(path: string, file: Blob, signal?: AbortSignal) => request<T>("POST", path, file, signal),
  delete: <T = void>(path: string) => request<T>("DELETE", path),
};
