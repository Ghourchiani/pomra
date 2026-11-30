package stimulus

// Firer is the optional stimulus surface (webhook / api / kafka publish bridge).
type Firer interface {
	Fire(body []byte, forged bool, repeat, workers int) (DeliveryResult, error)
}

var (
	_ Firer = (*WebhookHTTP)(nil)
	_ Firer = (*APIHTTP)(nil)
	_ Firer = (*KafkaPublish)(nil)
)
