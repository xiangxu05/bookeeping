package dao

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ MarketRatingsModel = (*customMarketRatingsModel)(nil)

type (
	// MarketRatingsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMarketRatingsModel.
	MarketRatingsModel interface {
		marketRatingsModel
		withSession(session sqlx.Session) MarketRatingsModel
	}

	customMarketRatingsModel struct {
		*defaultMarketRatingsModel
	}
)

// NewMarketRatingsModel returns a model for the database table.
func NewMarketRatingsModel(conn sqlx.SqlConn) MarketRatingsModel {
	return &customMarketRatingsModel{
		defaultMarketRatingsModel: newMarketRatingsModel(conn),
	}
}

func (m *customMarketRatingsModel) withSession(session sqlx.Session) MarketRatingsModel {
	return NewMarketRatingsModel(sqlx.NewSqlConnFromSession(session))
}
