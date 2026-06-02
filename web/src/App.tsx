import { useEffect, useMemo, useState, type FormEvent } from "react";
import {
  Banner,
  Button,
  ClipboardText,
  Empty,
  Input,
  LayerCard,
  Table,
  Text,
  useKumoToastManager,
} from "@cloudflare/kumo";
import {
  ArrowRight,
  ArrowSquareOut,
  ClockCounterClockwise,
  LinkSimple,
  Trash,
} from "@phosphor-icons/react";
import { shorten } from "./lib/api";
import {
  clearHistory,
  loadHistory,
  pushHistory,
  type HistoryItem,
} from "./lib/history";

export function App() {
  const [url, setUrl] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [latest, setLatest] = useState<HistoryItem | null>(null);
  const [history, setHistory] = useState<HistoryItem[]>([]);
  const toasts = useKumoToastManager();

  useEffect(() => {
    setHistory(loadHistory());
  }, []);

  const canSubmit = useMemo(() => url.trim().length > 0 && !submitting, [url, submitting]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const value = url.trim();
    if (!value) return;

    setSubmitting(true);
    setErrorMessage(null);
    try {
      const data = await shorten(value);
      const item: HistoryItem = {
        code: data.code,
        shortUrl: data.short_url,
        longUrl: data.long_url,
        createdAt: Date.now(),
      };
      setLatest(item);
      setHistory((prev) => pushHistory(item, prev));
      setUrl("");
      toasts.add(
        data.existed
          ? {
              variant: "info",
              title: "已有同链短码",
              description: "返回了此前生成的短链",
            }
          : {
              variant: "success",
              title: "短链已生成",
              description: data.short_url,
            },
      );
    } catch (err) {
      setErrorMessage(err instanceof Error ? err.message : "请求失败");
    } finally {
      setSubmitting(false);
    }
  }

  function handleClearHistory() {
    setHistory(clearHistory());
    setLatest(null);
  }

  return (
    <div className="min-h-full bg-kumo-canvas text-kumo-default">
      <main className="mx-auto flex max-w-2xl flex-col gap-6 px-5 py-10 sm:py-14">
        <Header />

        <LayerCard className="p-5">
          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            {errorMessage && (
              <Banner variant="error" title="无法生成短链" description={errorMessage} />
            )}
            <Input
              label="长链接"
              description="支持 http / https,粘贴你想缩短的完整 URL"
              placeholder="https://example.com/some/very/long/path?q=1"
              value={url}
              onChange={(event) => setUrl(event.target.value)}
              disabled={submitting}
              autoFocus
              autoComplete="off"
              spellCheck={false}
              type="url"
              required
            />
            <div className="flex justify-end">
              <Button
                type="submit"
                variant="primary"
                icon={ArrowRight}
                loading={submitting}
                disabled={!canSubmit}
              >
                生成短链
              </Button>
            </div>
          </form>
        </LayerCard>

        {latest && <ResultCard item={latest} />}

        <HistorySection history={history} onClear={handleClearHistory} />

        <Footer />
      </main>
    </div>
  );
}

function Header() {
  return (
    <header className="flex items-center gap-3">
      <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-kumo-base ring ring-kumo-hairline">
        <LinkSimple size={20} weight="bold" className="text-kumo-default" />
      </div>
      <div className="flex flex-col">
        <Text variant="heading2" as="h1">
          Shortlink
        </Text>
        <Text variant="secondary" size="sm">
          自托管短链服务 · Go + bbolt
        </Text>
      </div>
    </header>
  );
}

function ResultCard({ item }: { item: HistoryItem }) {
  return (
    <LayerCard>
      <LayerCard.Secondary className="flex items-center gap-2 px-5 py-3">
        <LinkSimple size={14} aria-hidden />
        <Text variant="secondary" size="sm">
          最近一次生成
        </Text>
      </LayerCard.Secondary>
      <LayerCard.Primary className="flex flex-col gap-3 p-5">
        <ClipboardText
          text={item.shortUrl}
          tooltip={{ text: "复制短链", copiedText: "已复制" }}
        />
        <div className="flex items-start gap-2">
          <span className="shrink-0 text-sm text-kumo-subtle">指向</span>
          <span className="min-w-0 flex-1 truncate text-sm text-kumo-default">
            {item.longUrl}
          </span>
          <a
            href={item.shortUrl}
            target="_blank"
            rel="noreferrer"
            aria-label="在新标签打开短链"
            className="shrink-0 text-kumo-subtle hover:text-kumo-default"
          >
            <ArrowSquareOut size={16} />
          </a>
        </div>
      </LayerCard.Primary>
    </LayerCard>
  );
}

function HistorySection({
  history,
  onClear,
}: {
  history: HistoryItem[];
  onClear: () => void;
}) {
  return (
    <section className="flex flex-col gap-3">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <ClockCounterClockwise size={16} className="text-kumo-subtle" aria-hidden />
          <Text variant="heading3" as="h2">
            最近记录
          </Text>
          <Text variant="secondary" size="sm">
            仅保存在本设备 · 最多 30 条
          </Text>
        </div>
        {history.length > 0 && (
          <Button variant="ghost" size="sm" icon={Trash} onClick={onClear}>
            清空
          </Button>
        )}
      </div>

      {history.length === 0 ? (
        <LayerCard className="px-5 py-10">
          <Empty
            title="还没有生成过短链"
            description="在上方表单粘贴一个长链接,试试看效果"
          />
        </LayerCard>
      ) : (
        <LayerCard className="overflow-hidden">
          <Table>
            <Table.Header>
              <Table.Row>
                <Table.Head>短码</Table.Head>
                <Table.Head>原始链接</Table.Head>
                <Table.Head>时间</Table.Head>
                <Table.Head className="text-right">操作</Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {history.map((item) => (
                <Table.Row key={item.code}>
                  <Table.Cell>
                    <a
                      href={item.shortUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="font-mono text-kumo-link hover:underline"
                    >
                      {item.code}
                    </a>
                  </Table.Cell>
                  <Table.Cell>
                    <Text size="sm" truncate as="span">
                      {item.longUrl}
                    </Text>
                  </Table.Cell>
                  <Table.Cell>
                    <Text variant="secondary" size="sm">
                      {formatTime(item.createdAt)}
                    </Text>
                  </Table.Cell>
                  <Table.Cell className="text-right">
                    <ClipboardText
                      text={item.shortUrl}
                      size="sm"
                      tooltip={{ text: "复制短链", copiedText: "已复制" }}
                    />
                  </Table.Cell>
                </Table.Row>
              ))}
            </Table.Body>
          </Table>
        </LayerCard>
      )}
    </section>
  );
}

function Footer() {
  return (
    <footer className="pt-2">
      <Text variant="secondary" size="sm">
        算法 · 自增 ID + 盐值混淆 + Base62 ·
        <a
          href="https://github.com/etcd-io/bbolt"
          target="_blank"
          rel="noreferrer"
          className="ml-1 text-kumo-link hover:underline"
        >
          bbolt
        </a>{" "}
        持久化
      </Text>
    </footer>
  );
}

const TIME_FORMATTER = new Intl.DateTimeFormat("zh-CN", {
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
});

function formatTime(ts: number): string {
  return TIME_FORMATTER.format(new Date(ts));
}
