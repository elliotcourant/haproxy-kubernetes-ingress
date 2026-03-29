package ingress

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/haproxytech/kubernetes-ingress/pkg/haproxy/rules"
	"github.com/haproxytech/kubernetes-ingress/pkg/store"
)

func TestResponseCache_Enable(t *testing.T) {
	tests := []struct {
		name        string
		annotations map[string]string
		ingress     *store.Ingress
		wantErr     bool
		wantRules   int
		wantName    string
	}{
		{
			name: "cache enabled with defaults",
			annotations: map[string]string{
				"cache-enable": "true",
			},
			ingress: &store.Ingress{
				IngressCore: store.IngressCore{
					Namespace: "default",
					Name:      "my-app",
				},
			},
			wantRules: 2,
			wantName:  "cache-default-my-app",
		},
		{
			name: "cache explicitly disabled",
			annotations: map[string]string{
				"cache-enable": "false",
			},
			ingress: &store.Ingress{
				IngressCore: store.IngressCore{
					Namespace: "default",
					Name:      "my-app",
				},
			},
			wantRules: 0,
		},
		{
			name:        "cache not set (default false)",
			annotations: map[string]string{},
			ingress: &store.Ingress{
				IngressCore: store.IngressCore{
					Namespace: "default",
					Name:      "my-app",
				},
			},
			wantRules: 0,
		},
		{
			name: "nil ingress uses global cache name",
			annotations: map[string]string{
				"cache-enable": "true",
			},
			ingress:   nil,
			wantRules: 2,
			wantName:  "cache-global",
		},
		{
			name: "cache-max-age without cache-enable",
			annotations: map[string]string{
				"cache-max-age": "120s",
			},
			ingress: &store.Ingress{
				IngressCore: store.IngressCore{
					Namespace: "default",
					Name:      "my-app",
				},
			},
			wantErr:   true,
			wantRules: 0,
		},
		{
			name: "cache-max-object-size without cache-enable",
			annotations: map[string]string{
				"cache-max-object-size": "8192",
			},
			ingress: &store.Ingress{
				IngressCore: store.IngressCore{
					Namespace: "default",
					Name:      "my-app",
				},
			},
			wantErr:   true,
			wantRules: 0,
		},
		{
			name: "cache-total-max-size without cache-enable",
			annotations: map[string]string{
				"cache-total-max-size": "64",
			},
			ingress: &store.Ingress{
				IngressCore: store.IngressCore{
					Namespace: "default",
					Name:      "my-app",
				},
			},
			wantErr:   true,
			wantRules: 0,
		},
		{
			name: "invalid cache-total-max-size too large",
			annotations: map[string]string{
				"cache-enable":         "true",
				"cache-total-max-size": "5000",
			},
			ingress: &store.Ingress{
				IngressCore: store.IngressCore{
					Namespace: "default",
					Name:      "my-app",
				},
			},
			wantErr:   true,
			wantRules: 2, // rules added by cache-enable before error
		},
		{
			name: "invalid cache-total-max-size zero",
			annotations: map[string]string{
				"cache-enable":         "true",
				"cache-total-max-size": "0",
			},
			ingress: &store.Ingress{
				IngressCore: store.IngressCore{
					Namespace: "default",
					Name:      "my-app",
				},
			},
			wantErr:   true,
			wantRules: 2,
		},
		{
			name: "invalid cache-enable value",
			annotations: map[string]string{
				"cache-enable": "notabool",
			},
			ingress: &store.Ingress{
				IngressCore: store.IngressCore{
					Namespace: "default",
					Name:      "my-app",
				},
			},
			wantErr:   true,
			wantRules: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rulesList := &rules.List{}
			responseCache := NewResponseCache(rulesList, tt.ingress)

			annotationOrder := []string{
				"cache-enable",
				"cache-max-age",
				"cache-max-object-size",
				"cache-total-max-size",
			}

			var lastErr error
			for _, annName := range annotationOrder {
				if _, ok := tt.annotations[annName]; ok {
					ann := responseCache.NewAnnotation(annName)
					if err := ann.Process(store.K8s{}, tt.annotations); err != nil {
						lastErr = err
					}
				}
			}

			if tt.wantErr {
				assert.Error(t, lastErr)
			} else {
				assert.NoError(t, lastErr)
			}
			assert.Equal(t, tt.wantRules, len(*rulesList))

			if tt.wantName != "" && responseCache.cacheUse != nil {
				assert.Equal(t, tt.wantName, responseCache.cacheUse.CacheName)
				assert.Equal(t, tt.wantName, responseCache.cacheStore.CacheName)
			}
		})
	}
}

func TestResponseCache_FullConfiguration(t *testing.T) {
	rulesList := &rules.List{}
	ing := &store.Ingress{
		IngressCore: store.IngressCore{
			Namespace: "production",
			Name:      "api-gateway",
		},
	}
	responseCache := NewResponseCache(rulesList, ing)

	annotations := map[string]string{
		"cache-enable":          "true",
		"cache-max-age":         "300s",
		"cache-max-object-size": "8192",
		"cache-total-max-size":  "64",
	}

	annotationOrder := []string{
		"cache-enable",
		"cache-max-age",
		"cache-max-object-size",
		"cache-total-max-size",
	}

	for _, annName := range annotationOrder {
		ann := responseCache.NewAnnotation(annName)
		err := ann.Process(store.K8s{}, annotations)
		require.NoError(t, err)
	}

	assert.Equal(t, 2, len(*rulesList))
	assert.NotNil(t, responseCache.cacheUse)
	assert.NotNil(t, responseCache.cacheStore)
	assert.Equal(t, "cache-production-api-gateway", responseCache.cacheUse.CacheName)
	assert.Equal(t, "cache-production-api-gateway", responseCache.cacheStore.CacheName)
	assert.Equal(t, int64(300), responseCache.cacheUse.MaxAge)
	assert.Equal(t, int64(8192), responseCache.cacheUse.MaxObjectSize)
	assert.Equal(t, int64(64), responseCache.cacheUse.TotalMaxSize)
}

func TestResponseCache_InvalidMaxAge(t *testing.T) {
	rulesList := &rules.List{}
	ing := &store.Ingress{
		IngressCore: store.IngressCore{
			Namespace: "default",
			Name:      "my-app",
		},
	}
	responseCache := NewResponseCache(rulesList, ing)

	// Enable cache first.
	ann := responseCache.NewAnnotation("cache-enable")
	err := ann.Process(store.K8s{}, map[string]string{"cache-enable": "true"})
	require.NoError(t, err)

	// Try invalid max-age.
	ann = responseCache.NewAnnotation("cache-max-age")
	err = ann.Process(store.K8s{}, map[string]string{"cache-max-age": "notaduration"})
	assert.Error(t, err)
}
