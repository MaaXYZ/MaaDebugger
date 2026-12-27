import type { InterfaceParseResult } from "@/types/interface";

import { request, type ApiResponse } from "./client";

/**
 * 解析 interface 文件
 */
export async function parseInterface(
  path: string,
): Promise<ApiResponse<InterfaceParseResult>> {
  return request("/interface/parse", {
    method: "POST",
    body: JSON.stringify({ path }),
  });
}
