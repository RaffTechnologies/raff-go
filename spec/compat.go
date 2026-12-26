package spec

// Names published up to raff-go v0.9.1. Until then oapi-codegen put the type name in front
// of an enum constant only when another enum of the spec shared its value, so a new enum
// could rename constants that were already published. Every constant now has its type name
// in front (always-prefix-enum-values in oapi-codegen.yaml), and this list does not grow.

// Deprecated: use the CIDRSuggestionSize constants that start with the type name.
const (
	Large  = CIDRSuggestionSizeLarge
	Medium = CIDRSuggestionSizeMedium
	Small  = CIDRSuggestionSizeSmall
)

// Deprecated: use the ConvertLambdaRequestMode constants that start with the type name.
const (
	Adapter = ConvertLambdaRequestModeAdapter
	Rewrite = ConvertLambdaRequestModeRewrite
)

// Deprecated: use the CreateDatabaseUserRequestRole constants that start with the type name.
const (
	Readonly  = CreateDatabaseUserRequestRoleReadonly
	Readwrite = CreateDatabaseUserRequestRoleReadwrite
)

// Deprecated: use the DatabaseBackupBackupType constants that start with the type name.
const (
	AfterUpgrade  = DatabaseBackupBackupTypeAfterUpgrade
	Base          = DatabaseBackupBackupTypeBase
	BeforeUpgrade = DatabaseBackupBackupTypeBeforeUpgrade
	OnDemand      = DatabaseBackupBackupTypeOnDemand
)

// Deprecated: use the DatabaseBrowseResultKind constants that start with the type name.
const (
	Nodes = DatabaseBrowseResultKindNodes
	Rows  = DatabaseBrowseResultKindRows
)

// Deprecated: use the DatabaseEngine constants that start with the type name.
const (
	Clickhouse = DatabaseEngineClickhouse
	Kafka      = DatabaseEngineKafka
	Mysql      = DatabaseEngineMysql
	Postgres   = DatabaseEnginePostgres
	Valkey     = DatabaseEngineValkey
)

// Deprecated: use the DatabaseParameterSource constants that start with the type name.
const (
	Engine   = DatabaseParameterSourceEngine
	Override = DatabaseParameterSourceOverride
	Plan     = DatabaseParameterSourcePlan
)

// Deprecated: use the DatabaseUserKind constants that start with the type name.
const (
	Admin   = DatabaseUserKindAdmin
	Binding = DatabaseUserKindBinding
	Scoped  = DatabaseUserKindScoped
	System  = DatabaseUserKindSystem
)

// Deprecated: use the FunctionLogLineStream constants that start with the type name.
const (
	Stderr = FunctionLogLineStreamStderr
	Stdout = FunctionLogLineStreamStdout
)

// Deprecated: use the FunctionMetricsSeriesName constants that start with the type name.
const (
	Errors      = FunctionMetricsSeriesNameErrors
	Invocations = FunctionMetricsSeriesNameInvocations
	P50Ms       = FunctionMetricsSeriesNameP50Ms
	P95Ms       = FunctionMetricsSeriesNameP95Ms
)

// Deprecated: use the FunctionRuntimeInfoID constants that start with the type name.
const (
	Docker = FunctionRuntimeInfoIDDocker
	Go     = FunctionRuntimeInfoIDGo
	Node   = FunctionRuntimeInfoIDNode
	Python = FunctionRuntimeInfoIDPython
)

// Deprecated: use the GetAppsUsageParamsPeriod constants that start with the type name.
const (
	Current  = GetAppsUsageParamsPeriodCurrent
	Previous = GetAppsUsageParamsPeriodPrevious
)

// Deprecated: use the GetFunctionMetricsParamsWindow constants that start with the type name.
const (
	N1H  = GetFunctionMetricsParamsWindowN1H
	N24H = GetFunctionMetricsParamsWindowN24H
	N7D  = GetFunctionMetricsParamsWindowN7D
)

// Deprecated: use the K8SNodePlanNodeClass constants that start with the type name.
const (
	CPUOptimized = K8SNodePlanNodeClassCPUOptimized
	Shared       = K8SNodePlanNodeClassShared
)

// Deprecated: use the ListAppServicesParamsServiceType constants that start with the type name.
const (
	Cron    = ListAppServicesParamsServiceTypeCron
	Job     = ListAppServicesParamsServiceTypeJob
	Private = ListAppServicesParamsServiceTypePrivate
	Web     = ListAppServicesParamsServiceTypeWeb
	Worker  = ListAppServicesParamsServiceTypeWorker
)

// Deprecated: use the ListTemplatesParamsVMType constants that start with the type name.
const (
	CostOptimized = ListTemplatesParamsVMTypeCostOptimized
	Premium       = ListTemplatesParamsVMTypePremium
	Standard      = ListTemplatesParamsVMTypeStandard
	Windows       = ListTemplatesParamsVMTypeWindows
)

// Deprecated: use the ListVMNetworksParamsType constants that start with the type name.
const (
	Ipv6   = ListVMNetworksParamsTypeIpv6
	Public = ListVMNetworksParamsTypePublic
	Vpc    = ListVMNetworksParamsTypeVpc
)

// Deprecated: use the ListVMsParamsStatus constants that start with the type name.
const (
	Active       = ListVMsParamsStatusActive
	Booting      = ListVMsParamsStatusBooting
	Failure      = ListVMsParamsStatusFailure
	Finalizing   = ListVMsParamsStatusFinalizing
	Initiating   = ListVMsParamsStatusInitiating
	Passive      = ListVMsParamsStatusPassive
	Provisioning = ListVMsParamsStatusProvisioning
)

