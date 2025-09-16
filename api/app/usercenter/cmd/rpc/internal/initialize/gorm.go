package initialize

import (
	"car/app/usercenter/cmd/rpc/internal/config"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func Gorm(c config.Config) *gorm.DB {
	logFile := os.Stdout
	if c.Mode == "pro" {
		logFile, _ = os.OpenFile(c.Log.Path+"/sql.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	}
	newLogger := logger.New(
		log.New(logFile, "\r\n", log.LstdFlags), // io writer（日志输出的目标，前缀和日志包含的内容——译者注）
		logger.Config{
			SlowThreshold:             time.Second, // 慢 SQL 阈值
			LogLevel:                  logger.Info, // 日志级别
			IgnoreRecordNotFoundError: true,        // 忽略ErrRecordNotFound（记录未找到）错误
			Colorful:                  false,       // 禁用彩色打印
		},
	)
	db, err := gorm.Open(mysql.Open(c.DB.DataSource), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",   // 表名前缀
			SingularTable: true, // 使用单数表名，启用该选项，此时，`User` 的表名应该是 `t_user`
		},
		Logger: newLogger,
	})
	if err != nil {
		panic(err)
	}
	return db
}
