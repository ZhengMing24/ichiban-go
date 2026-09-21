import type { Category, Prize, Product, StockStatus } from "../types";
import type { IconName } from "../components/Icon";
import { assetUrl, type ApiPrize, type ApiProduct } from "../lib/api";
import { COVER_PRESETS } from "./coverPresets";

export const CATEGORIES: Category[] = [
  "一番賞",
  "自製賞",
  "3C賞",
  "刮刮樂",
  "生活",
  "卡牌",
];

export function toProduct(p: ApiProduct): Product {
  return {
    id: p.id,
    title: p.title,
    category: p.category as Category,
    coverGradient: p.cover_gradient || COVER_PRESETS[0],
    icon: (p.icon || "gift") as IconName,
    imageUrl: p.image_url ? assetUrl(p.image_url) : undefined,
    price: p.price,
    originalPrice: p.original_price ?? undefined,
    totalCount: p.total_count,
    remainingCount: p.remaining_count,
    status: p.status as StockStatus,
    isHot: p.is_hot,
    isNew: p.is_new,
    saleStart: p.sale_start,
    saleEnd: p.sale_end,
    description: p.description,
  };
}

const tierVisuals: Record<string, { color: string; gradient: string; icon: IconName }> = {
  "A賞": { color: "var(--color-tier-a)", gradient: "from-rose-400 to-orange-300", icon: "trophy" },
  "B賞": { color: "var(--color-tier-b)", gradient: "from-amber-400 to-yellow-300", icon: "gift" },
  "C賞": { color: "var(--color-tier-c)", gradient: "from-sky-400 to-cyan-300", icon: "frame" },
  "D賞": { color: "var(--color-tier-d)", gradient: "from-teal-400 to-emerald-300", icon: "key" },
  "E賞": { color: "var(--color-tier-e)", gradient: "from-violet-400 to-purple-300", icon: "ribbon" },
  "F賞": { color: "var(--color-tier-f)", gradient: "from-pink-400 to-rose-300", icon: "sparkles" },
  "最後賞": { color: "var(--color-tier-last)", gradient: "from-zinc-700 to-zinc-500", icon: "crown" },
};

export const TIER_ORDER = Object.keys(tierVisuals);

export const SHOP_CATEGORY_ORDER = ["生活雜貨", "周邊小物", "3C", "兌換券"];

const shopVisuals: { gradient: string; icon: IconName }[] = [
  { gradient: "from-emerald-500 via-teal-400 to-cyan-300", icon: "gift" },
  { gradient: "from-rose-400 to-orange-300", icon: "sparkles" },
  { gradient: "from-sky-400 to-cyan-300", icon: "frame" },
  { gradient: "from-violet-400 to-purple-300", icon: "crown" },
  { gradient: "from-amber-400 to-yellow-300", icon: "cards" },
  { gradient: "from-teal-400 to-emerald-300", icon: "sofa" },
];

export function getShopVisual(itemId: string) {
  let hash = 0;
  for (let i = 0; i < itemId.length; i++) {
    hash = (hash * 31 + itemId.charCodeAt(i)) >>> 0;
  }
  return shopVisuals[hash % shopVisuals.length];
}

export function getTierVisual(tier: string) {
  return tierVisuals[tier] ?? tierVisuals["A賞"];
}

export function getTierColor(tier: string): string {
  return (tierVisuals[tier] ?? tierVisuals["A賞"]).color;
}

export function decorateApiPrizes(apiPrizes: ApiPrize[]): Prize[] {
  return apiPrizes.map((p) => {
    const visual = tierVisuals[p.tier] ?? tierVisuals["A賞"];
    return {
      id: p.id,
      tier: p.tier,
      tierColor: visual.color,
      name: p.name,
      coverGradient: visual.gradient,
      icon: visual.icon,
      totalCount: p.total_count,
      remainingCount: p.remaining_count,
      isLastPrize: p.is_last_prize,
      imageUrl: p.image_url ? assetUrl(p.image_url) : undefined,
    };
  });
}
