package extensions

import (
	"fmt"
	"github.com/CravingCollector-Inc/go-api-template/internal/config"
)

type Adapters struct{ JWT, Redis, Kafka, GRPC, AWS, GCP bool }

func Validate(c config.Config, a Adapters) error {
	tests := []struct {
		name                string
		enabled, registered bool
	}{{"jwt", c.Features.JWT.Enabled, a.JWT}, {"redis", c.Features.Redis.Enabled, a.Redis}, {"kafka", c.Features.Kafka.Enabled, a.Kafka}, {"grpc", c.Features.GRPC.Enabled, a.GRPC}, {"aws", c.Features.Cloud.Provider == "aws", a.AWS}, {"gcp", c.Features.Cloud.Provider == "gcp", a.GCP}}
	for _, t := range tests {
		if t.enabled && !t.registered {
			return fmt.Errorf("feature %s is enabled but no adapter is registered", t.name)
		}
	}
	return nil
}
