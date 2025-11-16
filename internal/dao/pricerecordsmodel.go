package dao

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ PriceRecordsModel = (*customPriceRecordsModel)(nil)

type (
	// PriceRecordsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPriceRecordsModel.
	PriceRecordsModel interface {
		priceRecordsModel
		withSession(session sqlx.Session) PriceRecordsModel
	}

	customPriceRecordsModel struct {
		*defaultPriceRecordsModel
	}
)

// NewPriceRecordsModel returns a model for the database table.
func NewPriceRecordsModel(conn sqlx.SqlConn) PriceRecordsModel {
	return &customPriceRecordsModel{
		defaultPriceRecordsModel: newPriceRecordsModel(conn),
	}
}

func (m *customPriceRecordsModel) withSession(session sqlx.Session) PriceRecordsModel {
	return NewPriceRecordsModel(sqlx.NewSqlConnFromSession(session))
}
