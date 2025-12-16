# Travel Planner Agent (Japan Drive)

日本での自驾（ドライブ）旅行を強力にサポートするAIエージェントです。Google Gemini モデルを搭載し、Google GenAI SDK (ADK) を使用して構築されています。

このエージェントは、旅行計画、ルート案内、観光スポットの提案、さらにカーシェアリングサービスの料金比較まで、ドライバーに役立つ情報を提供します。

## ✨ 特徴

1.  **ドライブルート検索 (`find_driving_route`)**
    *   出発地から目的地までの距離、所要時間、最適なルートを検索します。
    *   渋滞状況も考慮した案内が可能です（現在はモックアップとして機能）。

2.  **観光スポット・アニメ聖地検索 (`find_attractions`)**
    *   指定したエリア周辺の観光名所や、アニメ作品の舞台となった「聖地」を提案します。

3.  **カーシェア料金比較 (`calculate_car_rental`)**
    *   **タイムズカー** と **dカーシェア（カリテコ）** の料金体系に基づき、利用時間と走行距離から最もお得なプランを自動計算・比較します。
    *   時間料金、距離料金、パック料金を考慮した精度の高いシミュレーションを行います。

4.  **リアルタイムWeb検索 (`google_search`)**
    *   Google Custom Search API を使用して、最新の天気予報、イベント情報、現地ニュースなどを取得します。

## 🛠️ 必要要件

*   Go (go.mod で指定されたバージョン、例: 1.25.5)
*   Google API Key (Gemini API および Custom Search API用)
*   Google Custom Search Engine ID (CX)

## 🚀 セットアップ

1.  **リポジトリのクローン**
    ```bash
    git clone https://github.com/nn10n10/japan-drive-rentcar-agent.git
    cd japan-drive-rentcar-agent
    ```

2.  **環境変数の設定**
    プロジェクトルートに `.env` ファイルを作成し、以下の情報を入力してください。

    ```env
    GOOGLE_API_KEY=あなたのAPIキー
    GOOGLE_SEARCH_CX=あなたの検索エンジンID
    ```
    *   `GOOGLE_API_KEY`: Google AI Studio または Google Cloud Console で取得できます。
    *   `GOOGLE_SEARCH_CX`: Programmable Search Engine で検索エンジンを作成し、IDを取得してください。

3.  **依存関係のインストール**
    ```bash
    go mod download
    ```

## ▶️ 実行方法

コマンドラインから引数として旅行の要望を伝えて実行します。

```bash
go run . "鎌倉へドライブに行きたいです。アニメ聖地も含めてプランを立てて。"
```

または、ビルドしてから実行することも可能です。

```bash
go build -o travel-planner.exe
./travel-planner.exe "箱根の日帰りドライブプランを教えて。カーシェアを使います。"
```

## 📂 プロジェクト構成

*   `main.go`: エージェントのエントリーポイント。Geminiモデルの初期化、ツールの定義、エージェントの設定を行います。
*   `tools.go`: 各種ツール（検索、ルート計算、観光地検索、カーシェア計算）の実装が含まれています。
*   `go.mod`: Goモジュールの依存関係定義ファイル。

## 📜 ライセンス

Apache License 2.0
