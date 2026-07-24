package main

import (
	"net/http"
)

func main() {

	//创建路由器
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", Handler)

	//监听函数
	err := http.ListenAndServe("127.0.0.1:8080", mux)//设置监听端口
	if err != nil {
		panic(err)
	}
}

// HTTP请求处理函数
func (w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte(`{"error":"Method not allowed"}`))
		return
	}
}


// 接收字符串，返回字符串长度
func length(text string) int {
	return len(text)
}