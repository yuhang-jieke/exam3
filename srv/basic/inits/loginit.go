package inits

import (
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/yuhang-jieke/exam3/srv/basic/config"
)

func LogInit() {
	// 日志文件路径
	logDir := "logs"
	logPath := filepath.Join(logDir, "consumer.log")

	// 创建日志目录
	err := os.MkdirAll(logDir, 0755)
	if err != nil {
		log.Fatalf("创建日志目录失败: %v", err)
	}

	// 打开日志文件（追加模式）
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("打开日志文件失败: %v", err)
	}

	config.LogFile = logFile

	// 同时输出到文件和控制台
	multiWriter := io.MultiWriter(os.Stdout, logFile)
	log.SetOutput(multiWriter)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	log.Println("[LogInit] ✅ 日志系统初始化成功（同时输出到控制台和文件）")
}
