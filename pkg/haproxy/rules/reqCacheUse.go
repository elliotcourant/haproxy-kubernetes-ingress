package rules

import (
	"errors"
	"fmt"

	"github.com/haproxytech/client-native/v6/models"

	"github.com/haproxytech/kubernetes-ingress/pkg/haproxy/api"
	"github.com/haproxytech/kubernetes-ingress/pkg/utils"
)

type ReqCacheUse struct {
	CacheName     string
	MaxAge        int64 // seconds
	MaxObjectSize int64 // bytes
	TotalMaxSize  int64 // MB
}

const (
	defaultCacheMaxAge        = 60   // 60 seconds
	defaultCacheMaxObjectSize = 4096 // 4KB
	defaultCacheTotalMaxSize  = 4    // 4MB
)

func (r ReqCacheUse) GetType() Type {
	return REQ_CACHE_USE
}

func (r ReqCacheUse) Create(client api.HAProxyClient, frontend *models.Frontend, ingressACL string) error {
	if frontend.Mode == "tcp" {
		return errors.New("cache-use cannot be configured in TCP mode")
	}

	r.applyDefaults()

	// Create cache section if it doesn't already exist.
	cache := models.Cache{
		Name:          utils.PtrString(r.CacheName),
		TotalMaxSize:  r.TotalMaxSize,
		MaxAge:        r.MaxAge,
		MaxObjectSize: r.MaxObjectSize,
	}
	err := client.CacheCreateIfNotExist(cache)
	if err != nil {
		return fmt.Errorf("failed to create cache section '%s': %w", r.CacheName, err)
	}

	// Create cache filter on the frontend if not already present.
	if !r.cacheFilterExists(client, frontend.Name) {
		filter := models.Filter{
			Type:      "cache",
			CacheName: r.CacheName,
		}
		err = client.FilterCreate(0, "frontend", frontend.Name, filter)
		if err != nil {
			return fmt.Errorf("failed to create cache filter on frontend '%s': %w", frontend.Name, err)
		}
	}

	// Create cache-use HTTP request rule.
	httpRule := models.HTTPRequestRule{
		Type:      "cache-use",
		CacheName: r.CacheName,
	}
	return client.FrontendHTTPRequestRuleCreate(0, frontend.Name, httpRule, ingressACL)
}

func (r ReqCacheUse) cacheFilterExists(client api.HAProxyClient, frontendName string) bool {
	filters, err := client.FiltersGet("frontend", frontendName)
	if err != nil {
		return false
	}
	for _, f := range filters {
		if f.Type == "cache" && f.CacheName == r.CacheName {
			return true
		}
	}
	return false
}

func (r *ReqCacheUse) applyDefaults() {
	if r.MaxAge == 0 {
		r.MaxAge = defaultCacheMaxAge
	}
	if r.MaxObjectSize == 0 {
		r.MaxObjectSize = defaultCacheMaxObjectSize
	}
	if r.TotalMaxSize == 0 {
		r.TotalMaxSize = defaultCacheTotalMaxSize
	}
}
