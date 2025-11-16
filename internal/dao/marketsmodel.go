package dao

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ MarketsModel = (*customMarketsModel)(nil)

type (
	// MarketsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customMarketsModel.
	MarketsModel interface {
		marketsModel
		withSession(session sqlx.Session) MarketsModel
	}

	customMarketsModel struct {
		*defaultMarketsModel
	}
)

// NewMarketsModel returns a model for the database table.
func NewMarketsModel(conn sqlx.SqlConn) MarketsModel {
	return &customMarketsModel{
		defaultMarketsModel: newMarketsModel(conn),
	}
}

func (m *customMarketsModel) withSession(session sqlx.Session) MarketsModel {
	return NewMarketsModel(sqlx.NewSqlConnFromSession(session))
}
