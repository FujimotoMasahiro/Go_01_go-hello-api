// Package main は、HTTPサーバーを起動して `/hello` パスにアクセスすると "Hello, world!" を返す簡単なWebアプリケーションです。
package main

import (
	"fmt"      // フォーマット関連（出力など）を提供
	"net/http" // HTTPサーバー関連の機能を提供
)

// helloHandler は "/hello" に対応するHTTPハンドラ関数です。
// GETメソッドでアクセスされたときに "Hello, world!" をレスポンスとして返します。
// 他のメソッドでアクセスされた場合は 405 Method Not Allowed を返します。
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// GETメソッド以外のリクエストを拒否
	if r.Method != http.MethodGet {
		// HTTPエラーをレスポンスとして返す（405 Method Not Allowed）
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// クライアントに "Hello, world!" を返す
	fmt.Fprint(w, "Hello, world!")
}

func main() {
	// "/hello" パスへのリクエストに対して helloHandler を呼び出すよう設定
	http.HandleFunc("/hello", helloHandler)

	// サーバーが起動したことを表示
	fmt.Println("Server is running at http://localhost:8080")

	// ポート8080でHTTPサーバーを起動
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		// サーバー起動時にエラーが発生した場合はエラーメッセージを表示
		fmt.Println("Error starting server:", err)
	}
}
