import { request, type ApiResponse } from "./client";

/**
 * 加载资源
 */
export async function loadResource(paths: string[]): Promise<ApiResponse> {
  return request("/resource/load", {
    method: "POST",
    body: JSON.stringify({ paths }),
  });
}
