package main

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/websocket"
)

// フロントに送信する天体の座標データ構造
type PlanetState struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // クロスドメイン接続を許可
}

func handleSimulation(w http.ResponseWriter, r *http.Request) {
	// 1. JSがURLにくっつけてきたクエリパラメータを取得
	keys := r.URL.Query()

	starMass := 5000.0 // デフォルト値
	if massStr := keys.Get("mass"); massStr != "" {
		starMass, _ = strconv.ParseFloat(massStr, 64)
	}

	initVelocity := 5.0 // デフォルト値
	if vStr := keys.Get("v"); vStr != "" {
		initVelocity, _ = strconv.ParseFloat(vStr, 64)
	}

	// 2. WebSocket接続へのアップグレード
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocketアップグレード失敗:", err)
		return
	}
	defer conn.Close()
	log.Printf("シミュレーション開始 - 太陽の質量: %v, 初期速度: %v\n", starMass, initVelocity)

	// 3. 物理パラメータの初期化
	G := 1.0
	starX, starY := 400.0, 300.0 // 太陽の位置（画面中心）
	pX, pY := 400.0, 150.0       // 惑星の初期位置（太陽の150px上）
	vX, vY := initVelocity, 0.0  // 初速ベクトル（横方向に打ち出す）

	// 60FPSタイマー（16.6ミリ秒ごと）
	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		// 距離の計算
		dx := starX - pX
		dy := starY - pY
		distance := math.Sqrt(dx*dx + dy*dy)

		// 衝突（近づきすぎ）判定
		if distance < 15 {
			// 吸い込まれたら動きを止めて終了
			break
		}

		// 万有引力の計算 (F = G * M / r^2)
		force := (G * starMass) / (distance * distance)

		// 力をX方向、Y方向の加速度に分解
		ax := force * (dx / distance)
		ay := force * (dy / distance)

		// 速度と座標の更新
		vX += ax
		vY += ay
		pX += vX
		pY += vY

		// 座標データをJSONにしてJSに送信
		state := PlanetState{X: pX, Y: pY}
		payload, _ := json.Marshal(state)

		err = conn.WriteMessage(websocket.TextMessage, payload)
		if err != nil {
			log.Println("接続が切断されました")
			break
		}
	}
}

func main() {
	http.HandleFunc("/sim", handleSimulation)
	log.Println("Go 物理演算エンジン（Port: 8080）を起動しました...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}