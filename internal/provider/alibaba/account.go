package alibaba

import "hexbit-back/internal/config"

// AccountClient groups the read-only clients created from one database-stored
// Alibaba account. Credentials stay in the process and are never serialized.
type AccountClient struct {
	*Client
	*RDSClient
	*RedisClient
	*NetworkClient
	*StorageClient
	*SecurityClient
}

func NewAccount(cfg config.AlibabaConfig) (*AccountClient, error) {
	ecsClient, err := New(cfg)
	if err != nil {
		return nil, err
	}
	rdsClient, err := NewRDSClient(cfg)
	if err != nil {
		return nil, err
	}
	redisClient, err := NewRedisClient(cfg)
	if err != nil {
		return nil, err
	}
	networkClient, err := NewNetworkClient(cfg)
	if err != nil {
		return nil, err
	}
	storageClient, err := NewStorageClient(cfg)
	if err != nil {
		return nil, err
	}
	securityClient, err := NewSecurityClient(cfg)
	if err != nil {
		return nil, err
	}
	return &AccountClient{Client: ecsClient, RDSClient: rdsClient, RedisClient: redisClient, NetworkClient: networkClient, StorageClient: storageClient, SecurityClient: securityClient}, nil
}
