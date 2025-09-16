package config

type IpLimitConfig struct {
	KeyPrefix     string `json:",default=iplimit"`
	MaxRequests   int    `json:",default=20"` // 每周期最大请求数
	PeriodSeconds int    `json:",default=60"` // 周期秒数
}
