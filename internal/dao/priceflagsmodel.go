package dao

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ PriceFlagsModel = (*customPriceFlagsModel)(nil)

type (
	// PriceFlagsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customPriceFlagsModel.
	PriceFlagsModel interface {
		priceFlagsModel
		withSession(session sqlx.Session) PriceFlagsModel
	}

	customPriceFlagsModel struct {
		*defaultPriceFlagsModel
	}
)

// NewPriceFlagsModel returns a model for the database table.
func NewPriceFlagsModel(conn sqlx.SqlConn) PriceFlagsModel {
	return &customPriceFlagsModel{
		defaultPriceFlagsModel: newPriceFlagsModel(conn),
	}
}

func (m *customPriceFlagsModel) withSession(session sqlx.Session) PriceFlagsModel {
	return NewPriceFlagsModel(sqlx.NewSqlConnFromSession(session))
}
