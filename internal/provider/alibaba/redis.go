package alibaba

import (
	"context"
	"errors"
	"fmt"

	"hexbit-back/internal/config"
	"hexbit-back/internal/provider"

	redis "github.com/alibabacloud-go/r-kvstore-20150101/v7/client"
)

// RedisClient reads ApsaraDB for Redis/Tair inventory through the KVStore API.
type RedisClient struct {
	client   *redis.Client
	regionID string
}

func NewRedisClient(cfg config.AlibabaConfig) (*RedisClient, error) {
	openapiConfig, err := openAPIConfig(cfg)
	if err != nil {
		return nil, err
	}
	client, err := redis.NewClient(openapiConfig)
	if err != nil {
		return nil, fmt.Errorf("create aliyun redis client: %w", err)
	}
	return &RedisClient{client: client, regionID: cfg.RegionID}, nil
}

func (c *RedisClient) ListRedisInstances(ctx context.Context) ([]provider.CacheSnapshot, error) {
	_ = ctx
	if c == nil || c.client == nil {
		return nil, errors.New("aliyun redis client is not initialized")
	}
	result := make([]provider.CacheSnapshot, 0)
	for page := int32(1); ; page++ {
		response, err := c.client.DescribeInstances((&redis.DescribeInstancesRequest{}).
			SetRegionId(c.regionID).
			SetInstanceType("Redis").
			SetPageNumber(page).
			SetPageSize(50))
		if err != nil {
			return nil, fmt.Errorf("aliyun DescribeInstances (Redis): %w", err)
		}
		if response == nil || response.Body == nil || response.Body.Instances == nil {
			return result, nil
		}
		items := response.Body.Instances.KVStoreInstance
		for _, item := range items {
			if item == nil || stringValue(item.InstanceId) == "" {
				continue
			}
			result = append(result, provider.CacheSnapshot{
				ID: stringValue(item.InstanceId), Name: stringValue(item.InstanceName),
				RegionID: stringValue(item.RegionId), ZoneID: stringValue(item.ZoneId),
				Status: stringValue(item.InstanceStatus), EngineVersion: stringValue(item.EngineVersion),
				InstanceClass: stringValue(item.InstanceClass), ConnectionDomain: stringValue(item.ConnectionDomain),
				VPCID: stringValue(item.VpcId), VSwitchID: stringValue(item.VSwitchId),
			})
		}
		if len(items) < 50 {
			return result, nil
		}
	}
}
