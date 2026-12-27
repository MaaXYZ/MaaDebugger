export interface ApiResponse<T = unknown> {
  succeed: boolean;
  msg: string;
  data?: T;
}

/**
 * API 基础 URL
 * 开发模式下 Vite proxy 会转发 /api → 后端
 * 生产模式下同源
 */
export const BASE_URL = "/api";

const REQUEST_TIMEOUT_MS = 10000;

function isApiResponse<T>(value: unknown): value is ApiResponse<T> {
  if (!value || typeof value !== "object") return false;
  const obj = value as Record<string, unknown>;
  return typeof obj.succeed === "boolean" && typeof obj.msg === "string";
}

function extractMessage(payload: unknown, fallback: string): string {
  if (typeof payload === "string" && payload.trim()) {
    return payload;
  }
  if (payload && typeof payload === "object") {
    const maybeMsg = (payload as Record<string, unknown>).msg;
    if (typeof maybeMsg === "string" && maybeMsg.trim()) {
      return maybeMsg;
    }
  }
  return fallback;
}

/**
 * 通用 HTTP 请求封装
 */
export async function request<T>(
  path: string,
  options: RequestInit = {},
): Promise<ApiResponse<T>> {
  const url = `${BASE_URL}${path}`;
  const timeoutController = new AbortController();
  const timeoutId = setTimeout(() => {
    timeoutController.abort(
      new DOMException("Request timeout", "TimeoutError"),
    );
  }, REQUEST_TIMEOUT_MS);

  let externalAbortHandler: (() => void) | null = null;
  if (options.signal) {
    if (options.signal.aborted) {
      timeoutController.abort(options.signal.reason);
    } else {
      externalAbortHandler = () =>
        timeoutController.abort(options.signal?.reason);
      options.signal.addEventListener("abort", externalAbortHandler, {
        once: true,
      });
    }
  }

  try {
    const response = await fetch(url, {
      headers: {
        "Content-Type": "application/json",
        ...options.headers,
      },
      ...options,
      signal: timeoutController.signal,
    });

    const contentType = response.headers.get("content-type") ?? "";
    const isJson = contentType.includes("application/json");

    if (!response.ok) {
      let payload: unknown = null;
      if (response.status !== 204) {
        payload = isJson ? await response.json() : await response.text();
      }
      return {
        succeed: false,
        msg: extractMessage(
          payload,
          `HTTP ${response.status} ${response.statusText}`,
        ),
        data: undefined,
      };
    }

    if (response.status === 204) {
      return {
        succeed: true,
        msg: "ok",
        data: undefined,
      };
    }

    if (!isJson) {
      const text = await response.text();
      return {
        succeed: false,
        msg: extractMessage(
          text,
          `Unexpected response content-type: ${contentType || "unknown"}`,
        ),
        data: undefined,
      };
    }

    const payload = (await response.json()) as unknown;
    if (isApiResponse<T>(payload)) {
      return payload;
    }

    return {
      succeed: true,
      msg: "ok",
      data: payload as T,
    };
  } catch (err) {
    const isAborted = err instanceof DOMException && err.name === "AbortError";
    const isTimeout =
      timeoutController.signal.aborted && !options.signal?.aborted;

    return {
      succeed: false,
      msg: isAborted
        ? isTimeout
          ? "Request timeout"
          : "Request aborted"
        : err instanceof Error
          ? err.message
          : "Network error",
      data: undefined,
    };
  } finally {
    clearTimeout(timeoutId);
    if (options.signal && externalAbortHandler) {
      options.signal.removeEventListener("abort", externalAbortHandler);
    }
  }
}
