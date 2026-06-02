const STORAGE_KEY = "shortlink.history.v1";
const MAX_ITEMS = 30;

export type HistoryItem = {
  code: string;
  shortUrl: string;
  longUrl: string;
  createdAt: number;
};

export function loadHistory(): HistoryItem[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as unknown;
    return Array.isArray(parsed) ? (parsed as HistoryItem[]) : [];
  } catch {
    return [];
  }
}

function persist(items: HistoryItem[]): HistoryItem[] {
  const next = items.slice(0, MAX_ITEMS);
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
  } catch {
    /* quota or private mode — silently ignore, UI 状态仍然可用 */
  }
  return next;
}

/**
 * 把新项放到列表最前;若 code 重复则提升到首位,不产生重复条目。
 */
export function pushHistory(item: HistoryItem, current: HistoryItem[]): HistoryItem[] {
  return persist([item, ...current.filter((it) => it.code !== item.code)]);
}

export function clearHistory(): HistoryItem[] {
  try {
    localStorage.removeItem(STORAGE_KEY);
  } catch {
    /* ignore */
  }
  return [];
}
