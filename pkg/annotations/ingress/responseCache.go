package ingress

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/haproxytech/kubernetes-ingress/pkg/annotations/common"
	"github.com/haproxytech/kubernetes-ingress/pkg/haproxy/rules"
	"github.com/haproxytech/kubernetes-ingress/pkg/store"
	"github.com/haproxytech/kubernetes-ingress/pkg/utils"
)

type ResponseCache struct {
	cacheUse   *rules.ReqCacheUse
	cacheStore *rules.ResCacheStore
	rules      *rules.List
	ingress    *store.Ingress
}

type ResponseCacheAnn struct {
	parent *ResponseCache
	name   string
}

func NewResponseCache(r *rules.List, i *store.Ingress) *ResponseCache {
	return &ResponseCache{rules: r, ingress: i}
}

func (p *ResponseCache) NewAnnotation(n string) ResponseCacheAnn {
	return ResponseCacheAnn{
		name:   n,
		parent: p,
	}
}

func (p *ResponseCache) cacheName() string {
	if p.ingress == nil {
		return "cache-global"
	}
	return fmt.Sprintf("cache-%s-%s", p.ingress.Namespace, p.ingress.Name)
}

func (a ResponseCacheAnn) GetName() string {
	return a.name
}

func (a ResponseCacheAnn) Process(k store.K8s, annotations ...map[string]string) (err error) {
	input := common.GetValue(a.GetName(), annotations...)
	if input == "" {
		return nil
	}

	switch a.name {
	case "cache-enable":
		enabled, errBool := utils.GetBoolValue(input, "cache-enable")
		if errBool != nil {
			return errBool
		}
		if !enabled {
			return nil
		}
		cacheName := a.parent.cacheName()
		a.parent.cacheUse = &rules.ReqCacheUse{CacheName: cacheName}
		a.parent.cacheStore = &rules.ResCacheStore{CacheName: cacheName}
		a.parent.rules.Add(a.parent.cacheUse)
		a.parent.rules.Add(a.parent.cacheStore)
	case "cache-max-age":
		if a.parent.cacheUse == nil {
			return errors.New("cache-max-age requires cache-enable to be set")
		}
		var duration *int64
		duration, err = utils.ParseTime(input)
		if err != nil {
			return err
		}
		// Convert milliseconds to seconds for HAProxy cache max-age.
		a.parent.cacheUse.MaxAge = *duration / 1000
	case "cache-max-object-size":
		if a.parent.cacheUse == nil {
			return errors.New("cache-max-object-size requires cache-enable to be set")
		}
		var value int64
		value, err = strconv.ParseInt(input, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid cache-max-object-size value: %w", err)
		}
		a.parent.cacheUse.MaxObjectSize = value
	case "cache-total-max-size":
		if a.parent.cacheUse == nil {
			return errors.New("cache-total-max-size requires cache-enable to be set")
		}
		var value int64
		value, err = strconv.ParseInt(input, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid cache-total-max-size value: %w", err)
		}
		if value < 1 || value > 4095 {
			return fmt.Errorf("cache-total-max-size must be between 1 and 4095 MB, got %d", value)
		}
		a.parent.cacheUse.TotalMaxSize = value
	default:
		err = fmt.Errorf("unknown cache annotation '%s'", a.name)
	}
	return err
}
