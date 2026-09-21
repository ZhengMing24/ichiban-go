import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { formatDate } from "../lib/format";
import * as api from "../lib/api";
import type { TopupOrder } from "../lib/api";

const PAYMENT_LABELS: Record<TopupOrder["payment_method"], string> = {
  card: "💳 信用卡",
  atm: "🏦 ATM 轉帳",
  cvs: "🏪 超商代碼",
};

export default function OrdersPage() {
  const { user } = useAuth();
  const [orders, setOrders] = useState<TopupOrder[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const hasDateFilter = dateFrom !== "" || dateTo !== "";

  // 只在登入狀態改變時重抓；儲值成功後 user.points 會變，不需因此重抓
  const userId = user?.id;
  useEffect(() => {
    if (!userId) {
      setLoading(false);
      return;
    }
    setLoading(true);
    setError(null);
    api
      .fetchMyTopupOrders({ from: dateFrom, to: dateTo })
      .then(setOrders)
      .catch((err) => setError(err instanceof Error ? err.message : "查詢失敗"))
      .finally(() => setLoading(false));
  }, [userId, dateFrom, dateTo]);

  const paidOrders = orders.filter((o) => o.status === "paid");
  const totalAmount = paidOrders.reduce((sum, o) => sum + o.amount, 0);
  const totalPoints = paidOrders.reduce((sum, o) => sum + o.points, 0);

  return (
    <div className="mx-auto max-w-4xl px-4 py-6">
      <h1 className="mb-1 text-xl font-black text-brand-ink">儲值消費紀錄</h1>
      <p className="mb-6 text-sm text-gray-500">你的儲值紀錄都會列在這裡，最多顯示最近 100 筆。</p>

      {user && (
        <div className="mb-4 flex flex-wrap items-center gap-2 rounded-xl bg-white p-3 ring-1 ring-black/5">
          <span className="text-sm font-bold text-gray-600">日期</span>
          <div className="flex items-center gap-1.5">
            <input
              type="date"
              value={dateFrom}
              max={dateTo || undefined}
              onChange={(e) => setDateFrom(e.target.value)}
              className="rounded-lg border border-gray-200 px-2 py-2 text-sm text-brand-ink outline-none focus:border-brand-price"
            />
            <span className="text-gray-400">～</span>
            <input
              type="date"
              value={dateTo}
              min={dateFrom || undefined}
              onChange={(e) => setDateTo(e.target.value)}
              className="rounded-lg border border-gray-200 px-2 py-2 text-sm text-brand-ink outline-none focus:border-brand-price"
            />
          </div>
          {hasDateFilter && (
            <button
              type="button"
              onClick={() => {
                setDateFrom("");
                setDateTo("");
              }}
              className="text-sm font-bold text-gray-400 hover:text-brand-price"
            >
              清除
            </button>
          )}
        </div>
      )}

      {!user && (
        <div className="flex flex-col items-center justify-center gap-2 rounded-xl bg-white py-16 text-gray-400 ring-1 ring-black/5">
          <span className="text-4xl">🔒</span>
          <p>請先登入查看你的訂單</p>
        </div>
      )}

      {user && loading && <p className="py-10 text-center text-sm text-gray-400">載入中…</p>}

      {user && !loading && error && (
        <div className="flex flex-col items-center justify-center gap-2 rounded-xl bg-white py-16 text-gray-400 ring-1 ring-black/5">
          <span className="text-4xl">⚠️</span>
          <p>{error}</p>
        </div>
      )}

      {user && !loading && !error && orders.length === 0 && (
        <div className="flex flex-col items-center justify-center gap-2 rounded-xl bg-white py-16 text-gray-400 ring-1 ring-black/5">
          <span className="text-4xl">🧾</span>
          {hasDateFilter ? (
            <p>這段期間沒有儲值紀錄</p>
          ) : (
            <>
              <p>目前還沒有任何儲值紀錄</p>
              <Link to="/topup" className="mt-2 text-sm font-bold text-brand-price underline">
                去儲值
              </Link>
            </>
          )}
        </div>
      )}

      {user && !loading && !error && orders.length > 0 && (
        <>
          <div className="mb-4 grid grid-cols-2 gap-3">
            <div className="rounded-xl bg-white p-4 ring-1 ring-black/5">
              <p className="text-xs font-bold text-gray-400">{hasDateFilter ? "期間儲值金額" : "累計儲值金額"}</p>
              <p className="mt-1 text-xl font-black text-brand-ink">NT$ {totalAmount.toLocaleString()}</p>
            </div>
            <div className="rounded-xl bg-white p-4 ring-1 ring-black/5">
              <p className="text-xs font-bold text-gray-400">{hasDateFilter ? "期間獲得點數" : "累計獲得點數"}</p>
              <p className="mt-1 text-xl font-black text-brand-price">🪙 {totalPoints.toLocaleString()}</p>
            </div>
          </div>

          <ul className="flex flex-col gap-3">
            {orders.map((o) => (
              <li key={o.id} className="flex items-center gap-3 rounded-xl bg-white p-4 ring-1 ring-black/5">
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2">
                    <span className="text-sm font-black text-brand-ink">NT$ {o.amount.toLocaleString()}</span>
                    {o.status === "paid" ? (
                      <span className="rounded-full bg-emerald-50 px-2 py-0.5 text-[11px] font-bold text-emerald-600">
                        交易成功
                      </span>
                    ) : o.status === "abnormal" ? (
                      <span className="rounded-full bg-amber-50 px-2 py-0.5 text-[11px] font-bold text-amber-600">
                        待客服確認
                      </span>
                    ) : (
                      <span className="rounded-full bg-gray-100 px-2 py-0.5 text-[11px] font-bold text-gray-500">
                        交易失敗
                      </span>
                    )}
                  </div>
                  <p className="mt-1 truncate text-xs text-gray-400">
                    {PAYMENT_LABELS[o.payment_method]} · <span className="font-mono">{o.merchant_trade_no}</span>
                  </p>
                </div>
                <div className="shrink-0 text-right text-xs text-gray-400">
                  <p className={`font-bold ${o.status === "paid" ? "text-brand-price" : "text-gray-300 line-through"}`}>
                    🪙 {o.points.toLocaleString()}
                  </p>
                  {formatDate(o.created_at)}
                </div>
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}
