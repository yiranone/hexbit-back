package alibaba

import (
	"context"
	"errors"
	"fmt"

	"hexbit-back/internal/config"
	"hexbit-back/internal/provider"

	ecs "github.com/alibabacloud-go/ecs-20140526/v4/client"
)

type StorageClient struct {
	client   *ecs.Client
	regionID string
}

func NewStorageClient(cfg config.AlibabaConfig) (*StorageClient, error) {
	openapiConfig, err := openAPIConfig(cfg)
	if err != nil {
		return nil, err
	}
	client, err := ecs.NewClient(openapiConfig)
	if err != nil {
		return nil, fmt.Errorf("create aliyun ecs storage client: %w", err)
	}
	return &StorageClient{client: client, regionID: cfg.RegionID}, nil
}

func (c *StorageClient) ListDisks(ctx context.Context, instanceID string) ([]provider.Disk, error) {
	_ = ctx
	request := (&ecs.DescribeDisksRequest{}).SetRegionId(c.regionID).SetPageSize(100).SetPageNumber(1)
	if instanceID != "" {
		request.SetInstanceId(instanceID)
	}
	response, err := c.client.DescribeDisks(request)
	if err != nil {
		return nil, fmt.Errorf("aliyun DescribeDisks: %w", err)
	}
	result := make([]provider.Disk, 0)
	if response == nil || response.Body == nil || response.Body.Disks == nil {
		return result, nil
	}
	for _, item := range response.Body.Disks.Disk {
		if item == nil {
			continue
		}
		result = append(result, provider.Disk{ID: stringValue(item.DiskId), Name: stringValue(item.DiskName), Category: stringValue(item.Category), SizeGiB: int32Value(item.Size), InstanceID: stringValue(item.InstanceId), RegionID: stringValue(item.RegionId), ZoneID: stringValue(item.ZoneId), Status: stringValue(item.Status)})
	}
	return result, nil
}

func (c *StorageClient) CreateDisk(ctx context.Context, input provider.CreateDiskRequest) (provider.CreateResourceResult, error) {
	_ = ctx
	region := input.RegionID
	if region == "" {
		region = c.regionID
	}
	category := input.Category
	if category == "" {
		category = "cloud_essd"
	}
	request := (&ecs.CreateDiskRequest{}).SetRegionId(region).SetZoneId(input.ZoneID).SetDiskName(input.Name).SetDiskCategory(category).SetSize(input.SizeGiB).SetClientToken(input.Token)
	response, err := c.client.CreateDisk(request)
	if err != nil {
		return provider.CreateResourceResult{}, fmt.Errorf("aliyun CreateDisk: %w", err)
	}
	if response == nil || response.Body == nil || response.Body.DiskId == nil {
		return provider.CreateResourceResult{}, errors.New("aliyun CreateDisk returned no disk id")
	}
	return provider.CreateResourceResult{ProviderID: stringValue(response.Body.DiskId), RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *StorageClient) DeleteDisk(ctx context.Context, diskID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.DeleteDisk((&ecs.DeleteDiskRequest{}).SetDiskId(diskID))
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun DeleteDisk: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *StorageClient) AttachDisk(ctx context.Context, diskID, instanceID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.AttachDisk((&ecs.AttachDiskRequest{}).SetDiskId(diskID).SetInstanceId(instanceID).SetDeleteWithInstance(false))
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun AttachDisk: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}

func (c *StorageClient) DetachDisk(ctx context.Context, diskID, instanceID string) (provider.OperationResult, error) {
	_ = ctx
	response, err := c.client.DetachDisk((&ecs.DetachDiskRequest{}).SetDiskId(diskID).SetInstanceId(instanceID).SetDeleteWithInstance(false))
	if err != nil {
		return provider.OperationResult{}, fmt.Errorf("aliyun DetachDisk: %w", err)
	}
	return provider.OperationResult{RequestID: stringValue(response.Body.RequestId)}, nil
}

func int32Value(value *int32) int32 {
	if value == nil {
		return 0
	}
	return *value
}
