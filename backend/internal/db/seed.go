package db

import (
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"ichibango-backend/internal/models"
)

var tierLabels = []string{"A賞", "B賞", "C賞", "D賞", "E賞"}
var tierWeights = []int{1, 2, 6, 10, 14}

const lastPrizeTier = "最後賞"

type seedProduct struct {
	ID            string
	Title         string
	Category      string
	Status        string
	Price         int
	OriginalPrice int
	TotalCount    int
	CoverGradient string
	Icon          string
	IsHot         bool
	IsNew         bool
	SaleStart     string
	SaleEnd       string
	Description   string
	PrizeNames    []string
	LastPrizeName string
}

var seedProducts = []seedProduct{
	{
		ID: "frieren-journey-1", Title: "日版 一番賞《葬送的芙莉蓮》魔法使的旅途 Vol.1",
		Category: "一番賞", Status: "現貨",
		Price: 400, TotalCount: 80,
		CoverGradient: "from-emerald-500 via-teal-400 to-cyan-300", Icon: "wand",
		IsNew: true, SaleStart: "2026-08-20", SaleEnd: "2026-10-31",
		Description:   "《葬送的芙莉蓮》最新一番賞，收錄芙莉蓮、欣梅爾等人氣角色造型公仔與周邊小物，最後賞為限定紀念場景模型。",
		PrizeNames:    []string{"芙莉蓮 1/7 手辦", "欣梅爾 紀念雕像", "海塔 亞克力立牌", "修塔爾克 徽章組", "芙莉蓮全員公仔吊飾(隨機一款)"},
		LastPrizeName: "葬送的芙莉蓮 半身公仔(隨機一款)",
	},
	{
		ID: "hunterxhunter-greed-island", Title: "日版 一番賞《HUNTER×HUNTER 獵人》貪婪之島篇",
		Category: "一番賞", Status: "現貨",
		Price: 420, TotalCount: 81,
		CoverGradient: "from-green-700 via-lime-500 to-yellow-400", Icon: "compass",
		IsHot: true, SaleStart: "2026-07-10", SaleEnd: "2026-10-05",
		Description:   "《獵人》貪婪之島篇一番賞，A賞為奇犽 1/7 手辦，最後賞為全員紀念場景模型。",
		PrizeNames:    []string{"奇犽 1/7 手辦", "小傑 躍動模型", "庫拉皮卡 亞克力立牌", "雷歐力 鑰匙圈", "獵人執照卡片"},
		LastPrizeName: "貪婪之島篇 隨機一名成員公仔",
	},
	{
		ID: "onepiece-wano-1", Title: "日版 一番賞《航海王 ONE PIECE》和之國篇",
		Category: "一番賞", Status: "現貨",
		Price: 380, TotalCount: 70,
		CoverGradient: "from-red-600 via-orange-500 to-yellow-400", Icon: "anchor",
		SaleStart: "2026-09-20", SaleEnd: "2026-12-01",
		Description:   "《航海王》和之國篇一番賞，收錄魯夫五檔、索隆三刀流等人氣造型手辦與周邊。",
		PrizeNames:    []string{"魯夫 五檔 手辦", "索隆 三刀流 模型", "娜美 亞克力立牌", "香吉士 徽章組", "喬巴 絨毛玩偶"},
		LastPrizeName: "和之國篇 立體小型公仔(隨機一款)",
	},
	{
		ID: "deep-sea-tank", Title: "原創一番賞《深海水族箱》",
		Category: "自製賞", Status: "現貨",
		Price: 280, TotalCount: 50,
		CoverGradient: "from-teal-500 via-cyan-500 to-blue-600", Icon: "waves",
		SaleStart: "2026-08-01", SaleEnd: "2026-10-20",
		Description:   "手繪深海生物系列，收錄絨毛玩偶、鑰匙圈與透明壓克力吊飾。",
		PrizeNames:    []string{"海底建築造型擺件", "花枝靈樹", "覆藍海草", "綠珠海草", "浮魚擺件"},
		LastPrizeName: "海底火山擺件",
	},
	{
		ID: "iphone-16-pro-max", Title: "3C賞《iPhone 16 Pro Max 現貨直抽》",
		Category: "3C賞", Status: "現貨",
		Price: 500, TotalCount: 30,
		CoverGradient: "from-gray-800 via-gray-600 to-gray-400", Icon: "smartphone",
		IsHot: true, SaleStart: "2026-08-15", SaleEnd: "2026-10-15",
		Description:   "電子產品抽獎賞，A賞為 iPhone 16 Pro Max 1TB，另有 AirPods、行動電源等獎項。",
		PrizeNames:    []string{"iPhone 16 Pro Max 1TB 鈦金屬", "iPhone 15 128GB", "AirPods Pro 2", "MagSafe 行動電源", "手機吊繩"},
		LastPrizeName: "犀牛盾 透明軍規手機保護殼(型號任選)",
	},
	{
		ID: "scratch-lucky-star", Title: "刮刮樂《幸運星塵》即刮即中",
		Category: "刮刮樂", Status: "現貨",
		Price: 100, TotalCount: 200,
		CoverGradient: "from-yellow-400 via-amber-400 to-orange-400", Icon: "sparkles",
		SaleStart: "2026-09-01", SaleEnd: "2026-12-31",
		Description:   "低單價刮刮樂，每抽必中小獎，滿額有機會刮中特別大獎。",
		PrizeNames:    []string{"星空投影燈", "星座水晶手鍊", "月球燈 8cm 小夜燈", "夜光星星鑰匙圈", "星空圖案杯墊"},
		LastPrizeName: "星空玻璃瓶擺件",
	},
	{
		ID: "cozy-room-living", Title: "生活雜貨賞《質感小窩》",
		Category: "生活", Status: "預購",
		Price: 220, TotalCount: 45,
		CoverGradient: "from-rose-300 via-orange-200 to-amber-200", Icon: "sofa",
		IsNew: true, SaleStart: "2026-09-25", SaleEnd: "2026-11-30",
		Description:   "居家擺件系列一番賞，收錄北歐風落地燈、香氛擴香瓶、陶瓷花瓶與仿真多肉盆栽。",
		PrizeNames:    []string{"北歐風落地燈", "無火香氛擴香瓶組", "陶瓷花瓶", "仿真多肉小盆栽", "木質相框 4×6 吋"},
		LastPrizeName: "金屬幾何造型水果籃擺飾",
	},
	{
		ID: "onepunchman-hero", Title: "日版 一番賞《一拳超人 ONE PUNCH MAN》英雄協會篇",
		Category: "一番賞", Status: "現貨",
		Price: 400, TotalCount: 80,
		CoverGradient: "from-yellow-400 via-red-500 to-rose-600", Icon: "trophy",
		IsNew: true, SaleStart: "2026-10-20", SaleEnd: "2026-12-31",
		Description:   "《一拳超人》英雄協會篇一番賞，A賞為埼玉 1/7 手辦，收錄傑諾斯、龍捲等人氣英雄造型周邊。",
		PrizeNames:    []string{"埼玉 1/7 手辦", "傑諾斯 戰鬥模型", "戰慄的龍捲 亞克力立牌", "一拳超人 Ｑ版埼玉吊飾", "埼玉 認真系列 毛巾"},
		LastPrizeName: "一拳超人 全員小型公仔",
	},
	{
		ID: "haikyu-karasuno", Title: "日版 一番賞《排球少年!!》烏野高校 春高篇",
		Category: "一番賞", Status: "現貨",
		Price: 400, TotalCount: 60,
		CoverGradient: "from-orange-500 via-amber-400 to-neutral-800", Icon: "crown",
		IsNew: true, SaleStart: "2026-10-20", SaleEnd: "2026-12-31",
		Description:   "《排球少年!!》春高篇一番賞，A賞為日向翔陽 扣球公仔，收錄影山、月島等烏野排球部成員周邊。",
		PrizeNames:    []string{"日向翔陽 扣球公仔", "影山飛雄 托球公仔", "烏野高校 全員亞克力立牌", "月島螢 徽章組", "烏野排球部 運動毛巾"},
		LastPrizeName: "日向＆影山 怪人快攻 場景模型",
	},
	{
		ID: "jujutsukaisen-shibuya", Title: "日版 一番賞《咒術迴戰》澀谷事變篇",
		Category: "一番賞", Status: "預購",
		Price: 400, TotalCount: 81,
		CoverGradient: "from-purple-700 via-indigo-600 to-slate-800", Icon: "vortex",
		IsNew: true, SaleStart: "2026-10-01", SaleEnd: "2026-12-15",
		Description:   "《咒術迴戰》澀谷事變篇一番賞，A賞為五條悟 1/7 手辦，預購享優先出貨。",
		PrizeNames:    []string{"五條悟 1/7 手辦", "虎杖悠仁 躍動模型", "伏黑惠 式神立牌", "釘崎野薔薇 徽章組", "人物吊飾鑰匙圈(隨機一款)"},
		LastPrizeName: "五條悟 獄門疆封印 場景模型",
	},
	{
		ID: "demonslayer-hashira", Title: "日版 一番賞《鬼滅之刃》柱稽古篇",
		Category: "一番賞", Status: "現貨",
		Price: 380, TotalCount: 75, OriginalPrice: 420,
		CoverGradient: "from-rose-600 via-pink-500 to-teal-400", Icon: "flame",
		IsHot: true, SaleStart: "2026-05-01", SaleEnd: "2026-09-10",
		Description:   "《鬼滅之刃》柱稽古篇一番賞，收錄炭治郎、義勇等柱與鬼殺隊角色手辦。",
		PrizeNames:    []string{"竈門炭治郎 柱稽古 手辦", "冨岡義勇 模型", "甘露寺蜜璃 亞克力立牌", "角色小方巾(隨機一款)", "九柱 日輪刀造型吊飾(隨機一款)"},
		LastPrizeName: "主公宅邸",
	},
	{
		ID: "spyxfamily-mission", Title: "日版 一番賞《SPY×FAMILY 間諜家家酒》任務日常",
		Category: "一番賞", Status: "預購",
		Price: 320, TotalCount: 60,
		CoverGradient: "from-sky-400 via-indigo-300 to-pink-300", Icon: "glasses",
		IsNew: true, SaleStart: "2026-10-05", SaleEnd: "2026-12-20",
		Description:   "佛傑一家日常主題一番賞，預購享優先出貨與限定貼紙加贈。",
		PrizeNames:    []string{"安妮亞·佛傑 (外出服) 公仔", "洛伊德＆約兒 雙人公仔", "邦德 絨毛玩偶", "角色小方巾(隨機一款)", "人物吊飾鑰匙圈(隨機一款)"},
		LastPrizeName: "佛傑一家 伊甸學園入學典禮 場景模型",
	},
}

