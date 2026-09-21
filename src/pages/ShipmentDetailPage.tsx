import { useEffect, useState, type ReactNode } from "react";
import { Link, useParams } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { getTierColor } from "../data/mockData";
import { fetchShipment, type ShipmentDetail } from "../lib/api";
import { formatDate } from "../lib/format";
import { getShipmentStatusVisual, SHIPMENT_STEPS } from "../lib/shipment";

function InfoRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex gap-3 py-2 text-sm">
      <dt className="w-20 shrink-0 text-gray-400">{label}</dt>
      <dd className="min-w-0 flex-1 break-words text-brand-ink">{children}</dd>
    </div>
  );
}

export default function ShipmentDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { user, isLoading: authLoading } = useAuth();

  const [shipment, setShipment] = useState<ShipmentDetail | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (!id || authLoading || !user) return;
    let cancelled = false;
    fetchShipment(id)
      .then((s) => !cancelled && setShipment(s))
      .catch((err) => !cancelled && setError(err instanceof Error ? err.message : "載入失敗"));
    return () => {
      cancelled = true;
    };
  }, [id, authLoading, user]);

  const copyTracking = async () => {
    if (!shipment?.tracking_number) return;
    try {
      await navigator.clipboard.writeText(shipment.tracking_number);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      // 不支援剪貼簿時就不提示
    }
  };

  const backLink = (
    <Link to="/box" className="mb-4 inline-block text-sm font-bold text-gray-500 hover:text-brand-ink">
      ‹ 回到賞品盒
    </Link>
  );

  if (!authLoading && !user) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-6">
        {backLink}
        <div className="flex flex-col items-center justify-center gap-2 rounded-xl bg-white py-16 text-gray-400 ring-1 ring-black/5">
          <span className="text-4xl">🔒</span>
          <p>請先登入查看寄送資訊</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-6">
        {backLink}
        <div className="flex flex-col items-center justify-center gap-2 rounded-xl bg-white py-16 text-gray-400 ring-1 ring-black/5">
          <span className="text-4xl">📭</span>
          <p>{error}</p>
        </div>
      </div>
    );
  }

  if (!shipment) {
    return (
      <div className="mx-auto max-w-2xl px-4 py-6">
        {backLink}
        <p className="py-10 text-center text-sm text-gray-400">載入中…</p>
      </div>
    );
  }

  const currentStep = Math.max(0, SHIPMENT_STEPS.indexOf(shipment.status));
  const stepTimes: Record<string, string | null> = {
    pending: shipment.created_at,
    shipped: shipment.shipped_at,
    delivered: shipment.delivered_at,
  };
  const statusVisual = getShipmentStatusVisual(shipment.status);

  return (
    <div className="mx-auto max-w-2xl px-4 py-6">
      {backLink}

      <div className="mb-4 flex flex-wrap items-baseline justify-between gap-2">
        <h1 className="text-xl font-black text-brand-ink">寄送詳情</h1>
        <span className={`text-sm font-black ${statusVisual.className}`}>{statusVisual.label}</span>
      </div>

      <section className="mb-4 rounded-xl bg-white p-4 ring-1 ring-black/5">
        <ol className="flex">
          {SHIPMENT_STEPS.map((step, i) => {
            const done = i <= currentStep;
            const time = stepTimes[step];
            return (
              <li key={step} className="relative flex flex-1 flex-col items-center text-center">
                {i > 0 && (
                  <span
                    className={`absolute right-1/2 top-3 h-0.5 w-full -translate-y-1/2 ${
                      i <= currentStep ? "bg-brand-price" : "bg-gray-200"
                    }`}
                  />
                )}
                <span
                  className={`relative z-10 flex h-6 w-6 items-center justify-center rounded-full text-xs font-black ${
                    done ? "bg-brand-price text-white" : "bg-gray-200 text-gray-400"
                  }`}
                >
                  {done ? "✓" : i + 1}
                </span>
                <span className={`mt-2 text-xs font-bold ${done ? "text-brand-ink" : "text-gray-400"}`}>
                  {getShipmentStatusVisual(step).label}
                </span>
                {done && time && (
                  <span className="mt-0.5 hidden text-[11px] text-gray-400 sm:block">{formatDate(time)}</span>
                )}
              </li>
            );
          })}
        </ol>
      </section>

      <section className="mb-4 rounded-xl bg-white px-4 py-2 ring-1 ring-black/5">
        <h2 className="pt-2 text-sm font-black text-brand-ink">物流資訊</h2>
        <dl className="divide-y divide-gray-100">
          <InfoRow label="物流商">{shipment.carrier || <span className="text-gray-400">出貨後顯示</span>}</InfoRow>
          <InfoRow label="追蹤單號">
            {shipment.tracking_number ? (
              <span className="flex flex-wrap items-center gap-2">
                <span className="font-mono">{shipment.tracking_number}</span>
                <button
                  type="button"
                  onClick={() => void copyTracking()}
                  className="rounded border border-gray-200 px-1.5 py-0.5 text-xs font-bold text-gray-500 hover:border-brand-price hover:text-brand-price"
                >
                  {copied ? "已複製" : "複製"}
                </button>
              </span>
            ) : (
              <span className="text-gray-400">出貨後顯示</span>
            )}
          </InfoRow>
          <InfoRow label="申請時間">{formatDate(shipment.created_at)}</InfoRow>
          {shipment.shipped_at && <InfoRow label="出貨時間">{formatDate(shipment.shipped_at)}</InfoRow>}
          {shipment.delivered_at && <InfoRow label="送達時間">{formatDate(shipment.delivered_at)}</InfoRow>}
        </dl>
      </section>

      <section className="mb-4 rounded-xl bg-white px-4 py-2 ring-1 ring-black/5">
        <h2 className="pt-2 text-sm font-black text-brand-ink">收件資訊</h2>
        <dl className="divide-y divide-gray-100">
          <InfoRow label="收件人">{shipment.recipient_name}</InfoRow>
          <InfoRow label="電話">{shipment.phone}</InfoRow>
          <InfoRow label="地址">{shipment.address}</InfoRow>
          {shipment.note && <InfoRow label="備註">{shipment.note}</InfoRow>}
        </dl>
      </section>

      <section className="rounded-xl bg-white p-4 ring-1 ring-black/5">
        <h2 className="mb-3 text-sm font-black text-brand-ink">寄送商品（{shipment.items.length} 件）</h2>
        <ul className="flex flex-col divide-y divide-gray-100">
          {shipment.items.map((item) => (
            <li key={`${item.source}:${item.id}`} className="flex items-center gap-3 py-3">
              {item.source === "draw" ? (
                <span
                  className="shrink-0 rounded-md px-2 py-1 text-xs font-black text-white"
                  style={{ backgroundColor: getTierColor(item.tier) }}
                >
                  {item.tier}
                </span>
              ) : (
                <span className="shrink-0 rounded-md bg-slate-600 px-2 py-1 text-xs font-black text-white">
                  {item.category || "商城"}
                </span>
              )}
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-bold text-brand-ink">{item.name}</p>
                <p className="truncate text-xs text-gray-400">
                  {item.source === "draw" ? item.product_title || item.product_id : "點數商城兌換"}
                </p>
              </div>
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}
