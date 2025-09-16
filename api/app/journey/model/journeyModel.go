package model

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ JourneyModel = (*customJourneyModel)(nil)

type (
	// JourneyModel is an interface to be customized, add more methods here,
	// and implement the added methods in customJourneyModel.
	JourneyModel interface {
		journeyModel
	}

	customJourneyModel struct {
		*defaultJourneyModel
	}
)

// NewJourneyModel returns a model for the database table.
func NewJourneyModel(conn sqlx.SqlConn, c cache.CacheConf, opts ...cache.Option) JourneyModel {
	return &customJourneyModel{
		defaultJourneyModel: newJourneyModel(conn, c, opts...),
	}
}
