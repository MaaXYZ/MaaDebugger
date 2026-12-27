import { request } from "./client";

/**
 * 获取所有配置
 */
export async function getAllConfig(): Promise<Record<string, unknown>> {
  const result = await request<Record<string, unknown>>("/config");
  return (result.data ?? {}) as Record<string, unknown>;
}

/**
 * 获取某个 store 的配置
 */
export async function getStoreConfig<T = unknown>(
  key: string,
): Promise<T | null> {
  const result = await request<T>(`/config/${key}`);
  return result.data ?? null;
}

/**
 * 保存某个 store 的配置
 */
export async function saveStoreConfig(
  key: string,
  value: unknown,
): Promise<void> {
  await request(`/config/${key}`, {
    method: "PUT",
    body: JSON.stringify(value),
  });
}
