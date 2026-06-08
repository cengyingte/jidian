package globe

import "yldetection/models"

func SetPlatInfos(platInfo models.PlatInfo) {
	Globe.m.Lock()
	defer Globe.m.Unlock()
	Globe.platInfo = platInfo
}
