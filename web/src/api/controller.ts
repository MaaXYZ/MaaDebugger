import type {
  AdbDeviceInfo,
  Win32WindowInfo,
  ConnectControllerRequest,
  MethodItems,
} from "@/types/api";

import { request, type ApiResponse } from "./client";

/**
 * 检测 ADB 设备
 */
export async function detectAdbDevices(): Promise<AdbDeviceInfo[]> {
  const result = await request<AdbDeviceInfo[]>("/controller/detect/adb");
  if (!result.succeed) {
    throw new Error(result.msg || "Detect ADB failed");
  }
  return Array.isArray(result.data) ? result.data : [];
}

/**
 * 检测桌面窗口（Win32/Gamepad 共用）
 */
export async function detectDesktopWindows(
  classRegex?: string,
  windowRegex?: string,
): Promise<Win32WindowInfo[]> {
  const params = new URLSearchParams();
  if (classRegex) params.set("class_regex", classRegex);
  if (windowRegex) params.set("window_regex", windowRegex);
  const query = params.toString();
  const path = `/controller/detect/desktop${query ? `?${query}` : ""}`;
  const result = await request<Win32WindowInfo[]>(path);
  return result.data ?? [];
}

/**
 * 连接 Controller
 */
export async function connectController(
  params: ConnectControllerRequest,
): Promise<ApiResponse> {
  return request("/controller/connect", {
    method: "POST",
    body: JSON.stringify(params),
  });
}

/**
 * 断开 Controller
 */
export async function disconnectController(): Promise<ApiResponse> {
  return request("/controller/disconnect", {
    method: "POST",
  });
}

type ControllerMethodType =
  | "adb_screencap"
  | "adb_input"
  | "window_screencap"
  | "win32_input"
  | "gamepad_type";

export async function getControllerMethod(
  methodType: ControllerMethodType,
): Promise<ApiResponse<MethodItems[]>> {
  return request(`/controller/methods?method_type=${methodType}`, {
    method: "GET",
  });
}
