package main

import (
	"fmt"
	"net/http"
	"sui-admin/pkg/logger"
	"sui-admin/pkg/setting"
	"sui-admin/router"
)

func main() {
	logger.InitLogger(setting.RunMode)
	defer logger.Log.Sync() // 进程退出时才执行

	r := router.InitRouter()
	s := &http.Server{
		Addr:           fmt.Sprintf(":%d", setting.HTTPPort),
		Handler:        r,
		ReadTimeout:    setting.ReadTimeout,
		WriteTimeout:   setting.WriteTimeout,
		MaxHeaderBytes: 1 << 20,
	}

	s.ListenAndServe()
}
