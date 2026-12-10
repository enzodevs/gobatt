import type { components } from "../../../api/schema.d.ts";

/** Every reason the API gives for an error, from the contract. Match on it, never on the message. */
export type ErrorCode = components["schemas"]["ErrorModel"]["code"];

/** A non-2xx API answer. Queries throw it instead of caching an error body as data. */
export class ApiError extends Error {
  readonly status: number;
  /** Missing when the answer is not the API's, such as a proxy's. */
  readonly code: ErrorCode | undefined;
  constructor(status: number, message: string, code?: ErrorCode) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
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
  const code =
    error && typeof error === "object" && "code" in error && typeof error.code === "string"
      ? (error.code as ErrorCode)
      : undefined;
  throw new ApiError(response.status, detail, code);
}

export const isStatus = (error: unknown, ...status: number[]) =>
  error instanceof ApiError && status.includes(error.status);

export const isCode = (error: unknown, ...code: ErrorCode[]) =>
  error instanceof ApiError && error.code !== undefined && code.includes(error.code);

/** Repeating a 4xx answer gives the same answer; network errors and 5xx get one more try. */
export const shouldRetry = (count: number, error: unknown) =>
  count < 1 && !(error instanceof ApiError && error.status < 500);
