package handlers

import (
	"context"
	"encoding/json"

	pb "github.com/chainflow/systemmanager/api/proto"
	"github.com/chainflow/systemmanager/internal/domain/models"
	"github.com/chainflow/systemmanager/internal/domain/services"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// SystemManagerHandler implements the SystemManagerServiceServer interface
type SystemManagerHandler struct {
	pb.UnimplementedSystemManagerServiceServer
	configService   *services.ConfigService
	flagService     *services.FeatureFlagService
	registryService *services.ServiceRegistryService
}

// NewSystemManagerHandler creates a new SystemManager gRPC handler
func NewSystemManagerHandler(
	configService *services.ConfigService,
	flagService *services.FeatureFlagService,
	registryService *services.ServiceRegistryService,
) *SystemManagerHandler {
	return &SystemManagerHandler{
		configService:   configService,
		flagService:     flagService,
		registryService: registryService,
	}
}

// =============================================================================
// Config Methods
// =============================================================================

func (h *SystemManagerHandler) CreateConfig(ctx context.Context, req *pb.CreateConfigRequest) (*pb.ConfigResponse, error) {
	input := &models.CreateSystemConfigInput{
		ConfigKey:       req.ConfigKey,
		ConfigValue:     req.ConfigValue,
		ConfigType:      convertConfigType(req.ConfigType),
		Scope:           convertConfigScope(req.Scope),
		ScopeIdentifier: req.ScopeIdentifier,
		Description:     req.Description,
		IsEncrypted:     req.IsEncrypted,
		IsSensitive:     req.IsSensitive,
		UpdatedBy:       req.UpdatedBy,
	}

	config, err := h.configService.CreateConfig(ctx, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.ConfigResponse{
		Config: convertConfigToProto(config),
	}, nil
}

func (h *SystemManagerHandler) GetConfig(ctx context.Context, req *pb.GetConfigRequest) (*pb.ConfigResponse, error) {
	config, err := h.configService.GetConfig(ctx, req.Id)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.ConfigResponse{
		Config: convertConfigToProto(config),
	}, nil
}

func (h *SystemManagerHandler) GetConfigByKey(ctx context.Context, req *pb.GetConfigByKeyRequest) (*pb.ConfigResponse, error) {
	config, err := h.configService.GetConfigByKey(
		ctx,
		req.ConfigKey,
		convertConfigScope(req.Scope),
		req.ScopeIdentifier,
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.ConfigResponse{
		Config: convertConfigToProto(config),
	}, nil
}

func (h *SystemManagerHandler) ListConfigs(ctx context.Context, req *pb.ListConfigsRequest) (*pb.ListConfigsResponse, error) {
	query := &models.ListSystemConfigsQuery{
		ConfigKey: req.ConfigKey,
		Limit:     int(req.Limit),
		Offset:    int(req.Offset),
	}

	if req.Scope != nil {
		scope := convertConfigScope(*req.Scope)
		query.Scope = &scope
	}
	if req.ScopeIdentifier != nil {
		query.ScopeIdentifier = req.ScopeIdentifier
	}

	configs, total, err := h.configService.ListConfigs(ctx, query)
	if err != nil {
		return nil, toGRPCError(err)
	}

	pbConfigs := make([]*pb.Config, len(configs))
	for i, c := range configs {
		pbConfigs[i] = convertConfigToProto(c)
	}

	return &pb.ListConfigsResponse{
		Configs: pbConfigs,
		Total:   int32(total),
	}, nil
}

func (h *SystemManagerHandler) UpdateConfig(ctx context.Context, req *pb.UpdateConfigRequest) (*pb.ConfigResponse, error) {
	input := &models.UpdateSystemConfigInput{
		ConfigValue: req.ConfigValue,
		Description: req.Description,
		IsSensitive: req.IsSensitive,
		UpdatedBy:   req.UpdatedBy,
	}

	config, err := h.configService.UpdateConfig(ctx, req.Id, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.ConfigResponse{
		Config: convertConfigToProto(config),
	}, nil
}

func (h *SystemManagerHandler) DeleteConfig(ctx context.Context, req *pb.DeleteConfigRequest) (*pb.DeleteConfigResponse, error) {
	if err := h.configService.DeleteConfig(ctx, req.Id); err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.DeleteConfigResponse{Success: true}, nil
}

// =============================================================================
// Feature Flag Methods
// =============================================================================

func (h *SystemManagerHandler) CreateFlag(ctx context.Context, req *pb.CreateFlagRequest) (*pb.FlagResponse, error) {
	defaultValue, err := structpb.NewValue(req.DefaultValue)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid default_value: %v", err)
	}
	
	defaultValueJSON, _ := json.Marshal(defaultValue)

	input := &models.CreateFeatureFlagInput{
		FlagKey:           req.FlagKey,
		DisplayName:       req.DisplayName,
		Description:       req.Description,
		FlagType:          convertFlagType(req.FlagType),
		Status:            convertFlagStatus(req.Status),
		DefaultValue:      json.RawMessage(defaultValueJSON),
		RolloutPercentage: int32PtrToIntPtr(req.RolloutPercentage),
		CreatedBy:         req.CreatedBy,
	}

	flag, err := h.flagService.CreateFlag(ctx, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.FlagResponse{
		Flag: convertFlagToProto(flag),
	}, nil
}

func (h *SystemManagerHandler) GetFlag(ctx context.Context, req *pb.GetFlagRequest) (*pb.FlagResponse, error) {
	flag, err := h.flagService.GetFlag(ctx, req.Id)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.FlagResponse{
		Flag: convertFlagToProto(flag),
	}, nil
}

func (h *SystemManagerHandler) GetFlagByKey(ctx context.Context, req *pb.GetFlagByKeyRequest) (*pb.FlagResponse, error) {
	flag, err := h.flagService.GetFlagByKey(ctx, req.FlagKey)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.FlagResponse{
		Flag: convertFlagToProto(flag),
	}, nil
}

func (h *SystemManagerHandler) ListFlags(ctx context.Context, req *pb.ListFlagsRequest) (*pb.ListFlagsResponse, error) {
	var status *models.FlagStatus
	if req.Status != nil {
		s := convertFlagStatus(*req.Status)
		status = &s
	}

	flags, total, err := h.flagService.ListFlags(ctx, status, int(req.Limit), int(req.Offset))
	if err != nil {
		return nil, toGRPCError(err)
	}

	pbFlags := make([]*pb.FeatureFlag, len(flags))
	for i, f := range flags {
		pbFlags[i] = convertFlagToProto(f)
	}

	return &pb.ListFlagsResponse{
		Flags: pbFlags,
		Total: int32(total),
	}, nil
}

func (h *SystemManagerHandler) UpdateFlag(ctx context.Context, req *pb.UpdateFlagRequest) (*pb.FlagResponse, error) {
	input := &models.UpdateFeatureFlagInput{
		DisplayName:       req.DisplayName,
		Description:       req.Description,
		RolloutPercentage: int32PtrToIntPtr(req.RolloutPercentage),
		UpdatedBy:         req.UpdatedBy,
	}

	if req.Status != nil {
		s := convertFlagStatus(*req.Status)
		input.Status = &s
	}

	if req.DefaultValue != nil {
		defaultValueJSON, _ := json.Marshal(req.DefaultValue)
		input.DefaultValue = json.RawMessage(defaultValueJSON)
	}

	flag, err := h.flagService.UpdateFlag(ctx, req.Id, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.FlagResponse{
		Flag: convertFlagToProto(flag),
	}, nil
}

func (h *SystemManagerHandler) DeleteFlag(ctx context.Context, req *pb.DeleteFlagRequest) (*pb.DeleteFlagResponse, error) {
	if err := h.flagService.DeleteFlag(ctx, req.Id); err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.DeleteFlagResponse{Success: true}, nil
}

func (h *SystemManagerHandler) EvaluateFlag(ctx context.Context, req *pb.EvaluateFlagRequest) (*pb.EvaluateFlagResponse, error) {
	input := &models.EvaluateFlagInput{
		FlagKey:    req.FlagKey,
		TargetType: req.TargetType,
		TargetID:   req.TargetId,
		UserID:     req.UserId,
	}

	result, err := h.flagService.EvaluateFlag(ctx, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	var value *structpb.Value
	if err := json.Unmarshal(result.Value, &value); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmarshal flag value: %v", err)
	}

	return &pb.EvaluateFlagResponse{
		FlagKey:    result.FlagKey,
		Value:      value,
		IsOverride: result.IsOverride,
		Reason:     result.Reason,
	}, nil
}

// =============================================================================
// Feature Flag Override Methods
// =============================================================================

func (h *SystemManagerHandler) CreateOverride(ctx context.Context, req *pb.CreateOverrideRequest) (*pb.OverrideResponse, error) {
	overrideValueJSON, _ := json.Marshal(req.OverrideValue)

	input := &models.CreateFeatureFlagOverrideInput{
		FeatureFlagID: req.FeatureFlagId,
		TargetType:    req.TargetType,
		TargetID:      req.TargetId,
		OverrideValue: json.RawMessage(overrideValueJSON),
		Reason:        req.Reason,
	}

	if req.EffectiveTo != nil {
		t := req.EffectiveTo.AsTime()
		input.EffectiveTo = &t
	}

	override, err := h.flagService.CreateOverride(ctx, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.OverrideResponse{
		Override: convertOverrideToProto(override),
	}, nil
}

func (h *SystemManagerHandler) ListOverrides(ctx context.Context, req *pb.ListOverridesRequest) (*pb.ListOverridesResponse, error) {
	overrides, err := h.flagService.ListOverrides(ctx, req.FeatureFlagId)
	if err != nil {
		return nil, toGRPCError(err)
	}

	pbOverrides := make([]*pb.FeatureFlagOverride, len(overrides))
	for i, o := range overrides {
		pbOverrides[i] = convertOverrideToProto(o)
	}

	return &pb.ListOverridesResponse{
		Overrides: pbOverrides,
	}, nil
}

func (h *SystemManagerHandler) DeleteOverride(ctx context.Context, req *pb.DeleteOverrideRequest) (*pb.DeleteOverrideResponse, error) {
	if err := h.flagService.DeleteOverride(ctx, req.Id); err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.DeleteOverrideResponse{Success: true}, nil
}

// =============================================================================
// Service Registry Methods
// =============================================================================

func (h *SystemManagerHandler) RegisterService(ctx context.Context, req *pb.RegisterServiceRequest) (*pb.ServiceResponse, error) {
	input := &models.RegisterServiceInput{
		ServiceName:    req.ServiceName,
		DisplayName:    req.DisplayName,
		Description:    req.Description,
		Version:        req.Version,
		Environment:    req.Environment,
		BaseURL:        req.BaseUrl,
		HealthCheckURL: req.HealthCheckUrl,
		IsCritical:     req.IsCritical,
	}

	service, err := h.registryService.RegisterService(ctx, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.ServiceResponse{
		Service: convertServiceToProto(service),
	}, nil
}

func (h *SystemManagerHandler) GetService(ctx context.Context, req *pb.GetServiceRequest) (*pb.ServiceResponse, error) {
	service, err := h.registryService.GetService(ctx, req.Id)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.ServiceResponse{
		Service: convertServiceToProto(service),
	}, nil
}

func (h *SystemManagerHandler) ListServices(ctx context.Context, req *pb.ListServicesRequest) (*pb.ListServicesResponse, error) {
	query := &models.ListServicesQuery{
		Environment: req.Environment,
		IsCritical:  req.IsCritical,
		Limit:       int(req.Limit),
		Offset:      int(req.Offset),
	}

	if req.Status != nil {
		s := convertServiceStatus(*req.Status)
		query.Status = &s
	}

	services, total, err := h.registryService.ListServices(ctx, query)
	if err != nil {
		return nil, toGRPCError(err)
	}

	pbServices := make([]*pb.ServiceWithHealth, len(services))
	for i, s := range services {
		pbServices[i] = convertServiceWithHealthToProto(s)
	}

	return &pb.ListServicesResponse{
		Services: pbServices,
		Total:    int32(total),
	}, nil
}

func (h *SystemManagerHandler) UpdateService(ctx context.Context, req *pb.UpdateServiceRequest) (*pb.ServiceResponse, error) {
	input := &models.UpdateServiceInput{
		DisplayName:    req.DisplayName,
		Description:    req.Description,
		Version:        req.Version,
		BaseURL:        req.BaseUrl,
		HealthCheckURL: req.HealthCheckUrl,
		IsCritical:     req.IsCritical,
	}

	service, err := h.registryService.UpdateService(ctx, req.Id, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.ServiceResponse{
		Service: convertServiceToProto(service),
	}, nil
}

func (h *SystemManagerHandler) DeleteService(ctx context.Context, req *pb.DeleteServiceRequest) (*pb.DeleteServiceResponse, error) {
	if err := h.registryService.DeleteService(ctx, req.Id); err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.DeleteServiceResponse{Success: true}, nil
}

func (h *SystemManagerHandler) RecordHealthCheck(ctx context.Context, req *pb.RecordHealthCheckRequest) (*pb.HealthCheckResponse, error) {
	input := &models.RecordHealthCheckInput{
		ServiceID:      req.ServiceId,
		Status:         convertServiceStatus(req.Status),
		ResponseTime:   int32PtrToIntPtr(req.ResponseTime),
		StatusCode:     int32PtrToIntPtr(req.StatusCode),
		ErrorMessage:   req.ErrorMessage,
		AdditionalInfo: req.AdditionalInfo,
	}

	healthCheck, err := h.registryService.RecordHealthCheck(ctx, input)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &pb.HealthCheckResponse{
		HealthCheck: convertHealthCheckToProto(healthCheck),
	}, nil
}

func (h *SystemManagerHandler) GetHealthCheckHistory(ctx context.Context, req *pb.GetHealthCheckHistoryRequest) (*pb.GetHealthCheckHistoryResponse, error) {
	healthChecks, err := h.registryService.GetHealthCheckHistory(ctx, req.ServiceId, int(req.Limit))
	if err != nil {
		return nil, toGRPCError(err)
	}

	pbHealthChecks := make([]*pb.HealthCheck, len(healthChecks))
	for i, hc := range healthChecks {
		pbHealthChecks[i] = convertHealthCheckToProto(hc)
	}

	return &pb.GetHealthCheckHistoryResponse{
		HealthChecks: pbHealthChecks,
	}, nil
}

// =============================================================================
// Helper Functions - Converters
// =============================================================================

func convertConfigToProto(c *models.SystemConfig) *pb.Config {
	return &pb.Config{
		Id:              c.ID,
		ConfigKey:       c.ConfigKey,
		ConfigValue:     c.ConfigValue,
		ConfigType:      convertConfigTypeToProto(c.ConfigType),
		Scope:           convertConfigScopeToProto(c.Scope),
		ScopeIdentifier: c.ScopeIdentifier,
		Description:     c.Description,
		IsEncrypted:     c.IsEncrypted,
		IsSensitive:     c.IsSensitive,
		CreatedAt:       timestamppb.New(c.CreatedAt),
		UpdatedAt:       timestamppb.New(c.UpdatedAt),
		UpdatedBy:       c.UpdatedBy,
	}
}

func convertFlagToProto(f *models.FeatureFlag) *pb.FeatureFlag {
	var defaultValue *structpb.Value
	json.Unmarshal(f.DefaultValue, &defaultValue)

	return &pb.FeatureFlag{
		Id:                f.ID,
		FlagKey:           f.FlagKey,
		DisplayName:       f.DisplayName,
		Description:       f.Description,
		FlagType:          convertFlagTypeToProto(f.FlagType),
		Status:            convertFlagStatusToProto(f.Status),
		DefaultValue:      defaultValue,
		RolloutPercentage: intPtrToInt32Ptr(f.RolloutPercentage),
		CreatedAt:         timestamppb.New(f.CreatedAt),
		UpdatedAt:         timestamppb.New(f.UpdatedAt),
		CreatedBy:         f.CreatedBy,
		UpdatedBy:         f.UpdatedBy,
	}
}

func convertOverrideToProto(o *models.FeatureFlagOverride) *pb.FeatureFlagOverride {
	var overrideValue *structpb.Value
	json.Unmarshal(o.OverrideValue, &overrideValue)

	pbOverride := &pb.FeatureFlagOverride{
		Id:             o.ID,
		FeatureFlagId:  o.FeatureFlagID,
		TargetType:     o.TargetType,
		TargetId:       o.TargetID,
		OverrideValue:  overrideValue,
		Reason:         o.Reason,
		EffectiveFrom:  timestamppb.New(o.EffectiveFrom),
		CreatedAt:      timestamppb.New(o.CreatedAt),
	}

	if o.EffectiveTo != nil {
		pbOverride.EffectiveTo = timestamppb.New(*o.EffectiveTo)
	}

	return pbOverride
}

func convertServiceToProto(s *models.Service) *pb.Service {
	return &pb.Service{
		Id:              s.ID,
		ServiceName:     s.ServiceName,
		DisplayName:     s.DisplayName,
		Description:     s.Description,
		Version:         s.Version,
		Environment:     s.Environment,
		BaseUrl:         s.BaseURL,
		HealthCheckUrl:  s.HealthCheckURL,
		IsCritical:      s.IsCritical,
		CreatedAt:       timestamppb.New(s.CreatedAt),
		UpdatedAt:       timestamppb.New(s.UpdatedAt),
	}
}

func convertHealthCheckToProto(hc *models.ServiceHealthCheck) *pb.HealthCheck {
	return &pb.HealthCheck{
		Id:             hc.ID,
		ServiceId:      hc.ServiceID,
		Status:         convertServiceStatusToProto(hc.Status),
		ResponseTime:   intPtrToInt32Ptr(hc.ResponseTime),
		StatusCode:     intPtrToInt32Ptr(hc.StatusCode),
		ErrorMessage:   hc.ErrorMessage,
		CheckedAt:      timestamppb.New(hc.CheckedAt),
		AdditionalInfo: hc.AdditionalInfo,
	}
}

func convertServiceWithHealthToProto(s *models.ServiceWithLatestHealth) *pb.ServiceWithHealth {
	result := &pb.ServiceWithHealth{
		Service: convertServiceToProto(&s.Service),
	}

	if s.HealthCheck != nil {
		result.HealthCheck = convertHealthCheckToProto(s.HealthCheck)
	}

	return result
}

// Enum converters
func convertConfigType(t pb.ConfigType) models.ConfigType {
	switch t {
	case pb.ConfigType_CONFIG_TYPE_STRING:
		return models.ConfigTypeString
	case pb.ConfigType_CONFIG_TYPE_INTEGER:
		return models.ConfigTypeInteger
	case pb.ConfigType_CONFIG_TYPE_BOOLEAN:
		return models.ConfigTypeBoolean
	case pb.ConfigType_CONFIG_TYPE_JSON:
		return models.ConfigTypeJSON
	case pb.ConfigType_CONFIG_TYPE_SECRET:
		return models.ConfigTypeSecret
	default:
		return models.ConfigTypeString
	}
}

func convertConfigTypeToProto(t models.ConfigType) pb.ConfigType {
	switch t {
	case models.ConfigTypeString:
		return pb.ConfigType_CONFIG_TYPE_STRING
	case models.ConfigTypeInteger:
		return pb.ConfigType_CONFIG_TYPE_INTEGER
	case models.ConfigTypeBoolean:
		return pb.ConfigType_CONFIG_TYPE_BOOLEAN
	case models.ConfigTypeJSON:
		return pb.ConfigType_CONFIG_TYPE_JSON
	case models.ConfigTypeSecret:
		return pb.ConfigType_CONFIG_TYPE_SECRET
	default:
		return pb.ConfigType_CONFIG_TYPE_STRING
	}
}

func convertConfigScope(s pb.ConfigScope) models.ConfigScope {
	switch s {
	case pb.ConfigScope_CONFIG_SCOPE_GLOBAL:
		return models.ConfigScopeGlobal
	case pb.ConfigScope_CONFIG_SCOPE_SERVICE:
		return models.ConfigScopeService
	case pb.ConfigScope_CONFIG_SCOPE_ENVIRONMENT:
		return models.ConfigScopeEnvironment
	case pb.ConfigScope_CONFIG_SCOPE_TENANT:
		return models.ConfigScopeTenant
	default:
		return models.ConfigScopeGlobal
	}
}

func convertConfigScopeToProto(s models.ConfigScope) pb.ConfigScope {
	switch s {
	case models.ConfigScopeGlobal:
		return pb.ConfigScope_CONFIG_SCOPE_GLOBAL
	case models.ConfigScopeService:
		return pb.ConfigScope_CONFIG_SCOPE_SERVICE
	case models.ConfigScopeEnvironment:
		return pb.ConfigScope_CONFIG_SCOPE_ENVIRONMENT
	case models.ConfigScopeTenant:
		return pb.ConfigScope_CONFIG_SCOPE_TENANT
	default:
		return pb.ConfigScope_CONFIG_SCOPE_GLOBAL
	}
}

func convertFlagType(t pb.FlagType) models.FlagType {
	switch t {
	case pb.FlagType_FLAG_TYPE_BOOLEAN:
		return models.FlagTypeBoolean
	case pb.FlagType_FLAG_TYPE_PERCENTAGE:
		return models.FlagTypePercentage
	case pb.FlagType_FLAG_TYPE_WHITELIST:
		return models.FlagTypeWhitelist
	case pb.FlagType_FLAG_TYPE_MULTIVARIATE:
		return models.FlagTypeMultivariate
	default:
		return models.FlagTypeBoolean
	}
}

func convertFlagTypeToProto(t models.FlagType) pb.FlagType {
	switch t {
	case models.FlagTypeBoolean:
		return pb.FlagType_FLAG_TYPE_BOOLEAN
	case models.FlagTypePercentage:
		return pb.FlagType_FLAG_TYPE_PERCENTAGE
	case models.FlagTypeWhitelist:
		return pb.FlagType_FLAG_TYPE_WHITELIST
	case models.FlagTypeMultivariate:
		return pb.FlagType_FLAG_TYPE_MULTIVARIATE
	default:
		return pb.FlagType_FLAG_TYPE_BOOLEAN
	}
}

func convertFlagStatus(s pb.FlagStatus) models.FlagStatus {
	switch s {
	case pb.FlagStatus_FLAG_STATUS_ACTIVE:
		return models.FlagStatusActive
	case pb.FlagStatus_FLAG_STATUS_PAUSED:
		return models.FlagStatusPaused
	case pb.FlagStatus_FLAG_STATUS_ARCHIVED:
		return models.FlagStatusArchived
	default:
		return models.FlagStatusActive
	}
}

func convertFlagStatusToProto(s models.FlagStatus) pb.FlagStatus {
	switch s {
	case models.FlagStatusActive:
		return pb.FlagStatus_FLAG_STATUS_ACTIVE
	case models.FlagStatusPaused:
		return pb.FlagStatus_FLAG_STATUS_PAUSED
	case models.FlagStatusArchived:
		return pb.FlagStatus_FLAG_STATUS_ARCHIVED
	default:
		return pb.FlagStatus_FLAG_STATUS_ACTIVE
	}
}

func convertServiceStatus(s pb.ServiceStatus) models.ServiceStatus {
	switch s {
	case pb.ServiceStatus_SERVICE_STATUS_HEALTHY:
		return models.ServiceStatusHealthy
	case pb.ServiceStatus_SERVICE_STATUS_DEGRADED:
		return models.ServiceStatusDegraded
	case pb.ServiceStatus_SERVICE_STATUS_UNHEALTHY:
		return models.ServiceStatusUnhealthy
	case pb.ServiceStatus_SERVICE_STATUS_UNKNOWN:
		return models.ServiceStatusUnknown
	default:
		return models.ServiceStatusUnknown
	}
}

func convertServiceStatusToProto(s models.ServiceStatus) pb.ServiceStatus {
	switch s {
	case models.ServiceStatusHealthy:
		return pb.ServiceStatus_SERVICE_STATUS_HEALTHY
	case models.ServiceStatusDegraded:
		return pb.ServiceStatus_SERVICE_STATUS_DEGRADED
	case models.ServiceStatusUnhealthy:
		return pb.ServiceStatus_SERVICE_STATUS_UNHEALTHY
	case models.ServiceStatusUnknown:
		return pb.ServiceStatus_SERVICE_STATUS_UNKNOWN
	default:
		return pb.ServiceStatus_SERVICE_STATUS_UNKNOWN
	}
}

// Error converter
// Error converter
func toGRPCError(err error) error {
	// TODO: Map domain errors to appropriate gRPC status codes
	return status.Errorf(codes.Internal, "%v", err)
}

// Helper functions for int32/int conversion
func int32PtrToIntPtr(i *int32) *int {
	if i == nil {
		return nil
	}
	v := int(*i)
	return &v
}

func intPtrToInt32Ptr(i *int) *int32 {
	if i == nil {
		return nil
	}
	v := int32(*i)
	return &v
}
