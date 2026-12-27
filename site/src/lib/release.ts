export const REPO = 'https://github.com/KeremKalyoncu/ozevpn';
export const LATEST = `${REPO}/releases/latest`;

export type ReleaseFile = { name: string; size: number; hashed: boolean };
export type Release = { version: string; date: string; windows: string; android: string; files: ReleaseFile[] };

const isRecord = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null;

/** Reads GitHub's "latest release" answer; null when it does not look like one. */
export function parseRelease(data: unknown): Release | null {
  if (!isRecord(data) || typeof data.tag_name !== 'string') return null;
  const assets = Array.isArray(data.assets) ? data.assets.filter(isRecord) : [];
  const link = (name: string) => {
    const url = assets.find((asset) => asset.name === name)?.browser_download_url;
    return typeof url === 'string' && url.startsWith(`${REPO}/releases/`) ? url : LATEST;
  };
  return {
    version: data.tag_name,
    date: typeof data.published_at === 'string' ? data.published_at : '',
    // Only the full build ships the engines; OzeVPN-core.exe alone cannot connect.
    windows: link('OzeVPN.exe'),
    android: link('OzeVPN-Android-arm64.apk'),
    files: assets.map((asset) => ({
      name: String(asset.name),
      size: Number(asset.size) || 0,
      hashed: typeof asset.digest === 'string' && asset.digest.startsWith('sha256:'),
    })),
  };
}