func seedProductRow(sp seedProduct, sortOrder int) models.Product {
	row := models.Product{
		ID:            sp.ID,
		Title:         sp.Title,
		Category:      sp.Category,
		Description:   sp.Description,
		Price:         sp.Price,
		Status:        sp.Status,
		CoverGradient: sp.CoverGradient,
		Icon:          sp.Icon,
		IsHot:         sp.IsHot,
		IsNew:         sp.IsNew,
		SaleStart:     sp.SaleStart,
		SaleEnd:       sp.SaleEnd,
		IsPublished:   true,
		SortOrder:     sortOrder,
	}
	if sp.OriginalPrice > 0 {
		op := sp.OriginalPrice
		row.OriginalPrice = &op
	}
	return row
}

var genericPrizePrefix = regexp.MustCompile(`^原創(一番賞|自製賞|卡牌賞)`)

type seedShopItem struct {
	ID          string
	Name        string
	Description string
	Category    string
	Cost        int
	Stock       int
}

var ShopCategoryOrder = []string{"生活雜貨", "周邊小物", "3C", "兌換券"}

var seedShopItems = []seedShopItem{
	{ID: "shop-canvas-bag", Name: "IchibanGo 限定帆布袋", Description: "官方限定聯名帆布袋，厚磅帆布材質，可放 A4 文件。", Category: "生活雜貨", Cost: 300, Stock: 20},
	{ID: "shop-acrylic-stand", Name: "人氣角色壓克力立牌組", Description: "隨機出貨，共 5 款人氣角色造型任選一款。", Category: "周邊小物", Cost: 450, Stock: 12},
	{ID: "shop-sticker-pack", Name: "一番賞紀念貼紙組", Description: "收錄歷年人氣賞品造型貼紙，一組 10 入。", Category: "周邊小物", Cost: 80, Stock: 60},
	{ID: "shop-shipping-voucher", Name: "全店免運兌換券", Description: "下次結帳可折抵一筆訂單的運費。", Category: "兌換券", Cost: 150, Stock: 0},
	{ID: "shop-mug", Name: "質感陶瓷馬克杯", Description: "350ml 骨瓷馬克杯，可微波使用。", Category: "生活雜貨", Cost: 350, Stock: 8},
	{ID: "shop-keychain", Name: "限量壓克力鑰匙圈", Description: "限量編號版壓克力鑰匙圈。", Category: "周邊小物", Cost: 200, Stock: 0},
	{ID: "shop-power-bank", Name: "10000mAh 快充行動電源", Description: "支援 PD 快充，附贈收納袋。", Category: "3C", Cost: 600, Stock: 15},
	{ID: "shop-earbuds", Name: "真無線藍牙耳機", Description: "主動降噪，續航 24 小時（含充電盒）。", Category: "3C", Cost: 800, Stock: 5},
}

