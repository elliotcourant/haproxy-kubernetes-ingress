package api

import (
	"github.com/haproxytech/client-native/v6/models"
)

func (c *clientNative) CacheCreateIfNotExist(cache models.Cache) error {
	configuration, err := c.nativeAPI.Configuration()
	if err != nil {
		return err
	}
	// Check if cache section already exists.
	_, _, err = configuration.GetCache(*cache.Name, c.activeTransaction)
	if err == nil {
		// Cache already exists, skip creation.
		return nil
	}
	// Create the cache section.
	return configuration.CreateCache(&cache, c.activeTransaction, 0)
}
