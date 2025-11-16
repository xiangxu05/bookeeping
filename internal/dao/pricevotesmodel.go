package dao

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ PriceVotesModel = (*customPriceVotesModel)(nil)

type (
	// PriceVotesModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPriceVotesModel.
	PriceVotesModel interface {
		priceVotesModel
		withSession(session sqlx.Session) PriceVotesModel
	}

	customPriceVotesModel struct {
		*defaultPriceVotesModel
	}
)

// NewPriceVotesModel returns a model for the database table.
func NewPriceVotesModel(conn sqlx.SqlConn) PriceVotesModel {
	return &customPriceVotesModel{
		defaultPriceVotesModel: newPriceVotesModel(conn),
	}
}

func (m *customPriceVotesModel) withSession(session sqlx.Session) PriceVotesModel {
	return NewPriceVotesModel(sqlx.NewSqlConnFromSession(session))
}
