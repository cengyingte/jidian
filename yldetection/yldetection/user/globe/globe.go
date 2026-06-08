package globe

import (
	"sync"
	"yldetection/models"
	"yldetection/models/mmmm"
)

type GlobeT struct {
	// Group  string `json:"group"`
	// ParkNo string `json:"parkNo"`
	// Imei   string `json:"imei"`

	m         sync.RWMutex
	ProductId string

	platInfo models.PlatInfo

	AiModels []mmmm.AiModel
}

var Globe GlobeT = GlobeT{
	ProductId: productId,
}

func GetProductId() (productId string) {
	Globe.m.RLock()
	defer Globe.m.RUnlock()
	productId = Globe.ProductId
	return
}

func GetImei() (imei string) {
	Globe.m.RLock()
	defer Globe.m.RUnlock()
	imei = Globe.platInfo.Imei
	return
}
