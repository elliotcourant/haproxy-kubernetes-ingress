package rules

import (
	"errors"

	"github.com/haproxytech/client-native/v6/models"

	"github.com/haproxytech/kubernetes-ingress/pkg/haproxy/api"
)

type ResCacheStore struct {
	CacheName string
}

func (r ResCacheStore) GetType() Type {
	return RES_CACHE_STORE
}

func (r ResCacheStore) Create(client api.HAProxyClient, frontend *models.Frontend, ingressACL string) error {
	if frontend.Mode == "tcp" {
		return errors.New("cache-store cannot be configured in TCP mode")
	}
	httpRule := models.HTTPResponseRule{
		Type:      "cache-store",
		CacheName: r.CacheName,
	}
	return client.FrontendHTTPResponseRuleCreate(0, frontend.Name, httpRule, ingressACL)
}
