export type ShortenResponse = {
  code: string;
  short_url: string;
  long_url: string;
  existed: boolean;
};

type ErrorResponse = { error: string };

/**
 * 调用后端 /api/shorten 生成短链。
 * 任何非 2xx 响应或包含 error 字段时抛出可读异常,交由调用方决定如何反馈。
 */
export async function shorten(url: string): Promise<ShortenResponse> {
  const res = await fetch("/api/shorten", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ url }),
  });

  let payload: ShortenResponse | ErrorResponse | null = null;
  try {
    payload = (await res.json()) as ShortenResponse | ErrorResponse;
  } catch {
    /* ignore parse error; will fall through to status check */
  }

  if (!res.ok || !payload || "error" in payload) {
    const message =
      payload && "error" in payload ? payload.error : `request failed: ${res.status}`;
    throw new Error(message);
  }
  return payload;
}
