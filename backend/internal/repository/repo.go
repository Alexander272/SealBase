package repository

import (
	"github.com/Alexander272/SealBase/backend/internal/repository/postgres"
	"github.com/jmoiron/sqlx"
)

type RuleItem interface {
	postgres.RuleItem
}
type Rule interface {
	postgres.Rule
}
type Role interface {
	postgres.Role
}
type Users interface {
	postgres.User
}

type Repository struct {
	RuleItem
	Rule
	Role
	Users
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		RuleItem: postgres.NewRuleItemRepo(db),
		Rule:     postgres.NewRuleRepo(db),
		Role:     postgres.NewRoleRepo(db),
		Users:    postgres.NewUserRepo(db),
	}
}
