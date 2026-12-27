import { request } from "./client";

export interface UpdateCheckResult {
  has_update: boolean;
  current_version: string;
  latest_version: string;
  note?: string;
  nightly: boolean;
  track: string;
}

/**
 * Check for updates
 * Nightly detection is handled automatically by the server
 * (channel == npm and version is a commit hash)
 */
export async function checkForUpdates(
  showPreRelease = false,
): Promise<UpdateCheckResult | null> {
  const query = new URLSearchParams({
    showPre: String(showPreRelease),
  });
  const result = await request<UpdateCheckResult>(
    `/update/check?${query.toString()}`,
  );
  return result.data ?? null;
}
