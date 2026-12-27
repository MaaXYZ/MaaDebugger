import { request, type ApiResponse } from "./client";

/**
 * 校验路径是否存在
 */
export async function checkPathExists(
  path: string,
  pathType?: "file" | "dir",
): Promise<ApiResponse<{ exists: boolean; msg: string }>> {
  return request<{ exists: boolean; msg: string }>("/path/exists", {
    method: "POST",
    body: JSON.stringify({ path, type: pathType }),
  });
}
