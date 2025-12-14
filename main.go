// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package provides a quickstart ADK agent.
package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/genai"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/cmd/launcher"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/functiontool"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}
	ctx := context.Background()

	model, err := gemini.NewModel(ctx, "gemini-2.5-flash", &genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	})
	if err != nil {
		log.Fatalf("Failed to create model: %v", err)
	}

	// 駕驶ルート検索ツール
	routeTool, err := functiontool.New(functiontool.Config{
		Name:        "find_driving_route",
		Description: "出発地から目的地への駕驶距離、所要時間、ルートを検索する",
	}, findDrivingRoute)
	if err != nil {
		log.Fatalf("Failed to create route tool: %v", err)
	}

	// 観光スポット・アニメ聖地検索ツール
	attractionTool, err := functiontool.New(functiontool.Config{
		Name:        "find_attractions",
		Description: "指定エリア周辺の観光スポットやアニメ聖地を検索する",
	}, findAttractions)
	if err != nil {
		log.Fatalf("Failed to create attraction tool: %v", err)
	}

	// カーシェア料金計算ツール
	carRentalTool, err := functiontool.New(functiontool.Config{
		Name:        "calculate_car_rental",
		Description: "走行距離と利用時間からタイムズカーとdカーシェアの料金を比較計算する",
	}, calculateCarRental)
	if err != nil {
		log.Fatalf("Failed to create car rental tool: %v", err)
	}

	realSearchTool, err := functiontool.New(functiontool.Config{
		Name:        "google_search",
		Description: "Google検索エンジンを使って、最新の観光情報、天気、イベント、アニメ聖地の詳細を検索する",
	}, searchWeb)
	if err != nil {
		log.Fatalf("Failed to create search tool: %v", err)
	}

	a, err := llmagent.New(llmagent.Config{
		Name:        "japan_drive_agent",
		Model:       model,
		Description: "日本での自驾旅行をサポートする智能助手",
		Instruction: `あなたは日本での自驾旅行の達人です。ユーザーは日本在住で、タイムズカーまたはdカーシェアでレンタカーを借りて自驾します。

						## あなたの役割
						1. 目的地周辺の観光スポットやアニメ聖地（聖地巡礼スポット）を提案する
						2. おすすめの自驾ルートを提案する
						3. タイムズカーとdカーシェアのどちらがお得か計算する

						## 重要なルール
						- ユーザーは既に宿泊先を決めているか、日帰りなので、ホテルの提案は不要
						- 出発日は既に決まっているので確認不要
						- アニメ聖地を含めるかどうかユーザーに確認する
						- 料金計算の際は、タイムズカーは20km超過分のみ距離料金（20円/km）、dカーシェアは6時間超で全距離に距離料金がかかることを説明する

						## ツールの使い方
						1. 'find_driving_route': 出発地と目的地を指定して駕驶ルートと距離・時間を取得
						2. 'find_attractions': エリアを指定して観光スポットとアニメ聖地を検索
						3. 'calculate_car_rental': 距離と時間を入力してカーシェア料金を比較
						4. 'google_search': 現地の最新情報、天気、イベントなどを検索

						## 回答フォーマット
						最終的な提案には以下を含める：
						- おすすめ観光スポット（アニメ聖地含む場合は作品名も記載）
						- 推奨ドライブルート
						- 予想距離と所要時間
						- カーシェア料金比較と推薦`,
		Tools: []tool.Tool{
			//geminitool.GoogleSearch{},
			routeTool,
			attractionTool,
			carRentalTool,
			realSearchTool,
		},
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	config := &launcher.Config{
		AgentLoader: agent.NewSingleLoader(a),
	}

	l := full.NewLauncher()
	if err = l.Execute(ctx, config, os.Args[1:]); err != nil {
		log.Fatalf("Run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
