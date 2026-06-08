package mplatform

import (
	"sync"
	"yljd/models"
)

var (
	mux            sync.RWMutex
	mPlatformTable map[string]*models.PlatformTable
)

func init() {
	mPlatformTable = make(map[string]*models.PlatformTable)
}

func GetPlatformByUser(user_data string) *models.PlatformTable {
	var platformTable *models.PlatformTable
	mux.RLock()
	value, ok := mPlatformTable[user_data]
	mux.RUnlock()
	if ok {
		platformTable = value
	} else {
		temp, err := models.GetPlatformByUser(user_data, false)
		if err == nil {
			platformTable = &temp
			mux.Lock()
			mPlatformTable[user_data] = platformTable
			mux.Unlock()
		} else {
			mux.Lock()
			mPlatformTable[user_data] = nil
			mux.Unlock()
		}
	}

	return platformTable
}
