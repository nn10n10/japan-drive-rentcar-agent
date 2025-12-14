package main

import (
	"log"
	"os"

	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"google.golang.org/adk/tool"
)

type GoogleSearchResponse struct {
	Items []struct {
		Title   string `json:"title"`
		Snippet string `json:"snippet"`
		Link    string `json:"link"`
	} `json:"items"`
}

// 検索引数
type SearchArgs struct {
	Query string `json:"query" jsonschema_description:"検索クエリ"`
}

// 真实的搜索函数
func searchWeb(ctx tool.Context, args SearchArgs) (string, error) {
	apiKey := os.Getenv("GOOGLE_API_KEY")
	cx := os.Getenv("GOOGLE_SEARCH_CX")

	if apiKey == "" || cx == "" {
		return "", fmt.Errorf("API Key or CX not set")
	}

	log.Printf("Tool: 正在联网搜索 (Real Google Search): %s", args.Query)

	// 构建 URL
	endpoint := "https://www.googleapis.com/customsearch/v1"
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("key", apiKey)
	q.Set("cx", cx)
	q.Set("q", args.Query)
	q.Set("num", "5") // 只取前5条结果
	u.RawQuery = q.Encode()

	// 发起请求
	resp, err := http.Get(u.String())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("search API returned status: %s", resp.Status)
	}

	// 解析结果
	var searchResp GoogleSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return "", err
	}

	// 格式化输出给 AI 看
	if len(searchResp.Items) == 0 {
		return "未找到相关结果", nil
	}

	var resultText string
	for i, item := range searchResp.Items {
		resultText += fmt.Sprintf("%d. %s\n   摘要: %s\n   链接: %s\n", i+1, item.Title, item.Snippet, item.Link)
	}

	return resultText, nil
}

// 駕驶路线
type RouteInfo struct {
	DistanceKM   int    `json:"distance_km"`
	DurationHour int    `json:"duration_hour"`
	Traffic      string `json:"traffic_condition"` // e.g., "順調", "渋滞"
	BestRoute    string `json:"best_route"`        // e.g., "東名高速 -> 小田原厚木道路"
}

// 路线検索引数
type RouteArgs struct {
	Origin      string `json:"origin" jsonschema_description:"出発地"`
	Destination string `json:"destination" jsonschema_description:"目的地"`
}

func findDrivingRoute(ctx tool.Context, args RouteArgs) (*RouteInfo, error) {
	log.Printf("Tool: %s から %s への駕驶ルートを検索中...", args.Origin, args.Destination)
	// モックデータ（実際はGoogle Maps APIなどを使用）
	return &RouteInfo{
		DistanceKM:   80,
		DurationHour: 2,
		Traffic:      "順調",
		BestRoute:    "東名高速道路経由",
	}, nil
}

// 観光スポット・アニメ聖地情報
type AttractionInfo struct {
	Name        string `json:"name"`
	Type        string `json:"type"`       // "観光地", "アニメ聖地", "自然", "神社仏閣"
	AnimeName   string `json:"anime_name"` // アニメ聖地の場合の作品名（該当しない場合は空）
	Description string `json:"description"`
	Address     string `json:"address"`
}

type AttractionsResult struct {
	Attractions []AttractionInfo `json:"attractions"`
	Area        string           `json:"area"`
}

type AttractionArgs struct {
	Area             string `json:"area" jsonschema_description:"観光エリア（例：鎌倉、秩父、大洗）"`
	IncludeAnimeSpot bool   `json:"include_anime_spot" jsonschema_description:"アニメ聖地を含めるかどうか"`
}

func findAttractions(ctx tool.Context, args AttractionArgs) (*AttractionsResult, error) {
	log.Printf("Tool: %s 周辺の観光スポットを検索中（アニメ聖地含む: %v）...", args.Area, args.IncludeAnimeSpot)

	// モックデータ（実際はGoogle Places APIやアニメ聖地DBを使用）
	attractions := []AttractionInfo{
		{
			Name:        "鶴岡八幡宮",
			Type:        "神社仏閣",
			AnimeName:   "",
			Description: "鎌倉を代表する神社。源頼朝ゆかりの地。",
			Address:     "神奈川県鎌倉市雪ノ下2-1-31",
		},
		{
			Name:        "江ノ島電鉄 鎌倉高校前駅",
			Type:        "アニメ聖地",
			AnimeName:   "スラムダンク",
			Description: "オープニングで有名な踏切がある場所。",
			Address:     "神奈川県鎌倉市腰越1丁目",
		},
		{
			Name:        "七里ヶ浜",
			Type:        "自然",
			AnimeName:   "",
			Description: "美しい海岸線。ドライブに最適。",
			Address:     "神奈川県鎌倉市七里ガ浜",
		},
	}

	return &AttractionsResult{
		Attractions: attractions,
		Area:        args.Area,
	}, nil
}

// カーシェア料金計算
type CarRentalArgs struct {
	DistanceKM   int `json:"distance_km" jsonschema_description:"予想走行距離（km）"`
	DurationHour int `json:"duration_hour" jsonschema_description:"利用時間（時間）"`
}

