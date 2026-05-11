package kafka

import (
	"github.com/twmb/franz-go/pkg/kgo"
)

type Kafka struct {
	Client *kgo.Client
}

func New(opts ...kgo.Opt) (*Kafka, error) {
	cl, err := kgo.NewClient(opts...)
	if err != nil {
		return nil, err
	}

	return &Kafka{Client: cl}, nil
}

func (k *Kafka) Close() {
	if k.Client != nil {
		k.Client.Close()
	}
}
