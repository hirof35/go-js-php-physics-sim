# 🌌 3-Layer Orbital Simulator (Go × PHP × JavaScript)

Go言語、PHP、JavaScriptというそれぞれ異なる強みを持つ3つの言語を組み合わせ、万有引力の法則に基づく天体軌道計算をリアルタイムに行うWebベースの物理シミュレーターです。

単一の言語で完結させず、**「管理」「計算」「描画」**の役割をそれぞれ最適なテクノロジーへ分散配置した、スケーラブルな3層（3-Layer）アーキテクチャの実証モデルとして開発しました。

---
<img width="1900" height="989" alt="スクリーンショット 2026-05-22 203121" src="https://github.com/user-attachments/assets/8941070e-edd5-442b-93fc-4a21adaa434f" />

## 🏗️ アーキテクチャと役割分担 (Design Blueprint)

本システムは、各言語のギークな強みを100%活かせるよう、以下の三権分立的な設計を採用しています。

[ フロントエンド: JavaScript (HTML5 Canvas) ]
│            ▲
(操作・初期化)    (毎秒60回のリアルタイム座標受信) -> WebSocket
▼            │
[ バックエンド / 計算エンジン: Go (Goroutine) ]
│
(起動パラメータの仲介)
▼
[ Webサーバー / 永続化層: PHP (PDO / MySQL) ]


### 1. 🐘 PHP (Data Management Layer)
* **役割**: システム管理およびデータの永続化
* **特徴**: 認証や設定データの読み書きなど、堅牢性が求められるWebリクエストを処理。ユーザーが保存した「お気に入りの宇宙パラメータ（質量や初速）」をMySQLから安全に引き出し、フロントエンドへ受け渡します。

### 2. 🐹 Go (High-Speed Physics Engine)
* **役割**: 秒間60フレームの超高速物理演算、およびWebSocketによるリアルタイム配信
* **特徴**: 万有引力の方程式 $F = G \frac{m_1 m_2}{r^2}$ の連続計算をバックエンドで担当。低メモリ・超高速な並行処理（Ticker/Goroutine）を活かし、通信負荷を最小限に抑えながらクライアントへミリ秒単位で同期データを送り続けます。

### 3. 🎨 JavaScript (Presentation & Interaction Layer)
* **役割**: ユーザーインターフェース（UI）の提供と、受信データのスタンプ描画
* **特徴**: 計算処理を一切行わず、Goから届いた座標データを `HTML5 Canvas` 上にただプロット（描画）することに特化。ブラウザ側のCPU負荷を極限まで減らし、極めて滑らかなアニメーションを実現します。

---

## 物理演算モデル：万有引力の法則
シミュレーターのコアでは、ニュートンの万有引力の方程式に基づき、毎フレーム以下の計算を行っています。

1. 2天体間の距離 $r = \sqrt{\Delta x^2 + \Delta y^2}$ の算出
2. 引力 $F = G \frac{M}{r^2}$ から、各軸への加速度（$a_x, a_y$）への分解
3. 加速度による速度ベクトル（$v_x, v_y$）の更新、および座標の移動

初速の設定によって、**「美しい円軌道」「彗星のような楕円軌道」**、あるいは重力を振り切って無限の彼方へ消え去る**「脱出速度（第二宇宙速度）」**などの挙動が、近似計算によってリアルに再現されます。

---

## 🛠️ 環境構築・実行手順 (Setup)

### 1. データベースの準備
MySQL（またはMariaDB）にデータベースとテーブルを作成し、初期データを投入します。
```sql
CREATE DATABASE physics_sim;
USE physics_sim;

CREATE TABLE user_presets (
    id INT AUTO_INCREMENT PRIMARY KEY,
    preset_name VARCHAR(50) NOT NULL,
    star_mass DOUBLE NOT NULL,
    initial_velocity DOUBLE NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO user_presets (preset_name, star_mass, initial_velocity) VALUES 
('綺麗な円軌道', 5000, 5.0),
('びよーんと伸びる楕円軌道', 5000, 6.5);
2. PHP APIの配置
api.php をApache等の公開ディレクトリ（例: xampp/htdocs/）に配置します。

3. Go物理エンジンの起動
Goのプロジェクトフォルダ内でモジュールを初期化し、外部ライブラリ（gorilla/websocket）を取得してサーバーを起動します。

Bash
go mod init physics-sim
go get [github.com/gorilla/websocket](https://github.com/gorilla/websocket)
go run main.go
サーバーが Port 8080 でスタンバイします。

4. シミュレーションの開始
ブラウザで index.html を開きます。

画面上のセレクトボックスに、PHP経由でDBから読み込まれた設定リストが表示されます。

「シミュレーション開始」を押すとGoとWebSocketが接続され、星の運動がスタートします。

新しいパラメータでの「設定を保存」を押すと、PHP経由で即座にDBに反映されます。

💡 このアーキテクチャの今後の拡張性
多人数同時観測（マルチプレイ）への拡張: Go側で計算を一元管理しているため、同一の空間座標を複数のクライアントへ一斉にブロードキャスト（配信）する「共有型の宇宙空間」へ容易に拡張可能です。

大規模計算の分離: 描画側のマシンスペックに依存しないため、計算処理をクラウド上の強力なインスタンスに逃がし、フロントエンドは非力なスマートフォンブラウザでも同様にサクサク動かすことができます。