type CarRentalCost struct {
	TimesCarCost       int    `json:"times_car_cost"`
	TimesCarBreakdown  string `json:"times_car_breakdown"`
	DCarShareCost      int    `json:"d_car_share_cost"`
	DCarShareBreakdown string `json:"d_car_share_breakdown"`
	Recommendation     string `json:"recommendation"`
}

func calculateCarRental(ctx tool.Context, args CarRentalArgs) (*CarRentalCost, error) {
	log.Printf("Tool: %d km、%d 時間の利用でカーシェア料金を計算中... (Times vs Cariteco Compact)", args.DistanceKM, args.DurationHour)

	// --- タイムズカー料金計算（2025年12月1日～） ---
	// 時間料金: ベーシック 880円/時間 (220円/15分)
	// 距離料金: 20km超過分のみ 20円/km
	timesTimeCost := args.DurationHour * 880
	timesDistanceCost := 0
	if args.DistanceKM > 20 {
		timesDistanceCost = (args.DistanceKM - 20) * 20
	}
	timesTotalCost := timesTimeCost + timesDistanceCost
	timesBreakdown := "基本料金: 時間(" + itoa(timesTimeCost) + "円) + 距離(" + itoa(timesDistanceCost) + "円)"

	// --- dカーシェア（カリテコ・コンパクトクラス）料金計算 ---
	// 時間料金: 280円/15分 -> 1120円/時間
	// 距離料金: 18円/km (6時間以下の予約・利用で無料)
	// ※詳細化: 最安プラン（通常料金 vs パック料金）を自動適用

	// 1. 通常料金（時間課金）
	dcarTimeRateCost := args.DurationHour * 1120
	dcarDistanceForTimeRate := 0
	if args.DurationHour > 6 {
		dcarDistanceForTimeRate = args.DistanceKM * 18
	}
	bestDcarCost := dcarTimeRateCost + dcarDistanceForTimeRate
	bestDcarBreakdown := "時間料金: 時間(" + itoa(dcarTimeRateCost) + "円) + 距離(" + itoa(dcarDistanceForTimeRate) + "円)"

	// 2. パック料金の検討 (コンパクトクラス)
	// 6時間: 5540円, 9時間: 6700円, 12時間: 7740円, 18時間: 8900円, 24時間: 9930円
	type Pack struct {
		Hours int
		Cost  int
	}
	packs := []Pack{
		{6, 5540}, {9, 6700}, {12, 7740}, {18, 8900}, {24, 9930},
	}

	for _, p := range packs {
		// パック時間は利用時間をカバーしているか？ (あるいは利用時間が短くてもパックの方が安い場合があるため、常に比較)
		// ただし「予約時間」がパック時間となるため、利用時間がパック時間を超える場合は延長料金が必要だが、
		// ここでは「利用時間に最適なパックを選ぶ」前提で、args.DurationHour <= p.Hours の場合のみ適用する
		if args.DurationHour <= p.Hours {
			distCost := 0
			// 6時間パック超、または6時間パックでも実際の利用などが6時間超えると距離料金発生
			// 単純化: パック時間が6時間超なら距離料金あり
			if p.Hours > 6 {
				distCost = args.DistanceKM * 18
			} else {
				// 6時間パックの場合、利用時間が6時間以内なら無料（args.DurationHourはintなので微妙だが）
				// args.DurationHour <= 6 なので距離無料
				distCost = 0
			}

			total := p.Cost + distCost
			if total < bestDcarCost {
				bestDcarCost = total
				bestDcarBreakdown = itoa(p.Hours) + "時間パック(" + itoa(p.Cost) + "円) + 距離(" + itoa(distCost) + "円)"
			}
		}
	}

	// 3. ナイトパックの検討 (18-24時:3230円, 0-9時:3230円, 18-9時:3690円)
	// 距離料金は常にかかる (18円/km)
	// 簡易ロジック: 利用時間がパック時間に収まるなら候補に入れる（時間帯判定はできないので、利用時間だけで可能性を示唆）
	// 今回は「詳細化」と言われているが引数に開始時間がないため、最安値の参考として提示する形にするか迷うが
	// 安全のため「通常・パック」の最安値を採用し、備考でナイトパックに触れる程度にするか、
	// あるいは明らかに安い9時間(0-9)などを適用可能とみなして比較するか。
	// 引数不足のため、ナイトパックは除外するか、あるいは「最大割引」として考慮するか。
	// ここでは安全に、ナイトパックは考慮せず「日中利用」を想定する標準的な比較とする。

	// 推薦判定
	recommendation := ""
	diff := timesTotalCost - bestDcarCost
	if diff > 0 {
		recommendation = "dカーシェア（カリテコ）が " + itoa(diff) + "円 お得です"
	} else if diff < 0 {
		recommendation = "タイムズカーが " + itoa(-diff) + "円 お得です"
	} else {
		recommendation = "両サービス同額です"
	}

	return &CarRentalCost{
		TimesCarCost:       timesTotalCost,
		TimesCarBreakdown:  timesBreakdown,
		DCarShareCost:      bestDcarCost,
		DCarShareBreakdown: bestDcarBreakdown,
		Recommendation:     recommendation,
	}, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	result := ""
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	return result
}
