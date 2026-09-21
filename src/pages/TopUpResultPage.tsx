import { useEffect, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { fetchMe, fetchTopupOrder, type TopupOrder } from "../lib/api";

const POLL_INTERVAL_MS = 3000;
const MAX_POLLS = 20;
const CARD_UNPAID_CONFIRMATIONS = 3;

const PAYMENT_LABELS: Record<TopupOrder["payment_method"], string> = {
  card: "信用卡",
  atm: "ATM 轉帳",
  cvs: "超商代碼",
};

export default function TopUpResultPage() {
  const [searchParams] = useSearchParams();
  const orderId = searchParams.get("order");
  const { user, isLoading: authLoading, setUser } = useAuth();

  const [order, setOrder] = useState<TopupOrder | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pollingDone, setPollingDone] = useState(false);

  useEffect(() => {
    if (!orderId || authLoading || !user) return;

    let cancelled = false;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let polls = 0;
    let unpaidCount = 0;

    const poll = async () => {
      try {
        const o = await fetchTopupOrder(orderId);
        if (cancelled) return;
        setOrder(o);
        if (o.status === "paid") {
          fetchMe().then((me) => !cancelled && setUser(me)).catch(() => {});
          return;
        }
        if (o.status === "abnormal" || o.payment_result === "failed") {
          setPollingDone(true);
          return;
        }
        if (o.payment_result === "unpaid") {
          unpaidCount += 1;
          // ATM／超商是取號後再去繳費，未付款是正常
          if (o.payment_method !== "card" || unpaidCount >= CARD_UNPAID_CONFIRMATIONS) {
            setPollingDone(true);
            return;
          }
        }
        polls += 1;
        if (polls >= MAX_POLLS) {
          setPollingDone(true);
          return;
        }
        timer = setTimeout(poll, POLL_INTERVAL_MS);
      } catch (err) {
        if (!cancelled) setError(err instanceof Error ? err.message : "查詢訂單失敗");
      }
    };
    poll();

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [orderId, authLoading, !!user, setUser]);

  let icon = "⏳";
  let title = "確認付款中…";
  let body = "正在向綠界確認付款結果，請稍候，不要關閉此頁面。";

  if (!orderId) {
    icon = "❓";
    title = "找不到訂單";
    body = "網址缺少訂單編號，請到儲值中心重新操作。";
  } else if (!authLoading && !user) {
    icon = "🔒";
    title = "請先登入";
    body = "登入後才能查看儲值訂單狀態。";
  } else if (error) {
    icon = "⚠️";
    title = "查詢失敗";
    body = error;
  } else if (order?.status === "paid") {
    icon = "🎉";
    title = "儲值成功";
    body = `已存入 ${order.points.toLocaleString()} 點，快去抽一番賞吧！`;
  } else if (order?.status === "abnormal") {
    icon = "⚠️";
    title = "訂單需要人工確認";
    body = "綠界已收到你的付款，但訂單資料有異常，點數暫時未入帳。請記下訂單編號並聯繫客服，我們會盡快為你處理。";
  } else if (order?.payment_result === "failed") {
    icon = "❌";
    title = "付款失敗";
    body = "這筆交易沒有成功，點數未入帳，也不會扣款。請確認卡片資料後回儲值中心重新下單。";
  } else if (order && pollingDone) {
    if (order.payment_method === "card" && order.payment_result === "unpaid") {
      icon = "↩️";
      title = "付款未完成";
      body = "這筆訂單沒有完成付款，點數未入帳。如果是中途離開或取消，可以回儲值中心重新下單。";
    } else if (order.payment_method === "card") {
      icon = "🕒";
      title = "尚未收到付款結果";
      body = "目前無法向綠界確認付款結果。如果你已完成刷卡，請過幾分鐘重新整理此頁。";
    } else {
      icon = "🧾";
      title = "等待付款";
      body = "請依綠界頁面上的繳費資訊，在期限內完成 ATM 轉帳或超商繳費。付款完成後點數會自動入帳，不用再回到這裡。";
    }
  }

  return (
    <div className="mx-auto max-w-lg px-4 py-10">
      <div className="rounded-2xl bg-white p-6 text-center shadow-sm ring-1 ring-black/5">
        <div className="text-5xl">{icon}</div>
        <h1 className="mt-3 text-xl font-black text-brand-ink">{title}</h1>
        <p className="mt-2 text-sm leading-7 text-gray-500">{body}</p>

        {order && (
          <dl className="mt-5 flex flex-col gap-2 rounded-xl bg-gray-50 px-4 py-3 text-left text-sm">
            <div className="flex justify-between">
              <dt className="text-gray-500">訂單編號</dt>
              <dd className="font-mono font-bold text-brand-ink">{order.merchant_trade_no}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-gray-500">付款方式</dt>
              <dd className="font-bold text-brand-ink">{PAYMENT_LABELS[order.payment_method]}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-gray-500">付款金額</dt>
              <dd className="font-bold text-brand-ink">NT$ {order.amount.toLocaleString()}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-gray-500">實得點數</dt>
              <dd className="font-black text-brand-ink">🪙 {order.points.toLocaleString()}</dd>
            </div>
            {order.status === "paid" && user && (
              <div className="flex justify-between border-t border-dashed border-gray-200 pt-2">
                <dt className="text-gray-500">目前餘額</dt>
                <dd className="font-black text-brand-price">{user.points.toLocaleString()} 點</dd>
              </div>
            )}
          </dl>
        )}

        <div className="mt-6 flex gap-3">
          <Link
            to="/topup"
            className="flex-1 rounded-xl bg-gray-100 py-3 text-sm font-black text-brand-ink hover:bg-gray-200"
          >
            回儲值中心
          </Link>
          <Link
            to="/"
            className="flex-1 rounded-xl bg-brand-yellow py-3 text-sm font-black text-brand-ink transition-transform hover:scale-[1.01]"
          >
            去抽賞
          </Link>
        </div>
      </div>
    </div>
  );
}
