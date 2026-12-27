import type {
  NodeDataResponse,
  NodeDetailResponse,
  RecoDetailResponse,
  ActionDetailResponse,
} from "@/types/taskDetail";

import { BASE_URL, request, type ApiResponse } from "./client";

/**
 * 获取指定节点的最新详情（含 reco detail + action detail）
 */
export async function getNodeDetail(
  name: string,
): Promise<NodeDetailResponse | null> {
  const result = await request<NodeDetailResponse>(
    `/task/node/${encodeURIComponent(name)}`,
  );
  return result.data ?? null;
}

/**
 * 获取运行时节点原始定义
 */
export async function getNodeData(
  name: string,
  options: { recoId?: number | null; actionId?: number | null } = {},
): Promise<NodeDataResponse | null> {
  const params = new URLSearchParams();
  if (options.recoId != null) {
    params.set("reco_id", String(options.recoId));
  }
  if (options.actionId != null) {
    params.set("action_id", String(options.actionId));
  }
  const query = params.toString();
  const result = await request<NodeDataResponse>(
    `/task/node-data/${encodeURIComponent(name)}${query ? `?${query}` : ""}`,
  );
  return result.data ?? null;
}

/**
 * 通过 reco_id 获取识别详情
 */
export async function getRecoDetailById(
  recoId: number,
): Promise<RecoDetailResponse | null> {
  const result = await request<RecoDetailResponse>(`/task/reco/${recoId}`);
  return result.data ?? null;
}

/**
 * 通过 action_id 获取动作详情
 */
export async function getActionDetailById(
  actionId: number,
): Promise<ActionDetailResponse | null> {
  const result = await request<ActionDetailResponse>(
    `/task/action/${actionId}`,
  );
  return result.data ?? null;
}

export function getTaskImageUrl(imageId: string): string {
  return `${BASE_URL}/task/image/${encodeURIComponent(imageId)}`;
}

/**
 * 获取可运行节点列表
 */
export async function getTaskNodes(): Promise<string[]> {
  const result = await request<string[]>("/task/nodes");
  return Array.isArray(result.data) ? result.data : [];
}

/**
 * 运行任务
 */
export async function runTask(
  entry: string,
  pipelineOverride: Record<string, unknown> = {},
): Promise<ApiResponse> {
  return request("/task/run", {
    method: "POST",
    body: JSON.stringify({
      entry,
      pipeline_override: pipelineOverride,
    }),
  });
}

/**
 * 停止任务
 */
export async function stopTask(): Promise<ApiResponse> {
  return request("/task/stop", {
    method: "POST",
  });
}
