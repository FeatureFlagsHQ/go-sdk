package client

import (
	"fmt"
	"time"

	"github.com/FeatureFlagsHQ/go-sdk/internal/logger"
	"github.com/FeatureFlagsHQ/go-sdk/internal/utils"
)

func (c *Client) pollingWorker() {
	defer c.wg.Done()
	logger.GetLogger().Debug("Polling worker started")

	ticker := time.NewTicker(PollingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopChan:
			logger.GetLogger().Debug("Polling worker stopped")
			return
		case <-ticker.C:
			select {
			case <-c.stopChan:
				logger.GetLogger().Debug("Polling worker stopped")
				return
			default:
			}

			c.flagsMutex.RLock()
			oldFlags := make(map[string]Flag)
			for k, v := range c.flags {
				oldFlags[k] = v
			}
			c.flagsMutex.RUnlock()

			if newFlags := c.fetchFlags(); newFlags != nil {
				c.flagsMutex.Lock()
				if c.onFlagChange != nil {
					for flagName, newFlag := range newFlags {
						if oldFlag, exists := oldFlags[flagName]; exists {
							if !utils.CompareValues(oldFlag.Value, newFlag.Value) {
								go func(name string, oldVal, newVal interface{}) {
									defer func() {
										if r := recover(); r != nil {
											logger.GetLogger().Error(fmt.Sprintf("Error in flag change callback: %v", r))
										}
									}()
									c.onFlagChange(name, oldVal, newVal)
								}(flagName, oldFlag.Value, newFlag.Value)
							}
						}
					}
				}

				for k, v := range newFlags {
					c.flags[k] = v
				}
				c.flagsMutex.Unlock()

				now := time.Now()
				c.statsMutex.Lock()
				c.stats.LastSync = &now
				c.statsMutex.Unlock()

				logger.GetLogger().Debug("Updated flags from polling")
			}
		}
	}
}

func (c *Client) logUploadWorker() {
	defer c.wg.Done()
	logger.GetLogger().Debug("Log upload worker started")

	ticker := time.NewTicker(LogUploadInterval)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopChan:
			logger.GetLogger().Debug("Log upload worker stopped")
			return
		case <-ticker.C:
			select {
			case <-c.stopChan:
				logger.GetLogger().Debug("Log upload worker stopped")
				return
			default:
			}

			c.uploadLogs()
		}
	}
}
