import type { StatusSnapshot } from "@/types/api";

import { request } from "./client";

/**
 * 获取 MaaDebugger 版本
 */
export async function getMaaDebuggerInfos(): Promise<Record<string, string>> {
  const result = await request<Record<string, string>>("/internal/all");
  return result.data ?? {};
}

/**
 * 获取 MaaFW 版本
 */
export async function getMaaFrameworkVersion(): Promise<string> {
  const result = await request<string>("/internal/framework/version");
  return result.data ?? "unknown";
}

/**
 * 获取当前频道
 */
export async function getChannel(): Promise<string> {
  const result = await request<string>("/internal/channel");
  return result.data ?? "github";
}

/**
 * 获取当前状态
 */
export async function getStatusSnapshot(): Promise<StatusSnapshot | null> {
  const result = await request<StatusSnapshot>("/internal/status");
  return result.data ?? null;
}