// Seed fills an empty database with demo data. Each table is seeded only while it
// has no rows at all, so once products or shop items exist they are managed from
// the admin pages alone and edits or deletions there are never undone on restart.
func Seed(database *gorm.DB) error {
	return database.Transaction(func(tx *gorm.DB) error {
		if empty, err := isEmpty(tx, &models.Product{}); err != nil {
			return err
		} else if empty {
			for i, sp := range seedProducts {
				row := seedProductRow(sp, i)
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
				if err := tx.Create(seedPrizes(sp)).Error; err != nil {
					return err
				}
			}
		}

		if empty, err := isEmpty(tx, &models.ShopItem{}); err != nil {
			return err
		} else if empty {
			for i, si := range seedShopItems {
				item := models.ShopItem{
					ID:          si.ID,
					Name:        si.Name,
					Description: si.Description,
					Category:    si.Category,
					Cost:        si.Cost,
					Stock:       si.Stock,
					SortOrder:   i,
				}
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func isEmpty(tx *gorm.DB, model any) (bool, error) {
	var count int64
	if err := tx.Model(model).Limit(1).Count(&count).Error; err != nil {
		return false, err
	}
	return count == 0, nil
}

func seedPrizes(sp seedProduct) []models.Prize {
	tiers := tierLabels
	weights := tierWeights
	if sp.TotalCount <= len(tierLabels) {
		tiers = tierLabels[:1]
		weights = []int{1}
	}

	totals := apportion(sp.TotalCount, weights[:len(tiers)])

	prizes := make([]models.Prize, 0, len(tiers)+1)
	for i, tier := range tiers {
		name := genericPrizeName(sp, i)
		if i < len(sp.PrizeNames) {
			name = sp.PrizeNames[i]
		}
		prizes = append(prizes, models.Prize{
			ID:         uuid.NewString(),
			ProductID:  sp.ID,
			Tier:       tier,
			Name:       name,
			Stock:      totals[i],
			TotalStock: totals[i],
			Weight:     weights[i],
			SortOrder:  i,
		})
	}

	lastName := sp.Title + " 全員紀念場景模型"
	if sp.LastPrizeName != "" {
		lastName = sp.LastPrizeName
	}
	prizes = append(prizes, models.Prize{
		ID:         uuid.NewString(),
		ProductID:  sp.ID,
		Tier:       lastPrizeTier,
		Name:       lastName,
		Stock:      1,
		TotalStock: 1,
		Weight:     1,
		SortOrder:  len(tierLabels),
	})

	return prizes
}

func genericPrizeName(sp seedProduct, i int) string {
	base := strings.TrimSpace(genericPrizePrefix.ReplaceAllString(sp.Title, ""))
	return base + " 特別獎項 " + string(rune('1'+i))
}

func apportion(total int, weights []int) []int {
	weightSum := 0
	for _, w := range weights {
		weightSum += w
	}
	if weightSum == 0 || total <= 0 {
		return make([]int, len(weights))
	}

	quotas := make([]float64, len(weights))
	floors := make([]int, len(weights))
	allocated := 0
	for i, w := range weights {
		q := float64(w) / float64(weightSum) * float64(total)
		quotas[i] = q
		floors[i] = int(math.Floor(q))
		allocated += floors[i]
	}
	remainder := total - allocated

	type frac struct {
		index    int
		fraction float64
	}
	order := make([]frac, len(weights))
	for i := range weights {
		order[i] = frac{i, quotas[i] - float64(floors[i])}
	}
	sort.Slice(order, func(a, b int) bool { return order[a].fraction > order[b].fraction })

	result := append([]int(nil), floors...)
	for k := 0; k < remainder; k++ {
		result[order[k%len(order)].index]++
	}
	return result
}
