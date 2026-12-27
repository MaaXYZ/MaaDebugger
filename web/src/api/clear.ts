import { request, type ApiResponse } from "./client";

export async function clearCache(): Promise<ApiResponse> {
  return request("/clear/cache", { method: "POST" });
}
