package dao

import "github.com/zeromicro/go-zero/core/stores/sqlx"

var _ ItemsModel = (*customItemsModel)(nil)

type (
	// ItemsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customItemsModel.
	ItemsModel interface {
		itemsModel
		withSession(session sqlx.Session) ItemsModel
	}

	customItemsModel struct {
		*defaultItemsModel
	}
)

// NewItemsModel returns a model for the database table.
func NewItemsModel(conn sqlx.SqlConn) ItemsModel {
	return &customItemsModel{
		defaultItemsModel: newItemsModel(conn),
	}
}

func (m *customItemsModel) withSession(session sqlx.Session) ItemsModel {
	return NewItemsModel(sqlx.NewSqlConnFromSession(session))
}