// Deprecated: use the ReserveIPRequestBillingPeriod constants that start with the type name.
const (
	Monthly         = ReserveIPRequestBillingPeriodMonthly
	TwentyFourMonth = ReserveIPRequestBillingPeriodTwentyFourMonth
	Yearly          = ReserveIPRequestBillingPeriodYearly
)

// Deprecated: use the ReserveIPRequestType constants that start with the type name.
const (
	IPv4 = ReserveIPRequestTypeIPv4
	IPv6 = ReserveIPRequestTypeIPv6
)

// Deprecated: use the SSHKeyKeyType constants that start with the type name.
const (
	EcdsaSha2Nistp256             = SSHKeyKeyTypeEcdsaSha2Nistp256
	EcdsaSha2Nistp384             = SSHKeyKeyTypeEcdsaSha2Nistp384
	EcdsaSha2Nistp521             = SSHKeyKeyTypeEcdsaSha2Nistp521
	SSHEd25519                    = SSHKeyKeyTypeSSHEd25519
	SSHRsa                        = SSHKeyKeyTypeSSHRsa
	SkEcdsaSha2Nistp256OpensshCom = SSHKeyKeyTypeSkEcdsaSha2Nistp256OpensshCom
	SkSSHEd25519OpensshCom        = SSHKeyKeyTypeSkSSHEd25519OpensshCom
)

// Deprecated: use the ScaleAppServiceRequestAutoscalingMetric constants that start with the type name.
const (
	Concurrency = ScaleAppServiceRequestAutoscalingMetricConcurrency
)

// Deprecated: use the SecurityGroupRuleProtocol constants that start with the type name.
const (
	ALL    = SecurityGroupRuleProtocolALL
	ICMP   = SecurityGroupRuleProtocolICMP
	ICMPV6 = SecurityGroupRuleProtocolICMPV6
	IPSEC  = SecurityGroupRuleProtocolIPSEC
	TCP    = SecurityGroupRuleProtocolTCP
	UDP    = SecurityGroupRuleProtocolUDP
)

// Deprecated: use the SecurityGroupRuleRuleType constants that start with the type name.
const (
	INBOUND  = SecurityGroupRuleRuleTypeINBOUND
	OUTBOUND = SecurityGroupRuleRuleTypeOUTBOUND
)

// Deprecated: use the ServerSSHKeysRefusedReason constants that start with the type name.
const (
	AgentBlocked    = ServerSSHKeysRefusedReasonAgentBlocked
	ContextFailed   = ServerSSHKeysRefusedReasonContextFailed
	HostUnavailable = ServerSSHKeysRefusedReasonHostUnavailable
	InvalidKey      = ServerSSHKeysRefusedReasonInvalidKey
	LastKey         = ServerSSHKeysRefusedReasonLastKey
	NoAnswer        = ServerSSHKeysRefusedReasonNoAnswer
	NoGuestAgent    = ServerSSHKeysRefusedReasonNoGuestAgent
	NotLinux        = ServerSSHKeysRefusedReasonNotLinux
	NotOnServer     = ServerSSHKeysRefusedReasonNotOnServer
	NotRunning      = ServerSSHKeysRefusedReasonNotRunning
	Refused         = ServerSSHKeysRefusedReasonRefused
	SelinuxBlocked  = ServerSSHKeysRefusedReasonSelinuxBlocked
)

// Deprecated: use the TagColor constants that start with the type name.
const (
	Amber  = TagColorAmber
	Blue   = TagColorBlue
	Gray   = TagColorGray
	Green  = TagColorGreen
	Orange = TagColorOrange
	Pink   = TagColorPink
	Red    = TagColorRed
	Violet = TagColorViolet
)

// Deprecated: use the UpdateAppServiceRequestCronConcurrency constants that start with the type name.
const (
	Allow   = UpdateAppServiceRequestCronConcurrencyAllow
	Forbid  = UpdateAppServiceRequestCronConcurrencyForbid
	Replace = UpdateAppServiceRequestCronConcurrencyReplace
)

// Deprecated: use the UpdateAppSpendSettingsJSONBodyCapAction constants that start with the type name.
const (
	NotifyOnly = UpdateAppSpendSettingsJSONBodyCapActionNotifyOnly
	Pause      = UpdateAppSpendSettingsJSONBodyCapActionPause
)

// Deprecated: use the UpdateBackupScheduleRequestType constants that start with the type name.
const (
	Daily  = UpdateBackupScheduleRequestTypeDaily
	Weekly = UpdateBackupScheduleRequestTypeWeekly
)

// Deprecated: use the UpdateK8SClusterMaintenanceJSONBodyUpgradeMode constants that start with the type name.
const (
	AutoMinor = UpdateK8SClusterMaintenanceJSONBodyUpgradeModeAutoMinor
	AutoPatch = UpdateK8SClusterMaintenanceJSONBodyUpgradeModeAutoPatch
	Manual    = UpdateK8SClusterMaintenanceJSONBodyUpgradeModeManual
)

// Deprecated: use the VolumeStatus constants that start with the type name.
const (
	Attached  = VolumeStatusAttached
	Available = VolumeStatusAvailable
	Creating  = VolumeStatusCreating
	Deleting  = VolumeStatusDeleting
	Failed    = VolumeStatusFailed
)
