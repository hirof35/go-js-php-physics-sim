<?php
// エラーを隠さず強制的に画面に出す設定
ini_set('display_errors', 1);
ini_set('display_startup_errors', 1);
error_reporting(E_ALL);

header("Access-Control-Allow-Origin: *");
header("Content-Type: application/json; charset=UTF-8");
header("Access-Control-Allow-Methods: GET, POST, OPTIONS");
header("Access-Control-Allow-Headers: Content-Type");

if ($_SERVER['REQUEST_METHOD'] === 'OPTIONS') {
    exit(0);
}

// XAMPPのデフォルト設定
$dsn = "mysql:host=localhost;dbname=physics_sim;charset=utf8mb4";
$username = "root";
$password = "";

try {
    $pdo = new PDO($dsn, $username, $password, [
        PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION,
        PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC
    ]);

    // 【GET】データ取得
    if ($_SERVER['REQUEST_METHOD'] === 'GET') {
        $stmt = $pdo->query("SELECT * FROM user_presets ORDER BY id DESC");
        $presets = $stmt->fetchAll();
        echo json_encode($presets);
        exit;
    }

    // 【POST】データ保存
    if ($_SERVER['REQUEST_METHOD'] === 'POST') {
        $data = json_decode(file_get_contents("php://input"), true);

        if (!isset($data['preset_name']) || !isset($data['star_mass']) || !isset($data['initial_velocity'])) {
            http_response_code(400);
            echo json_encode(["status" => "error", "message" => "Missing parameters"]);
            exit;
        }

        $sql = "INSERT INTO user_presets (preset_name, star_mass, initial_velocity) VALUES (:name, :mass, :vel)";
        $stmt = $pdo->prepare($sql);
        $stmt->execute([
            ':name' => htmlspecialchars($data['preset_name']),
            ':mass' => (float)$data['star_mass'],
            ':vel'  => (float)$data['initial_velocity']
        ]);

        echo json_encode(["status" => "success", "message" => "保存に成功しました！"]);
        exit;
    }

} catch (Exception $e) {
    // エラーが起きたら、500エラーではなく200（正常送信）のフリをしてエラー文をJSONでJSに渡す
    http_response_code(200);
    echo json_encode([
        ["preset_name" => "【警告】DB接続エラー発生", "star_mass" => 5000, "initial_velocity" => 5.0],
        ["preset_name" => $e->getMessage(), "star_mass" => 0, "initial_velocity" => 0]
    ]);
    exit;
}
?>