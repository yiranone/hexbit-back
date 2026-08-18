package service

import (
	"context"

	"hexbit-back/internal/domain"
	"hexbit-back/internal/provider"
	"hexbit-back/internal/store"
)

func (s *Service) CloudResources(ctx context.Context, userID uint64, resourceType string) ([]store.ProviderResource, error) {
	return s.store.ProviderResources(ctx, userID, resourceType)
}

func (s *Service) CloudCreateVPC(ctx context.Context, userID uint64, input provider.CreateVPCRequest) (provider.CreateResourceResult, error) {
	if s.network == nil {
		return provider.CreateResourceResult{}, domain.ErrProviderUnavailable
	}
	result, err := s.network.CreateVPC(ctx, input)
	if err != nil {
		return provider.CreateResourceResult{}, err
	}
	publicID := randomID("vpc")
	if err := s.store.RecordProviderResource(ctx, userID, store.ProviderResource{PublicID: publicID, ResourceType: "vpc", ProviderName: "aliyun", ProviderResourceID: result.ProviderID, RegionID: input.RegionID, Status: "available"}); err != nil {
		return provider.CreateResourceResult{}, err
	}
	result.PublicID = publicID
	return result, nil
}

func (s *Service) CloudDeleteVPC(ctx context.Context, userID uint64, publicID string) (provider.OperationResult, error) {
	if s.network == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "vpc", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	result, err := s.network.DeleteVPC(ctx, resource.ProviderResourceID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	return result, s.store.DeleteProviderResource(ctx, userID, "vpc", publicID)
}

func (s *Service) CloudSubnets(ctx context.Context, vpcID string) ([]provider.Subnet, error) {
	if s.network == nil {
		return nil, domain.ErrProviderUnavailable
	}
	return s.network.ListSubnets(ctx, vpcID)
}

func (s *Service) CloudCreateSubnet(ctx context.Context, userID uint64, input provider.CreateSubnetRequest) (provider.CreateResourceResult, error) {
	if s.network == nil {
		return provider.CreateResourceResult{}, domain.ErrProviderUnavailable
	}
	result, err := s.network.CreateSubnet(ctx, input)
	if err != nil {
		return provider.CreateResourceResult{}, err
	}
	publicID := randomID("subnet")
	if err := s.store.RecordProviderResource(ctx, userID, store.ProviderResource{PublicID: publicID, ResourceType: "subnet", ProviderName: "aliyun", ProviderResourceID: result.ProviderID, RegionID: input.RegionID, Status: "available"}); err != nil {
		return provider.CreateResourceResult{}, err
	}
	result.PublicID = publicID
	return result, nil
}

func (s *Service) CloudDeleteSubnet(ctx context.Context, userID uint64, publicID string) (provider.OperationResult, error) {
	if s.network == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "subnet", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	result, err := s.network.DeleteSubnet(ctx, resource.ProviderResourceID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	return result, s.store.DeleteProviderResource(ctx, userID, "subnet", publicID)
}

func (s *Service) CloudAllocateEIP(ctx context.Context, userID uint64, input provider.AllocateEIPRequest) (provider.EIP, error) {
	if s.network == nil {
		return provider.EIP{}, domain.ErrProviderUnavailable
	}
	result, err := s.network.AllocateEIP(ctx, input)
	if err != nil {
		return provider.EIP{}, err
	}
	publicID := randomID("eip")
	if err := s.store.RecordProviderResource(ctx, userID, store.ProviderResource{PublicID: publicID, ResourceType: "eip", ProviderName: "aliyun", ProviderResourceID: result.AllocationID, RegionID: input.RegionID, Status: result.Status}); err != nil {
		return provider.EIP{}, err
	}
	result.PublicID = publicID
	return result, nil
}

func (s *Service) CloudEIPs(ctx context.Context) ([]provider.EIP, error) {
	if s.network == nil {
		return nil, domain.ErrProviderUnavailable
	}
	return s.network.ListEIPs(ctx)
}

func (s *Service) CloudReleaseEIP(ctx context.Context, userID uint64, publicID string) (provider.OperationResult, error) {
	if s.network == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "eip", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	result, err := s.network.ReleaseEIP(ctx, resource.ProviderResourceID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	return result, s.store.DeleteProviderResource(ctx, userID, "eip", publicID)
}

func (s *Service) CloudAssociateEIP(ctx context.Context, userID uint64, publicID, instanceID string) (provider.OperationResult, error) {
	if s.network == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "eip", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	return s.network.AssociateEIP(ctx, resource.ProviderResourceID, instanceID)
}

func (s *Service) CloudUnassociateEIP(ctx context.Context, userID uint64, publicID string) (provider.OperationResult, error) {
	if s.network == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "eip", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	return s.network.UnassociateEIP(ctx, resource.ProviderResourceID)
}

func (s *Service) CloudDisks(ctx context.Context, instanceID string) ([]provider.Disk, error) {
	if s.storage == nil {
		return nil, domain.ErrProviderUnavailable
	}
	return s.storage.ListDisks(ctx, instanceID)
}

func (s *Service) CloudCreateDisk(ctx context.Context, userID uint64, input provider.CreateDiskRequest) (provider.CreateResourceResult, error) {
	if s.storage == nil {
		return provider.CreateResourceResult{}, domain.ErrProviderUnavailable
	}
	result, err := s.storage.CreateDisk(ctx, input)
	if err != nil {
		return provider.CreateResourceResult{}, err
	}
	publicID := randomID("disk")
	if err := s.store.RecordProviderResource(ctx, userID, store.ProviderResource{PublicID: publicID, ResourceType: "disk", ProviderName: "aliyun", ProviderResourceID: result.ProviderID, RegionID: input.RegionID, Status: "available"}); err != nil {
		return provider.CreateResourceResult{}, err
	}
	result.PublicID = publicID
	return result, nil
}

func (s *Service) CloudDeleteDisk(ctx context.Context, userID uint64, publicID string) (provider.OperationResult, error) {
	if s.storage == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "disk", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	result, err := s.storage.DeleteDisk(ctx, resource.ProviderResourceID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	return result, s.store.DeleteProviderResource(ctx, userID, "disk", publicID)
}

func (s *Service) CloudAttachDisk(ctx context.Context, userID uint64, publicID, instanceID string) (provider.OperationResult, error) {
	if s.storage == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "disk", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	return s.storage.AttachDisk(ctx, resource.ProviderResourceID, instanceID)
}

func (s *Service) CloudDetachDisk(ctx context.Context, userID uint64, publicID, instanceID string) (provider.OperationResult, error) {
	if s.storage == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "disk", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	return s.storage.DetachDisk(ctx, resource.ProviderResourceID, instanceID)
}

func (s *Service) CloudSecurityGroups(ctx context.Context, vpcID string) ([]provider.SecurityGroup, error) {
	if s.security == nil {
		return nil, domain.ErrProviderUnavailable
	}
	return s.security.ListSecurityGroups(ctx, vpcID)
}

func (s *Service) CloudCreateSecurityGroup(ctx context.Context, userID uint64, input provider.CreateSecurityGroupRequest) (provider.CreateResourceResult, error) {
	if s.security == nil {
		return provider.CreateResourceResult{}, domain.ErrProviderUnavailable
	}
	result, err := s.security.CreateSecurityGroup(ctx, input)
	if err != nil {
		return provider.CreateResourceResult{}, err
	}
	publicID := randomID("sg")
	if err := s.store.RecordProviderResource(ctx, userID, store.ProviderResource{PublicID: publicID, ResourceType: "security_group", ProviderName: "aliyun", ProviderResourceID: result.ProviderID, RegionID: input.RegionID, Status: "available"}); err != nil {
		return provider.CreateResourceResult{}, err
	}
	result.PublicID = publicID
	return result, nil
}

func (s *Service) CloudDeleteSecurityGroup(ctx context.Context, userID uint64, publicID string) (provider.OperationResult, error) {
	if s.security == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "security_group", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	result, err := s.security.DeleteSecurityGroup(ctx, resource.ProviderResourceID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	return result, s.store.DeleteProviderResource(ctx, userID, "security_group", publicID)
}

func (s *Service) CloudAuthorizeSecurityGroup(ctx context.Context, userID uint64, publicID string, input provider.SecurityRuleRequest) (provider.OperationResult, error) {
	if s.security == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "security_group", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	input.GroupID = resource.ProviderResourceID
	return s.security.AuthorizeSecurityGroup(ctx, input)
}

func (s *Service) CloudRevokeSecurityGroup(ctx context.Context, userID uint64, publicID string, input provider.SecurityRuleRequest) (provider.OperationResult, error) {
	if s.security == nil {
		return provider.OperationResult{}, domain.ErrProviderUnavailable
	}
	resource, err := s.store.ProviderResource(ctx, userID, "security_group", publicID)
	if err != nil {
		return provider.OperationResult{}, err
	}
	input.GroupID = resource.ProviderResourceID
	return s.security.RevokeSecurityGroup(ctx, input)
}
