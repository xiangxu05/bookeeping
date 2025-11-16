package dao

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ MarketItemStatsModel = (*customMarketItemStatsModel)(nil)

type (
	// MarketItemStatsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMarketItemStatsModel.
	MarketItemStatsModel interface {
		marketItemStatsModel
		withSession(session sqlx.Session) MarketItemStatsModel
	}

	customMarketItemStatsModel struct {
		*defaultMarketItemStatsModel
	}
)

// NewMarketItemStatsModel returns a model for the database table.
func NewMarketItemStatsModel(conn sqlx.SqlConn) MarketItemStatsModel {
	return &customMarketItemStatsModel{
		defaultMarketItemStatsModel: newMarketItemStatsModel(conn),
	}
}

func (m *customMarketItemStatsModel) withSession(session sqlx.Session) MarketItemStatsModel {
	return NewMarketItemStatsModel(sqlx.NewSqlConnFromSession(session))
}
