/** A non-2xx API answer. Queries throw it instead of caching an error body as data. */
export class ApiError extends Error {
  readonly status: number;
  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

type Result<T> = { data?: T; error?: unknown; response: Response };

/** Returns the data of a 2xx answer, or throws ApiError with the problem's detail. */
export function unwrap<T>({ data, error, response }: Result<T>): T {
  if (response.ok && error === undefined) return data as T;
  const detail =
    error && typeof error === "object" && "detail" in error && typeof error.detail === "string" && error.detail
      ? error.detail
      : response.statusText || `HTTP ${response.status}`;
  throw new ApiError(response.status, detail);
}

export const isStatus = (error: unknown, ...status: number[]) =>
  error instanceof ApiError && status.includes(error.status);

/** Repeating a 4xx answer gives the same answer; network errors and 5xx get one more try. */
export const shouldRetry = (count: number, error: unknown) =>
  count < 1 && !(error instanceof ApiError && error.status < 500);
