package services

import (
	"github.com/Alexander272/SealBase/backend/internal/repository"
	"github.com/Alexander272/SealBase/backend/pkg/auth"
)

type Services struct {
	RuleItem
	Rule
	Role
	User
	Permission
	Session
}

type Deps struct {
	Repo     *repository.Repository
	Keycloak *auth.KeycloakClient
}

func NewServices(deps *Deps) *Services {
	ruleItem := NewRuleItemService(deps.Repo.RuleItem)
	rule := NewRuleService(deps.Repo.Rule, ruleItem)
	role := NewRoleService(deps.Repo.Role)

	user := NewUserService(&UsersDeps{Repo: deps.Repo.Users, Keycloak: deps.Keycloak, Role: role})
	session := NewSessionService(deps.Keycloak, user)
	permission := NewPermissionService("configs/privacy.conf", rule, role)

	return &Services{
		RuleItem: ruleItem,
		Rule:     rule,
		Role:     role,

		User:       user,
		Permission: permission,
		Session:    session,
	}
}
