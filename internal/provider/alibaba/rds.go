package alibaba

import (
	"context"
	"errors"
	"fmt"

	"hexbit-back/internal/config"
	"hexbit-back/internal/provider"

	rds "github.com/alibabacloud-go/rds-20140815/v16/client"
)

// RDSClient reads RDS inventory through DescribeDBInstances. It does not
// connect to the database or request database credentials.
type RDSClient struct {
	client   *rds.Client
	regionID string
}

func NewRDSClient(cfg config.AlibabaConfig) (*RDSClient, error) {
	openapiConfig, err := openAPIConfig(cfg)
	if err != nil {
		return nil, err
	}
	client, err := rds.NewClient(openapiConfig)
	if err != nil {
		return nil, fmt.Errorf("create aliyun rds client: %w", err)
	}
	return &RDSClient{client: client, regionID: cfg.RegionID}, nil
}

func (c *RDSClient) ListMySQLInstances(ctx context.Context) ([]provider.DatabaseSnapshot, error) {
	_ = ctx
	if c == nil || c.client == nil {
		return nil, errors.New("aliyun rds client is not initialized")
	}
	result := make([]provider.DatabaseSnapshot, 0)
	for page := int32(1); ; page++ {
		response, err := c.client.DescribeDBInstances((&rds.DescribeDBInstancesRequest{}).
			SetRegionId(c.regionID).
			SetEngine("MySQL").
			SetPageNumber(page).
			SetPageSize(100))
		if err != nil {
			return nil, fmt.Errorf("aliyun DescribeDBInstances: %w", err)
		}
		if response == nil || response.Body == nil || response.Body.Items == nil {
			return result, nil
		}
		items := response.Body.Items.DBInstance
		for _, item := range items {
			if item == nil || stringValue(item.DBInstanceId) == "" {
				continue
			}
			result = append(result, provider.DatabaseSnapshot{
				ID: stringValue(item.DBInstanceId), Name: stringValue(item.DBInstanceDescription),
				RegionID: stringValue(item.RegionId), ZoneID: stringValue(item.ZoneId),
				Status: stringValue(item.DBInstanceStatus), Engine: stringValue(item.Engine),
				EngineVersion: stringValue(item.EngineVersion), InstanceClass: stringValue(item.DBInstanceClass),
				ConnectionString: stringValue(item.ConnectionString), VPCID: stringValue(item.VpcId),
				VSwitchID: stringValue(item.VSwitchId),
			})
		}
		if len(items) < 100 {
			return result, nil
		}
	}
}
