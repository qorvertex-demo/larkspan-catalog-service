// Package events publishes catalogue changes to Kafka.
package events

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"

	"github.com/qorvertex-demo/larkspan-catalog-service/internal/catalog"
)

// TopicProductUpdated carries every price or availability change, keyed by SKU
// so one product's events stay in order. review-service consumes it.
const TopicProductUpdated = "product.updated"

// KafkaPublisher implements catalog.Publisher.
type KafkaPublisher struct {
	writer *kafka.Writer
}

// NewKafkaPublisher writes to product.updated on the given brokers.
func NewKafkaPublisher(brokers ...string) *KafkaPublisher {
	return &KafkaPublisher{writer: &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        TopicProductUpdated,
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
	}}
}

// ProductUpdated publishes one event.
func (p *KafkaPublisher) ProductUpdated(ctx context.Context, ev catalog.ProductUpdated) error {
	body, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafka.Message{Key: []byte(ev.SKU), Value: body})
}

// Close flushes and closes the writer.
func (p *KafkaPublisher) Close() error { return p.writer.Close() }
