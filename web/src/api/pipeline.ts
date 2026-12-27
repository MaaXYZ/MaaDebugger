import type { PipelineCheckResult } from "@/types/pipeline";

import { request, type ApiResponse } from "./client";

/**
 * 启动 Pipeline 检查
 */
export async function StartPipelineCheck(): Promise<ApiResponse<boolean>> {
  return request("/pipeline/start", { method: "POST" });
}

/**
 * 停止 Pipeline 检查
 */
export async function StopPipelineCheck(): Promise<ApiResponse<boolean>> {
  return request("/pipeline/stop", { method: "POST" });
}

/**
 * 手动触发一次 Pipeline 检查
 */
export async function DoPipelineCheck(): Promise<ApiResponse<PipelineCheckResult[]>> {
  return request("/pipeline/check", { method: "POST" });
}

/**
 * 获取 pipeline 检查结果
 */
export async function getPipelineCheckResult(): Promise<PipelineCheckResult[]> {
  const result = await request<PipelineCheckResult[]>("/pipeline/result");
  return Array.isArray(result.data) ? result.data : [];
}
