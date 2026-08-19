package domain

import (
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrNotFound            = errors.New("resource not found")
	ErrConflict            = errors.New("resource already exists")
	ErrUnauthorized        = errors.New("authentication required")
	ErrForbidden           = errors.New("operation not permitted")
	ErrInvalidInput        = errors.New("invalid input")
	ErrInsufficientFunds   = errors.New("insufficient wallet balance")
	ErrOutOfStock          = errors.New("offering is out of stock")
	ErrProviderUnavailable = errors.New("cloud provider is not configured")
)

type User struct {
	ID           uint64    `json:"-"`
	PublicID     string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	DisplayName  string    `json:"display_name"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type Region struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Country string `json:"country"`
	Status  string `json:"status"`
}

type ResourceGroup struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Offering struct {
	ID           uint64   `json:"-"`
	Code         string   `json:"id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	RegionCode   string   `json:"region_code"`
	RegionName   string   `json:"region"`
	Zone         string   `json:"zone"`
	CPUModel     string   `json:"cpu_model"`
	VCPU         uint     `json:"vcpu"`
	MemoryGiB    uint     `json:"memory_gib"`
	GPUModel     *string  `json:"gpu_model,omitempty"`
	GPUCount     uint     `json:"gpu_count"`
	GPUMemoryGiB uint     `json:"gpu_memory_gib"`
	DiskGiB      uint     `json:"disk_gib"`
	NetworkMbps  uint     `json:"network_mbps"`
	PriceHourly  *float64 `json:"price_hourly,omitempty"`
	PriceMonthly *float64 `json:"price_monthly,omitempty"`
	Currency     string   `json:"currency"`
	Stock        uint     `json:"stock"`
	Status       string   `json:"status"`
}

type Instance struct {
	ID                 uint64     `json:"-"`
	PublicID           string     `json:"id"`
	UserID             uint64     `json:"-"`
	OfferingID         uint64     `json:"-"`
	OfferingCode       string     `json:"offering_id"`
	OfferingName       string     `json:"offering_name"`
	Name               string     `json:"name"`
	Status             string     `json:"status"`
	Region             string     `json:"region"`
	Zone               string     `json:"zone"`
	Spec               string     `json:"spec"`
	DiskGiB            uint       `json:"disk_gib"`
	Image              string     `json:"image"`
	PublicIP           *string    `json:"public_ip"`
	PrivateIP          *string    `json:"private_ip"`
	BillingMode        string     `json:"billing_mode"`
	Price              float64    `json:"price"`
	Currency           string     `json:"currency"`
	DurationMonths     *uint      `json:"duration_months,omitempty"`
	AutoRenew          bool       `json:"auto_renew"`
	VPC                string     `json:"vpc"`
	Subnet             string     `json:"subnet,omitempty"`
	NetworkType        string     `json:"network_type,omitempty"`
	Bandwidth          uint       `json:"bandwidth,omitempty"`
	BandwidthOut       uint       `json:"bandwidth_out,omitempty"`
	SecurityGroupIDs   []string   `json:"security_group_ids,omitempty"`
	ExpiresAt          *time.Time `json:"expires_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	ProviderName       string     `json:"provider_name,omitempty"`
	ProviderResourceID string     `json:"provider_resource_id,omitempty"`
	ProviderAccountID  string     `json:"provider_account_id,omitempty"`
	ProviderStatus     string     `json:"provider_status,omitempty"`
}

type APIKey struct {
	PublicID        string     `json:"id"`
	Name            string     `json:"name"`
	KeyPrefix       string     `json:"key_prefix"`
	PermissionScope string     `json:"permission_scope"`
	MonthlyLimit    *float64   `json:"monthly_limit"`
	MonthlyUsed     float64    `json:"monthly_used"`
	Status          string     `json:"status"`
	LastUsedAt      *time.Time `json:"last_used_at"`
	ExpiresAt       *time.Time `json:"expires_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

type Wallet struct {
	Currency string  `json:"currency"`
	Balance  float64 `json:"balance"`
	Version  uint64  `json:"version"`
}

type WalletTransaction struct {
	PublicID     string    `json:"id"`
	Kind         string    `json:"kind"`
	Amount       float64   `json:"amount"`
	BalanceAfter float64   `json:"balance_after"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"created_at"`
}

type Order struct {
	ID             uint64     `json:"-"`
	PublicID       string     `json:"id"`
	Type           string     `json:"type"`
	Status         string     `json:"status"`
	ResourceType   string     `json:"resource_type"`
	ResourceName   string     `json:"resource_name"`
	OfferingCode   string     `json:"offering_id"`
	OfferingName   string     `json:"offering_name"`
	Region         string     `json:"region"`
	Zone           string     `json:"zone"`
	Quantity       uint       `json:"quantity"`
	BillingMode    string     `json:"billing_mode"`
	Duration       uint       `json:"duration"`
	UnitPrice      float64    `json:"unit_price"`
	OriginalAmount float64    `json:"original_amount"`
	DiscountAmount float64    `json:"discount_amount"`
	FinalAmount    float64    `json:"final_amount"`
	Currency       string     `json:"currency"`
	PaymentMethod  *string    `json:"payment_method"`
	CreatedAt      time.Time  `json:"created_at"`
	PaidAt         *time.Time `json:"paid_at"`
	EffectiveAt    *time.Time `json:"effective_at"`
	FinishedAt     *time.Time `json:"finished_at"`
}

type Model struct {
	Code               string  `json:"id"`
	Name               string  `json:"name"`
	Provider           string  `json:"provider"`
	Type               string  `json:"type"`
	ContextTokens      uint    `json:"context_tokens"`
	InputPriceMillion  float64 `json:"input_price_million"`
	OutputPriceMillion float64 `json:"output_price_million"`
	AverageLatencyMS   uint    `json:"average_latency_ms"`
	Status             string  `json:"status"`
}

type Dashboard struct {
	Balance             float64 `json:"balance"`
	Currency            string  `json:"currency"`
	InstanceTotal       int     `json:"instance_total"`
	RunningInstances    int     `json:"running_instances"`
	OpenAlerts          int     `json:"open_alerts"`
	UnreadNotifications int     `json:"unread_notifications"`
	MonthlyModelCost    float64 `json:"monthly_model_cost"`
}

// ConsoleState stores the prototype control plane as a versioned MySQL document.
// Revision provides optimistic locking so concurrent browser sessions cannot
// silently overwrite each other's changes.
type ConsoleState struct {
	Revision  uint64          `json:"revision"`
	State     json.RawMessage `json:"state"`
	UpdatedAt time.Time       `json:"updated_at"`
}
