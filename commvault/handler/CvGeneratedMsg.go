package handler

type MsgCreateAccessPathForBucketOfCloudStorageRequest struct {
    MediaAgent     *MsgIdName `json:"mediaAgent,omitempty"`
}

type MsgIdName struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgCreateAccessPathForBucketOfCloudStorageResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgDeleteAccessPathForBucketOfCloudStorageResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateCloudStorageAzureRequest struct {
    MediaAgent                  *MsgIdName `json:"mediaAgent,omitempty"`
    Name                        *string `json:"name,omitempty"`
    Container                   *string `json:"container,omitempty"`
    StorageClass                *string `json:"storageClass,omitempty"`
    ServiceHost                 *string `json:"serviceHost,omitempty"`
    AccountName                 *string `json:"accountName,omitempty"`
    Credentials                 *MsgIdName `json:"credentials,omitempty"`
    CloudType                   *string `json:"cloudType,omitempty"`
    Authentication              *string `json:"authentication,omitempty"`
    DeduplicationDBLocation[]   MsgDedupePathSet `json:"deduplicationDBLocation,omitempty"`
    UseDeduplication            *bool `json:"useDeduplication,omitempty"`
}

type MsgDedupePathSet struct {
    Path           *string `json:"path,omitempty"`
    MediaAgent     *MsgIdName `json:"mediaAgent,omitempty"`
}

type MsgCreateCloudStorageAzureResponse struct {
    Name             *string `json:"name,omitempty"`
    Id               *int `json:"id,omitempty"`
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgGetCloudStorageByIdResponse struct {
    Name                    *string `json:"name,omitempty"`
    Id                      *int `json:"id,omitempty"`
    Bucket[]                MsgIdNameStatusSet `json:"bucket,omitempty"`
    General                 *MsgCloudStorageGeneralInfo `json:"general,omitempty"`
    Security[]              MsgSecurityAssocSet `json:"security,omitempty"`
    Encryption              *MsgEncryption `json:"encryption,omitempty"`
    AssociatedPlans[]       MsgIdNameSet `json:"associatedPlans,omitempty"`
    CacheConfigurations     *MsgCacheConfigurations `json:"cacheConfigurations,omitempty"`
}

type MsgIdNameStatusSet struct {
    Name       *string `json:"name,omitempty"`
    Id         *int `json:"id,omitempty"`
    Status     *string `json:"status,omitempty"`
}

type MsgCloudStorageGeneralInfo struct {
    VendorType               *string `json:"vendorType,omitempty"`
    DeduplicationSavings     *string `json:"deduplicationSavings,omitempty"`
    FreeSpace                *int `json:"freeSpace,omitempty"`
    TotalCapacity            *int `json:"totalCapacity,omitempty"`
    Type                     *string `json:"type,omitempty"`
    SizeOnDisk               *int `json:"sizeOnDisk,omitempty"`
}

type MsgSecurityAssocSet struct {
    Role                     *MsgIdName `json:"role,omitempty"`
    IsCreatorAssociation     *bool `json:"isCreatorAssociation,omitempty"`
    ExternalUserGroup        *MsgexternalUserGroup `json:"externalUserGroup,omitempty"`
    PermissionList[]         MsgPermissionRespSet `json:"permissionList,omitempty"`
    User                     *MsgIdName `json:"user,omitempty"`
    UserGroup                *MsgIdName `json:"userGroup,omitempty"`
}

type MsgexternalUserGroup struct {
    ProviderId       *int `json:"providerId,omitempty"`
    Name             *string `json:"name,omitempty"`
    Id               *int `json:"id,omitempty"`
    ProviderName     *string `json:"providerName,omitempty"`
}

type MsgPermissionRespSet struct {
    PermissionId       *int `json:"permissionId,omitempty"`
    Exclude            *bool `json:"exclude,omitempty"`
    Type               *string `json:"type,omitempty"`
    CategoryName       *string `json:"categoryName,omitempty"`
    CategoryId         *int `json:"categoryId,omitempty"`
    PermissionName     *string `json:"permissionName,omitempty"`
}

type MsgEncryption struct {
    Cipher          *string `json:"cipher,omitempty"`
    KeyLength       *int `json:"keyLength,omitempty"`
    Encrypt         *bool `json:"encrypt,omitempty"`
    KeyProvider     *MsgIdName `json:"keyProvider,omitempty"`
}

type MsgIdNameSet struct {
    Id     *int `json:"id,omitempty"`
}

type MsgCacheConfigurations struct {
    Enable            *bool `json:"enable,omitempty"`
    MetadataCache[]   MsgMetadataCacheSet `json:"metadataCache,omitempty"`
}

type MsgMetadataCacheSet struct {
    Path           *string `json:"path,omitempty"`
    MediaAgent     *MsgIdName `json:"mediaAgent,omitempty"`
}

type MsgDeleteCloudStorageByIdResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgModifyCloudStorageByIdRequest struct {
    Security[]     MsgUpdateSecurityAssocSet `json:"security,omitempty"`
    NewName        *string `json:"newName,omitempty"`
    Encryption     *MsgEncryption `json:"encryption,omitempty"`
}

type MsgUpdateSecurityAssocSet struct {
    Role          *MsgIdName `json:"role,omitempty"`
    User          *MsgIdName `json:"user,omitempty"`
    UserGroup     *MsgIdName `json:"userGroup,omitempty"`
}

type MsgModifyCloudStorageByIdResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateCloudStorageS3Request struct {
    MediaAgent                  *MsgIdName `json:"mediaAgent,omitempty"`
    Name                        *string `json:"name,omitempty"`
    Bucket                      *string `json:"bucket,omitempty"`
    StorageClass                *string `json:"storageClass,omitempty"`
    ServiceHost                 *string `json:"serviceHost,omitempty"`
    Credentials                 *MsgIdName `json:"credentials,omitempty"`
    CloudType                   *string `json:"cloudType,omitempty"`
    ArnRole                     *string `json:"arnRole,omitempty"`
    Authentication              *string `json:"authentication,omitempty"`
    DeduplicationDBLocation[]   MsgDedupePathSet `json:"deduplicationDBLocation,omitempty"`
    UseDeduplication            *bool `json:"useDeduplication,omitempty"`
}

type MsgCreateCloudStorageS3Response struct {
    Name             *string `json:"name,omitempty"`
    Id               *int `json:"id,omitempty"`
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateServerGroupsRequest struct {
    VirtualAssociation       *MsgVirtualServerGroupAssociationDetails `json:"virtualAssociation,omitempty"`
    AutomaticAssociation     *MsgAutomaticServerGroupAssociationDetails `json:"automaticAssociation,omitempty"`
    Name                     *string `json:"name,omitempty"`
    GlobalConfigInfo         *MsgCreateGlobalConfigInfo `json:"globalConfigInfo,omitempty"`
    Description              *string `json:"description,omitempty"`
    ManualAssociation        *MsgManualServerGroupAssociationDetails `json:"manualAssociation,omitempty"`
    ServerGroupType          *string `json:"serverGroupType,omitempty"`
}

type MsgVirtualServerGroupAssociationDetails struct {
    ClientAssociation[]   MsgclientAssociationServerGroupContentSet `json:"clientAssociation,omitempty"`
    VirtualServers[]      MsgIdNameSet `json:"virtualServers,omitempty"`
    Rules                 *MsgRuleGroupContent `json:"rules,omitempty"`
    VirtualInstance       *string `json:"virtualInstance,omitempty"`
}

type MsgclientAssociationServerGroupContentSet struct {
    AssociationRule[]    MsgVirtualMachinecontentSet `json:"associationRule,omitempty"`
    AssociatedClient     *MsgassociatedClientId `json:"associatedClient,omitempty"`
}

type MsgVirtualMachinecontentSet struct {
    Name     *string `json:"name,omitempty"`
    GUID     *string `json:"GUID,omitempty"`
    Type     *string `json:"type,omitempty"`
}

type MsgassociatedClientId struct {
    ClientID     *int `json:"clientID,omitempty"`
}

type MsgRuleGroupContent struct {
    GuestCredentialAssocId     *int `json:"guestCredentialAssocId,omitempty"`
    GuestCredentials           *MsgVMGuestCredentials `json:"guestCredentials,omitempty"`
    MatchRule                  *string `json:"matchRule,omitempty"`
    Description                *string `json:"description,omitempty"`
    Rules[]                    MsgRuleContentSet `json:"rules,omitempty"`
    ExistingCredential         *MsgVMExistingCredential `json:"existingCredential,omitempty"`
}

type MsgVMGuestCredentials struct {
    Password     *string `json:"password,omitempty"`
    UserName     *string `json:"userName,omitempty"`
}

type MsgRuleContentSet struct {
    Condition   *string `json:"condition,omitempty"`
    DisplayName *string `json:"displayName,omitempty"`
    Name        *string `json:"name,omitempty"`
    GUID        *string `json:"GUID,omitempty"`
    Description *string `json:"description,omitempty"`
    Type        *string `json:"type,omitempty"`
    Value       *string `json:"value,omitempty"`
}

type MsgVMExistingCredential struct {
    CredentialId       *int `json:"credentialId,omitempty"`
    CredentialName     *string `json:"credentialName,omitempty"`
}

type MsgAutomaticServerGroupAssociationDetails struct {
    ServerGroupRule       *MsgServerRuleGroups `json:"serverGroupRule,omitempty"`
    ConfirmRuleChange     *bool `json:"confirmRuleChange,omitempty"`
    ServerGroupId         *int `json:"serverGroupId,omitempty"`
    ClientScope           *MsgClientScopeDetails `json:"clientScope,omitempty"`
}

type MsgServerRuleGroups struct {
    Match         *string `json:"match,omitempty"`
    RuleGroup[]   MsgServerRuleGroupSet `json:"ruleGroup,omitempty"`
}

type MsgServerRuleGroupSet struct {
    Match     *string `json:"match,omitempty"`
    Rules[]   MsgServerRuleSet `json:"rules,omitempty"`
}

type MsgServerRuleSet struct {
    RuleSecValue       *string `json:"ruleSecValue,omitempty"`
    RuleValue          *string `json:"ruleValue,omitempty"`
    MatchCondition     *string `json:"matchCondition,omitempty"`
    RuleName           *string `json:"ruleName,omitempty"`
}

type MsgClientScopeDetails struct {
    EntityInfo          *MsgIdNameGUID `json:"entityInfo,omitempty"`
    ClientScopeType     *string `json:"clientScopeType,omitempty"`
}

type MsgIdNameGUID struct {
    GUID     *string `json:"GUID,omitempty"`
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgCreateGlobalConfigInfo struct {
    ScopeFilterQuery        *string `json:"scopeFilterQuery,omitempty"`
    Companies[]             MsgGlobalConfigCompanyInfoSet `json:"companies,omitempty"`
    ApplyOnAllCommCells     *bool `json:"applyOnAllCommCells,omitempty"`
    Commcells[]             MsgGlobalConfigCommcellInfoSet `json:"commcells,omitempty"`
    Scope                   *string `json:"scope,omitempty"`
    Name                    *string `json:"name,omitempty"`
    ApplyOnAllCompanies     *bool `json:"applyOnAllCompanies,omitempty"`
    ActionOnLocalEntity     *string `json:"actionOnLocalEntity,omitempty"`
}

type MsgGlobalConfigCompanyInfoSet struct {
    Name     *string `json:"name,omitempty"`
    Guid     *string `json:"guid,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgGlobalConfigCommcellInfoSet struct {
    DisplayName     *string `json:"displayName,omitempty"`
    Name            *string `json:"name,omitempty"`
    Guid            *string `json:"guid,omitempty"`
    Id              *int `json:"id,omitempty"`
}

type MsgManualServerGroupAssociationDetails struct {
    Associatedservers[]   MsgIdNameSet `json:"associatedservers,omitempty"`
    OperationType         *string `json:"operationType,omitempty"`
}

type MsgCreateServerGroupsResponse struct {
    ServerGroupInfo     *MsgIdNameGUID `json:"serverGroupInfo,omitempty"`
}

type MsgGetServerGroupIdDetailsResponse struct {
    ActivityControl       *MsgactivityControl `json:"activityControl,omitempty"`
    General               *MsggeneralInfoServerGroup `json:"general,omitempty"`
    Security[]            MsgSecurityAssocSet `json:"security,omitempty"`
    FileExceptions        *MsgfileExceptionsDetail `json:"fileExceptions,omitempty"`
    BlackoutWindow[]      MsgblackoutWindowDetailsSet `json:"blackoutWindow,omitempty"`
    ServerGroup           *MsgIdName `json:"serverGroup,omitempty"`
    Description           *string `json:"description,omitempty"`
    AssociatedServers[]   MsgserverDetailsSet `json:"associatedServers,omitempty"`
    PowerManagement       *MsgIdName `json:"powerManagement,omitempty"`
}

type MsgactivityControl struct {
    DataRestore     *bool `json:"dataRestore,omitempty"`
    DataAging       *bool `json:"dataAging,omitempty"`
    Databackup      *bool `json:"databackup,omitempty"`
}

type MsggeneralInfoServerGroup struct {
    AutoDiscover             *bool `json:"autoDiscover,omitempty"`
    EnableDataEncryption     *bool `json:"enableDataEncryption,omitempty"`
    Region                   *MsgIdName `json:"region,omitempty"`
}

type MsgfileExceptionsDetail struct {
    UseGroupFilters     *bool `json:"useGroupFilters,omitempty"`
    WindowsFilters[]    string `json:"windowsFilters,omitempty"`
    UnixFilters[]       string `json:"unixFilters,omitempty"`
}

type MsgblackoutWindowDetailsSet struct {
    DoNotSubmitJob       *bool `json:"doNotSubmitJob,omitempty"`
    BetweenDates         *bool `json:"betweenDates,omitempty"`
    DoNotRunJob[]        MsgdoNotRunJobDetailsSet `json:"doNotRunJob,omitempty"`
    EndDate              *int `json:"endDate,omitempty"`
    Name                 *string `json:"name,omitempty"`
    BackupOperations     *MsgbackupOperationsList `json:"backupOperations,omitempty"`
    StartDate            *int `json:"startDate,omitempty"`
}

type MsgdoNotRunJobDetailsSet struct {
    DayTimeEnd       *int `json:"dayTimeEnd,omitempty"`
    DayTimeStart     *int `json:"dayTimeStart,omitempty"`
    OfWeeks[]        string `json:"ofWeeks,omitempty"`
    OnDays[]         string `json:"onDays,omitempty"`
}

type MsgbackupOperationsList struct {
    IncrementalAndDifferential     *bool `json:"incrementalAndDifferential,omitempty"`
    SyntheticFull                  *bool `json:"syntheticFull,omitempty"`
    TransactionLog                 *bool `json:"transactionLog,omitempty"`
    Full                           *bool `json:"full,omitempty"`
}

type MsgserverDetailsSet struct {
    Agent[]          MsgIdNameSet `json:"agent,omitempty"`
    Os               *string `json:"os,omitempty"`
    UpdateStatus     *string `json:"updateStatus,omitempty"`
    Name             *string `json:"name,omitempty"`
    Id               *int `json:"id,omitempty"`
    Version          *string `json:"version,omitempty"`
}

type MsgDeleteServerGroupResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgUpdateServerGroupAssociationRequest struct {
    VirtualAssociation       *MsgVirtualServerGroupAssociationDetails `json:"virtualAssociation,omitempty"`
    AutomaticAssociation     *MsgAutomaticServerGroupAssociationDetails `json:"automaticAssociation,omitempty"`
    ServerGroup              *MsgIdName `json:"serverGroup,omitempty"`
    Description              *string `json:"description,omitempty"`
    ManualAssociation        *MsgManualServerGroupAssociationDetails `json:"manualAssociation,omitempty"`
    ServerGroupType          *string `json:"serverGroupType,omitempty"`
}

type MsgUpdateServerGroupAssociationResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgGetUserDetailsResponse struct {
    ServiceType                    *string `json:"serviceType,omitempty"`
    GUID                           *string `json:"GUID,omitempty"`
    FullName                       *string `json:"fullName,omitempty"`
    Description                    *string `json:"description,omitempty"`
    AssociatedUserGroups[]         MsgIdNameProviderSet `json:"associatedUserGroups,omitempty"`
    Enabled                        *bool `json:"enabled,omitempty"`
    LockInfo                       *MsgLockProperties `json:"lockInfo,omitempty"`
    AuthenticationMethod           *string `json:"authenticationMethod,omitempty"`
    Name                           *string `json:"name,omitempty"`
    LastLoggedIn                   *int64 `json:"lastLoggedIn,omitempty"`
    Company                        *MsgIdName `json:"company,omitempty"`
    AuthenticationMethodServer     *MsgIdNameCompany `json:"authenticationMethodServer,omitempty"`
    Id                             *int `json:"id,omitempty"`
    Plan                           *MsgIdName `json:"plan,omitempty"`
    Email                          *string `json:"email,omitempty"`
    UserPrincipalName              *string `json:"userPrincipalName,omitempty"`
}

type MsgIdNameProviderSet struct {
    Provider     *MsgIdName `json:"provider,omitempty"`
    Name         *string `json:"name,omitempty"`
    Id           *int `json:"id,omitempty"`
}

type MsgLockProperties struct {
    IsLocked      *bool `json:"isLocked,omitempty"`
    StartTime     *int `json:"startTime,omitempty"`
    EndTime       *int `json:"endTime,omitempty"`
}

type MsgIdNameCompany struct {
    Name        *string `json:"name,omitempty"`
    Company     *MsgIdName `json:"company,omitempty"`
    Id          *int `json:"id,omitempty"`
}

type MsgDeleteUserResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgModifyUserRequest struct {
    NewName                  *string `json:"newName,omitempty"`
    AuthenticationMethod     *string `json:"authenticationMethod,omitempty"`
    FullName                 *string `json:"fullName,omitempty"`
    NewPassword              *string `json:"newPassword,omitempty"`
    Plan                     *MsgIdName `json:"plan,omitempty"`
    Email                    *string `json:"email,omitempty"`
    Enabled                  *bool `json:"enabled,omitempty"`
    UserPrincipalName        *string `json:"userPrincipalName,omitempty"`
    ValidationPassword       *string `json:"validationPassword,omitempty"`
}

type MsgModifyUserResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateUserRequest struct {
    Users[]   MsgCreateUserSet `json:"users,omitempty"`
}

type MsgCreateUserSet struct {
    Password                      *string `json:"password,omitempty"`
    Name                          *string `json:"name,omitempty"`
    FullName                      *string `json:"fullName,omitempty"`
    Company                       *MsgIdName `json:"company,omitempty"`
    UseSystemGeneratePassword     *bool `json:"useSystemGeneratePassword,omitempty"`
    InviteUser                    *bool `json:"inviteUser,omitempty"`
    Plan                          *MsgIdName `json:"plan,omitempty"`
    Email                         *string `json:"email,omitempty"`
}

type MsgCreateUserResponse struct {
    Users[]   MsgIdNameGUIDSet `json:"users,omitempty"`
}

type MsgIdNameGUIDSet struct {
    GUID     *string `json:"GUID,omitempty"`
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsggetProtectionGroupPropertiesResponse struct {
    FilterQueryCount              *int `json:"filterQueryCount,omitempty"`
    ProtectionGroupProperties     *MsgWorkloadProtectionGroupProperties `json:"protectionGroupProperties,omitempty"`
}

type MsgWorkloadProtectionGroupProperties struct {
    ActivityControl      *MsgActivityControlOptions `json:"activityControl,omitempty"`
    AccessNodeList       *MsgaccessNodeListModel `json:"accessNodeList,omitempty"`
    Agent                *MsgIdName `json:"agent,omitempty"`
    Instance             *MsgIdName `json:"instance,omitempty"`
    CreationTime         *int `json:"creationTime,omitempty"`
    CloudConnection      *MsgIdName `json:"cloudConnection,omitempty"`
    FilterContent[]      MsgRuleGroupContentSet `json:"filterContent,omitempty"`
    Workloads[]          MsgProtectionGroupWorkloadSet `json:"workloads,omitempty"`
    Backupset            *MsgIdName `json:"backupset,omitempty"`
    ServerGroup          *MsgIdName `json:"serverGroup,omitempty"`
    TimeZone             *MsgIdName `json:"timeZone,omitempty"`
    AllCloudAccounts     *bool `json:"allCloudAccounts,omitempty"`
    Content[]            MsgRuleGroupContentSet `json:"content,omitempty"`
    LastBackup           *MsgLastBackupJobInfo `json:"lastBackup,omitempty"`
    CloudAccounts[]      MsgCloudAccountSet `json:"cloudAccounts,omitempty"`
    Name                 *string `json:"name,omitempty"`
    DeleteActions        *MsgWorkloadProtectionGroupDeleteSettings `json:"deleteActions,omitempty"`
    Company              *MsgcompanyInfo `json:"company,omitempty"`
    Id                   *int `json:"id,omitempty"`
    FilterWorkloads[]    MsgProtectionGroupWorkloadSet `json:"filterWorkloads,omitempty"`
    Plan                 *MsgIdName `json:"plan,omitempty"`
    Status               *int `json:"status,omitempty"`
}

type MsgActivityControlOptions struct {
    RestoreActivityControlOptions     *MsgActivityControlOptionsProp `json:"restoreActivityControlOptions,omitempty"`
    BackupActivityControlOptions      *MsgActivityControlOptionsProp `json:"backupActivityControlOptions,omitempty"`
    EnableBackup                      *bool `json:"enableBackup,omitempty"`
    EnableRestore                     *bool `json:"enableRestore,omitempty"`
}

type MsgActivityControlOptionsProp struct {
    DelayTime              *MsgActivityControlTileDelayTime `json:"delayTime,omitempty"`
    ActivityType           *string `json:"activityType,omitempty"`
    EnableAfterADelay      *bool `json:"enableAfterADelay,omitempty"`
    EnableActivityType     *bool `json:"enableActivityType,omitempty"`
}

type MsgActivityControlTileDelayTime struct {
    TimeZone     *MsgIdName `json:"timeZone,omitempty"`
    Time         *int `json:"time,omitempty"`
    Value        *string `json:"value,omitempty"`
}

type MsgaccessNodeListModel struct {
    AccessNodeMessage     *string `json:"accessNodeMessage,omitempty"`
    ResourcePoolName      *string `json:"resourcePoolName,omitempty"`
    AccessNode[]          MsgaccessNodeModelSet `json:"accessNode,omitempty"`
}

type MsgaccessNodeModelSet struct {
    Id       *int `json:"id,omitempty"`
    Type     *int `json:"type,omitempty"`
}

type MsgRuleGroupContentSet struct {
    GuestCredentialAssocId     *int `json:"guestCredentialAssocId,omitempty"`
    GuestCredentials           *MsgVMGuestCredentials `json:"guestCredentials,omitempty"`
    MatchRule                  *string `json:"matchRule,omitempty"`
    Description                *string `json:"description,omitempty"`
    Rules[]                    MsgRuleContentSet `json:"rules,omitempty"`
    ExistingCredential         *MsgVMExistingCredential `json:"existingCredential,omitempty"`
}

type MsgProtectionGroupWorkloadSet struct {
    WorkloadOptions     *MsgWorkloadOptions `json:"workloadOptions,omitempty"`
    Solution            *MsgIdName `json:"solution,omitempty"`
    Workload            *MsgIdName `json:"workload,omitempty"`
}

type MsgWorkloadOptions struct {
    IsLongTermRetention     *bool `json:"isLongTermRetention,omitempty"`
    Credential              *MsgIdName `json:"credential,omitempty"`
    IsRapidRecovery         *bool `json:"isRapidRecovery,omitempty"`
}

type MsgLastBackupJobInfo struct {
    JobId             *int `json:"jobId,omitempty"`
    FailureReason     *string `json:"failureReason,omitempty"`
    Time              *int64 `json:"time,omitempty"`
    Status            *string `json:"status,omitempty"`
}

type MsgCloudAccountSet struct {
    Name      *string `json:"name,omitempty"`
    Id        *string `json:"id,omitempty"`
    Uuid      *string `json:"uuid,omitempty"`
    Email     *string `json:"email,omitempty"`
}

type MsgWorkloadProtectionGroupDeleteSettings struct {
    DeconfigureResources     *bool `json:"deconfigureResources,omitempty"`
    DecoupleResources        *bool `json:"decoupleResources,omitempty"`
}

type MsgcompanyInfo struct {
    Name                *string `json:"name,omitempty"`
    MultiCommcellId     *int `json:"multiCommcellId,omitempty"`
    Id                  *int `json:"id,omitempty"`
}

type MsgDeleteWorkloadProtectionGroupResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgUpdateWorkloadProtectionGroupRequest struct {
    ContentOperationType           *string `json:"contentOperationType,omitempty"`
    FilterContent[]                MsgRuleGroupContentSet `json:"filterContent,omitempty"`
    Workloads[]                    MsgProtectionGroupWorkloadSet `json:"workloads,omitempty"`
    AllCloudAccounts               *bool `json:"allCloudAccounts,omitempty"`
    CloudAccountsOperationType     *string `json:"cloudAccountsOperationType,omitempty"`
    Type                           *string `json:"type,omitempty"`
    Content[]                      MsgRuleGroupContentSet `json:"content,omitempty"`
    ProtectionGroup                *MsgIdName `json:"protectionGroup,omitempty"`
    CloudAccounts[]                MsgCloudAccountSet `json:"cloudAccounts,omitempty"`
    NewName                        *string `json:"newName,omitempty"`
    AwsAccountDiscoveryDetails     *MsgAWSOrganizationAccountDiscoveryDetails `json:"awsAccountDiscoveryDetails,omitempty"`
    DeleteActions                  *MsgWorkloadProtectionGroupDeleteSettings `json:"deleteActions,omitempty"`
    FilterContentOperationType     *string `json:"filterContentOperationType,omitempty"`
    FilterWorkloads[]              MsgProtectionGroupWorkloadSet `json:"filterWorkloads,omitempty"`
    Plan                           *MsgIdName `json:"plan,omitempty"`
}

type MsgAWSOrganizationAccountDiscoveryDetails struct {
    RoleNameWithPath           *string `json:"roleNameWithPath,omitempty"`
    AccountAccessNodes[]       MsgAccessNodeItemSet `json:"accountAccessNodes,omitempty"`
    BackupServiceAccountId     *string `json:"backupServiceAccountId,omitempty"`
}

type MsgAccessNodeItemSet struct {
    DisplayName        *string `json:"displayName,omitempty"`
    Name               *string `json:"name,omitempty"`
    Id                 *int `json:"id,omitempty"`
    AccessNodeType     *string `json:"accessNodeType,omitempty"`
}

type MsgUpdateWorkloadProtectionGroupResponse struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgCreateProtectionGroupRequest struct {
    CloudConnection                *MsgIdName `json:"cloudConnection,omitempty"`
    Workloads[]                    MsgProtectionGroupWorkloadSet `json:"workloads,omitempty"`
    AllCloudAccounts               *bool `json:"allCloudAccounts,omitempty"`
    Type                           *string `json:"type,omitempty"`
    Content[]                      MsgRuleGroupContentSet `json:"content,omitempty"`
    ContentFilter[]                MsgRuleGroupContentSet `json:"contentFilter,omitempty"`
    CloudAccounts[]                MsgCloudAccountSet `json:"cloudAccounts,omitempty"`
    AwsAccountDiscoveryDetails     *MsgAWSOrganizationAccountDiscoveryDetails `json:"awsAccountDiscoveryDetails,omitempty"`
    Name                           *string `json:"name,omitempty"`
    DeleteActions                  *MsgWorkloadProtectionGroupDeleteSettings `json:"deleteActions,omitempty"`
    FilterWorkloads[]              MsgProtectionGroupWorkloadSet `json:"filterWorkloads,omitempty"`
    Plan                           *MsgIdName `json:"plan,omitempty"`
    BackupOnPostCreation           *bool `json:"backupOnPostCreation,omitempty"`
}

type MsgCreateProtectionGroupResponse struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgCreateKubernetesClusterOpRequest struct {
    SkipCredentialValidation     *bool `json:"skipCredentialValidation,omitempty"`
    SslThumbprint                *string `json:"sslThumbprint,omitempty"`
    SkipSSLValidation            *bool `json:"skipSSLValidation,omitempty"`
    ApiServer                    *string `json:"apiServer,omitempty"`
    ServiceAccount               *string `json:"serviceAccount,omitempty"`
    ServiceToken                 *string `json:"serviceToken,omitempty"`
    AccessNodes[]                MsgIdNameTypeSet `json:"accessNodes,omitempty"`
    ServiceType                  *string `json:"serviceType,omitempty"`
    EtcdProtection               *MsgEtcdProtectionItem `json:"etcdProtection,omitempty"`
    Name                         *string `json:"name,omitempty"`
}

type MsgIdNameTypeSet struct {
    Id       *int `json:"id,omitempty"`
    Type     *string `json:"type,omitempty"`
}

type MsgEtcdProtectionItem struct {
    Plan        *MsgIdName `json:"plan,omitempty"`
    Enabled     *bool `json:"enabled,omitempty"`
}

type MsgCreateKubernetesClusterOpResponse struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
    Etcd     *MsgIdName `json:"etcd,omitempty"`
}

type MsgGetKubernetesClusterDetailsResponse struct {
    DisplayName          *string `json:"displayName,omitempty"`
    Name                 *string `json:"name,omitempty"`
    Id                   *int `json:"id,omitempty"`
    ApplicationCount     *MsgKubernetesApplicationCountInfo `json:"applicationCount,omitempty"`
    ActivityControl      *MsgClusterActivityControlOptions `json:"activityControl,omitempty"`
    Instance             *MsgIdName `json:"instance,omitempty"`
    EtcdProtection       *MsgGetEtcdProtectionItem `json:"etcdProtection,omitempty"`
    Version              *string `json:"version,omitempty"`
    AccessNode[]         MsgIdNameSet `json:"accessNode,omitempty"`
    CloudStorage         *MsgKubernetesCloudStorage `json:"cloudStorage,omitempty"`
    Tags[]               MsgIdNameValueSet `json:"tags,omitempty"`
    CommonProperties     *MsgClusterDetailsCommonProps `json:"commonProperties,omitempty"`
    Options              *MsgEditClusterAdvancedOptionsInfo `json:"options,omitempty"`
    ApiServer            *string `json:"apiServer,omitempty"`
    ClientGroups[]       MsgIdNameSet `json:"clientGroups,omitempty"`
    Region               *MsgIdName `json:"region,omitempty"`
}

type MsgKubernetesApplicationCountInfo struct {
    ProtectedCount             *int `json:"protectedCount,omitempty"`
    BackupUpWithErrorCount     *int `json:"backupUpWithErrorCount,omitempty"`
    PendingCount               *int `json:"pendingCount,omitempty"`
    NotProtectedCount          *int `json:"notProtectedCount,omitempty"`
    NeverBackedUpCount         *int `json:"neverBackedUpCount,omitempty"`
    TotalCount                 *int `json:"totalCount,omitempty"`
}

type MsgClusterActivityControlOptions struct {
    EnableBackup      *bool `json:"enableBackup,omitempty"`
    EnableRestore     *bool `json:"enableRestore,omitempty"`
}

type MsgGetEtcdProtectionItem struct {
    Name        *string `json:"name,omitempty"`
    Id          *int `json:"id,omitempty"`
    Plan        *MsgIdName `json:"plan,omitempty"`
    Enabled     *bool `json:"enabled,omitempty"`
}

type MsgKubernetesCloudStorage struct {
    Region          *MsgIdName `json:"region,omitempty"`
    StoragePool     *MsgIdName `json:"storagePool,omitempty"`
}

type MsgIdNameValueSet struct {
    Name      *string `json:"name,omitempty"`
    Id        *int `json:"id,omitempty"`
    Value     *string `json:"value,omitempty"`
}

type MsgClusterDetailsCommonProps struct {
    Security                 *MsgClusterDetailsCommonClientSecurity `json:"security,omitempty"`
    AssociatedUserGroups[]   MsgIdNameSet `json:"associatedUserGroups,omitempty"`
}

type MsgClusterDetailsCommonClientSecurity struct {
    Owners[]   string `json:"owners,omitempty"`
}

type MsgEditClusterAdvancedOptionsInfo struct {
    ConfigNamespace     *string `json:"configNamespace,omitempty"`
    JobStepWaitTime     *MsgJobStepWaitTimeOptions `json:"jobStepWaitTime,omitempty"`
    ImageRegistry       *MsgClusterImageRegistryOptions `json:"imageRegistry,omitempty"`
}

type MsgJobStepWaitTimeOptions struct {
    SnapshotReady        *int `json:"snapshotReady,omitempty"`
    WorkerPodStartup     *int `json:"workerPodStartup,omitempty"`
    SnapshotCleanup      *int `json:"snapshotCleanup,omitempty"`
    ResourceCleanup      *int `json:"resourceCleanup,omitempty"`
}

type MsgClusterImageRegistryOptions struct {
    PullSecret     *string `json:"pullSecret,omitempty"`
    Url            *string `json:"url,omitempty"`
}

type MsgUpdateKubernetesPropertiesRequest struct {
    SkipCredentialValidation     *bool `json:"skipCredentialValidation,omitempty"`
    SslThumbprint                *string `json:"sslThumbprint,omitempty"`
    SkipSSLValidation            *bool `json:"skipSSLValidation,omitempty"`
    ApiServer                    *string `json:"apiServer,omitempty"`
    ServiceAccount               *string `json:"serviceAccount,omitempty"`
    ServiceToken                 *string `json:"serviceToken,omitempty"`
    AccessNodes[]                MsgIdNameTypeSet `json:"accessNodes,omitempty"`
    ServiceType                  *string `json:"serviceType,omitempty"`
    ActivityControl              *MsgEditClusterActivityControlOptions `json:"activityControl,omitempty"`
    EtcdProtection               *MsgGetEtcdProtectionItem `json:"etcdProtection,omitempty"`
    Name                         *string `json:"name,omitempty"`
    Options                      *MsgEditClusterAdvancedOptionsInfo `json:"options,omitempty"`
    Region                       *MsgIdName `json:"region,omitempty"`
    Tags[]                       MsgNameValueSet `json:"tags,omitempty"`
}

type MsgEditClusterActivityControlOptions struct {
    EnableBackupAfterADelay      *int `json:"enableBackupAfterADelay,omitempty"`
    EnableBackup                 *bool `json:"enableBackup,omitempty"`
    EnableRestoreAfterADelay     *int `json:"enableRestoreAfterADelay,omitempty"`
    EnableRestore                *bool `json:"enableRestore,omitempty"`
}

type MsgNameValueSet struct {
    Name      *string `json:"name,omitempty"`
    Value     *string `json:"value,omitempty"`
}

type MsgUpdateKubernetesPropertiesResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgRetireKubernetesClusterResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsggetReplicationGroupDetailsAmazonRequest struct {
    Summary                      *MsgReplicationGroupSummary `json:"summary,omitempty"`
    Rpo                          *MsgRpo `json:"rpo,omitempty"`
    Name                         *string `json:"name,omitempty"`
    Id                           *int `json:"id,omitempty"`
    Storage                      *MsgReplicationGroupStorageList `json:"storage,omitempty"`
    Vendor                       *string `json:"vendor,omitempty"`
    AdvancedOption               *MsgReplicationGroupAdvOptionsAmazon `json:"advancedOption,omitempty"`
    ReplicationConfiguration[]   MsgReplicationConfigurationAmazonSet `json:"replicationConfiguration,omitempty"`
}

type MsgReplicationGroupSummary struct {
    RecoveryTarget        *string `json:"recoveryTarget,omitempty"`
    ReplicationType       *string `json:"replicationType,omitempty"`
    DestinationVendor     *string `json:"destinationVendor,omitempty"`
    Source                *string `json:"source,omitempty"`
    State                 *string `json:"state,omitempty"`
}

type MsgRpo struct {
    ReplicationFrequency     *int `json:"replicationFrequency,omitempty"`
}

type MsgReplicationGroupStorageList struct {
    Copies[]               MsgStorageCopySet `json:"copies,omitempty"`
    CopyForReplication     *string `json:"copyForReplication,omitempty"`
}

type MsgStorageCopySet struct {
    Name            *string `json:"name,omitempty"`
    StoragePool     *MsgIdName `json:"storagePool,omitempty"`
    Retention       *int `json:"retention,omitempty"`
}

type MsgReplicationGroupAdvOptionsAmazon struct {
    ValidateDestinationVM      *bool `json:"validateDestinationVM,omitempty"`
    ContinueOnFailure          *bool `json:"continueOnFailure,omitempty"`
    TransportMode              *string `json:"transportMode,omitempty"`
    DeployVmWhenFailover       *bool `json:"deployVmWhenFailover,omitempty"`
    FailoverDelay              *int `json:"failoverDelay,omitempty"`
    UnconditionalOverwrite     *bool `json:"unconditionalOverwrite,omitempty"`
}

type MsgReplicationConfigurationAmazonSet struct {
    DestinationVM                  *string `json:"destinationVM,omitempty"`
    SourceVMGuid                   *string `json:"sourceVMGuid,omitempty"`
    OverrideReplicationOptions     *MsgOverrideReplicationOptionsAmazon `json:"overrideReplicationOptions,omitempty"`
    SourceVM                       *string `json:"sourceVM,omitempty"`
    TestFailoverInstanceType       *string `json:"testFailoverInstanceType,omitempty"`
    InstanceType                   *string `json:"instanceType,omitempty"`
    Datacenter                     *string `json:"datacenter,omitempty"`
    AvailabilityZone               *string `json:"availabilityZone,omitempty"`
}

type MsgOverrideReplicationOptionsAmazon struct {
    VolumeType                              *string `json:"volumeType,omitempty"`
    GuestCreds                              *MsgGuestCreds `json:"guestCreds,omitempty"`
    AutoSelectSecurityGroup                 *bool `json:"autoSelectSecurityGroup,omitempty"`
    TestFailoverSecurityGroups[]            MsgSecurityGroupSet `json:"testFailoverSecurityGroups,omitempty"`
    KeyPair                                 *string `json:"keyPair,omitempty"`
    SecurityGroups[]                        MsgSecurityGroupSet `json:"securityGroups,omitempty"`
    EncryptionKey                           *string `json:"encryptionKey,omitempty"`
    IAMRole                                 *MsgGuidName `json:"IAMRole,omitempty"`
    Network                                 *MsgAmazonNetwork `json:"network,omitempty"`
    TestFailoverNetwork                     *MsgAmazonNetwork `json:"testFailoverNetwork,omitempty"`
    AutoSelectTestFailoverSecurityGroup     *bool `json:"autoSelectTestFailoverSecurityGroup,omitempty"`
}

type MsgGuestCreds struct {
    Password         *string `json:"password,omitempty"`
    ComputerName     *string `json:"computerName,omitempty"`
    UserName         *string `json:"userName,omitempty"`
}

type MsgSecurityGroupSet struct {
    Name     *string `json:"name,omitempty"`
    Id       *string `json:"id,omitempty"`
}

type MsgGuidName struct {
    Name     *string `json:"name,omitempty"`
    Guid     *string `json:"guid,omitempty"`
}

type MsgAmazonNetwork struct {
    SubnetId             *string `json:"subnetId,omitempty"`
    DisplayName          *string `json:"displayName,omitempty"`
    SourceNetworkId      *string `json:"sourceNetworkId,omitempty"`
    Name                 *string `json:"name,omitempty"`
    PrivateIPaddress     *string `json:"privateIPaddress,omitempty"`
}

type MsgCreateReplicationGroupAmazonRequest struct {
    RecoveryTarget                 *MsgIdName `json:"recoveryTarget,omitempty"`
    FrequencyInMinutes             *int `json:"frequencyInMinutes,omitempty"`
    Name                           *string `json:"name,omitempty"`
    Storage[]                      MsgStorageCopyCreateSet `json:"storage,omitempty"`
    SourceHypervisor               *MsgIdName `json:"sourceHypervisor,omitempty"`
    Vms[]                          MsgNameGUIDSet `json:"vms,omitempty"`
    OverrideReplicationOptions[]   MsgOverrideReplicationOptionsAmazonCreateSet `json:"overrideReplicationOptions,omitempty"`
    AdvancedOptions                *MsgReplicationGroupAdvOptionsAmazon `json:"advancedOptions,omitempty"`
    DestVendor                     *string `json:"destVendor,omitempty"`
}

type MsgStorageCopyCreateSet struct {
    IsDedupe        *bool `json:"isDedupe,omitempty"`
    StoragePool     *MsgIdName `json:"storagePool,omitempty"`
}

type MsgNameGUIDSet struct {
    GUID     *string `json:"GUID,omitempty"`
    Name     *string `json:"name,omitempty"`
}

type MsgOverrideReplicationOptionsAmazonCreateSet struct {
    VolumeType           *string `json:"volumeType,omitempty"`
    GuestCredentials     *MsgGuestCredentialsCreate `json:"guestCredentials,omitempty"`
    SourceVM             *MsgNameGUID `json:"sourceVM,omitempty"`
    InstanceName         *string `json:"instanceName,omitempty"`
    RegionName           *string `json:"regionName,omitempty"`
    InstanceType         *string `json:"instanceType,omitempty"`
    SecurityGroups[]     MsgSecurityGroupSet `json:"securityGroups,omitempty"`
    EncryptionKey        *string `json:"encryptionKey,omitempty"`
    AvailabilityZone     *string `json:"availabilityZone,omitempty"`
    Network              *MsgNetworkVPCSubnet `json:"network,omitempty"`
}

type MsgGuestCredentialsCreate struct {
    Password         *string `json:"password,omitempty"`
    ComputerName     *string `json:"computerName,omitempty"`
    UserName         *string `json:"userName,omitempty"`
}

type MsgNameGUID struct {
    GUID     *string `json:"GUID,omitempty"`
    Name     *string `json:"name,omitempty"`
}

type MsgNetworkVPCSubnet struct {
    SubnetId             *string `json:"subnetId,omitempty"`
    Vpc                  *string `json:"vpc,omitempty"`
    Name                 *string `json:"name,omitempty"`
    PrivateIPaddress     *string `json:"privateIPaddress,omitempty"`
}

type MsgCreateReplicationGroupAmazonResponse struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgModifyReplicationGroupRequest struct {
    NewName             *string `json:"newName,omitempty"`
    Enable              *bool `json:"enable,omitempty"`
    Disable             *bool `json:"disable,omitempty"`
    AdvancedOptions     *MsgReplicationGroupAdvancedOptions `json:"advancedOptions,omitempty"`
}

type MsgReplicationGroupAdvancedOptions struct {
    DelayBetweenPriorityMachines     *int `json:"delayBetweenPriorityMachines,omitempty"`
    ContinueOnFailure                *bool `json:"continueOnFailure,omitempty"`
    Script                           *MsgReplicationGroupScript `json:"script,omitempty"`
}

type MsgReplicationGroupScript struct {
    PreFailover      *MsgDROperationScript `json:"preFailover,omitempty"`
    PostFailover     *MsgDROperationScript `json:"postFailover,omitempty"`
    PreFailback      *MsgDROperationScript `json:"preFailback,omitempty"`
    PostFailback     *MsgDROperationScript `json:"postFailback,omitempty"`
}

type MsgDROperationScript struct {
    ScriptContent         *string `json:"scriptContent,omitempty"`
    Path                  *string `json:"path,omitempty"`
    GuestCredentials      *MsgguestCredentialInfo `json:"guestCredentials,omitempty"`
    ScriptCredentials     *MsgguestCredentialInfo `json:"scriptCredentials,omitempty"`
    OsType                *string `json:"osType,omitempty"`
    Guid                  *string `json:"guid,omitempty"`
    ScriptName            *string `json:"scriptName,omitempty"`
    Reset                 *bool `json:"reset,omitempty"`
    Type                  *string `json:"type,omitempty"`
}

type MsgguestCredentialInfo struct {
    Credentials          *MsgUserNamePassword `json:"credentials,omitempty"`
    SavedCredentials     *MsgIdName `json:"savedCredentials,omitempty"`
}

type MsgUserNamePassword struct {
    Password     *string `json:"password,omitempty"`
    Name         *string `json:"name,omitempty"`
}

type MsgModifyReplicationGroupResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsggetReplicationGroupDetailsAzureRequest struct {
    Summary                      *MsgReplicationGroupSummary `json:"summary,omitempty"`
    Rpo                          *MsgRpo `json:"rpo,omitempty"`
    Name                         *string `json:"name,omitempty"`
    Id                           *int `json:"id,omitempty"`
    Storage                      *MsgReplicationGroupStorageList `json:"storage,omitempty"`
    Vendor                       *string `json:"vendor,omitempty"`
    AdvancedOption               *MsgReplicationGroupAdvOptionsAzure `json:"advancedOption,omitempty"`
    ReplicationConfiguration[]   MsgReplicationConfigurationAzureSet `json:"replicationConfiguration,omitempty"`
}

type MsgReplicationGroupAdvOptionsAzure struct {
    DeployVmOnlyDuringfailover     *bool `json:"deployVmOnlyDuringfailover,omitempty"`
    UnconditionalOverwrite         *bool `json:"unconditionalOverwrite,omitempty"`
}

type MsgReplicationConfigurationAzureSet struct {
    DestinationVM                  *string `json:"destinationVM,omitempty"`
    ResourceGroup                  *string `json:"resourceGroup,omitempty"`
    TestFailoverVmSize             *string `json:"testFailoverVmSize,omitempty"`
    SourceVM                       *string `json:"sourceVM,omitempty"`
    StorageAccount                 *string `json:"storageAccount,omitempty"`
    ExtensionRestorePolicy         *string `json:"extensionRestorePolicy,omitempty"`
    SourceVMGuid                   *string `json:"sourceVMGuid,omitempty"`
    OverrideReplicationOptions     *MsgOverrideReplicationOptionsAzure `json:"overrideReplicationOptions,omitempty"`
    CreatePublicIP                 *bool `json:"createPublicIP,omitempty"`
    RestoreAsManagedVm             *bool `json:"restoreAsManagedVm,omitempty"`
    VmSize                         *string `json:"vmSize,omitempty"`
    DiskType                       *string `json:"diskType,omitempty"`
    Region                         *string `json:"region,omitempty"`
}

type MsgOverrideReplicationOptionsAzure struct {
    TestFailoverVirtualNetwork     *MsgAzureNetwork `json:"testFailoverVirtualNetwork,omitempty"`
    SecurityGroup                  *MsgSecurityGroup `json:"securityGroup,omitempty"`
    AvailabilityZone               *string `json:"availabilityZone,omitempty"`
    VirtualNetwork                 *MsgAzureNetwork `json:"virtualNetwork,omitempty"`
}

type MsgAzureNetwork struct {
    SubnetId                  *string `json:"subnetId,omitempty"`
    NetworkName               *string `json:"networkName,omitempty"`
    NetworkAddressDetails     *MsgAzureDestinationInfoNic `json:"networkAddressDetails,omitempty"`
    PublicIPaddressID         *string `json:"publicIPaddressID,omitempty"`
    NetworkId                 *string `json:"networkId,omitempty"`
    NetworkDisplayName        *string `json:"networkDisplayName,omitempty"`
    PrivateIPaddress          *string `json:"privateIPaddress,omitempty"`
    PublicIPAddress           *string `json:"publicIPAddress,omitempty"`
}

type MsgAzureDestinationInfoNic struct {
    SubnetId              *string `json:"subnetId,omitempty"`
    PublicIpAddress       *string `json:"publicIpAddress,omitempty"`
    PublicIpAddressId     *string `json:"publicIpAddressId,omitempty"`
    NetworkId             *string `json:"networkId,omitempty"`
    Id                    *string `json:"id,omitempty"`
    PrivateIpAddress      *string `json:"privateIpAddress,omitempty"`
}

type MsgSecurityGroup struct {
    Name     *string `json:"name,omitempty"`
    Id       *string `json:"id,omitempty"`
}

type MsgCreateReplicationGroupAzureRequest struct {
    RecoveryTarget                 *MsgIdName `json:"recoveryTarget,omitempty"`
    FrequencyInMinutes             *int `json:"frequencyInMinutes,omitempty"`
    Name                           *string `json:"name,omitempty"`
    Storage[]                      MsgStorageCopyCreateSet `json:"storage,omitempty"`
    SourceHypervisor               *MsgIdName `json:"sourceHypervisor,omitempty"`
    Vms[]                          MsgNameGUIDSet `json:"vms,omitempty"`
    OverrideReplicationOptions[]   MsgOverrideReplicationOptionsAzureCreateSet `json:"overrideReplicationOptions,omitempty"`
    AdvancedOptions                *MsgReplicationGroupAdvOptionsAzure `json:"advancedOptions,omitempty"`
    DestVendor                     *string `json:"destVendor,omitempty"`
}

type MsgOverrideReplicationOptionsAzureCreateSet struct {
    ResourceGroup          *string `json:"resourceGroup,omitempty"`
    SourceVM               *MsgNameGUID `json:"sourceVM,omitempty"`
    VmSizeId               *string `json:"vmSizeId,omitempty"`
    PublicIPaddress        *string `json:"publicIPaddress,omitempty"`
    DiskTypeId             *string `json:"diskTypeId,omitempty"`
    VmDisplayName          *string `json:"vmDisplayName,omitempty"`
    SecurityGroup          *MsgSecurityGroup `json:"securityGroup,omitempty"`
    StorageAccount         *string `json:"storageAccount,omitempty"`
    PrivateIPaddress       *string `json:"privateIPaddress,omitempty"`
    VirtualNetwork[]       MsgNetworkSubnetSet `json:"virtualNetwork,omitempty"`
    CreatePublicIP         *bool `json:"createPublicIP,omitempty"`
    PublicIPaddressID      *string `json:"publicIPaddressID,omitempty"`
    RestoreAsManagedVM     *bool `json:"restoreAsManagedVM,omitempty"`
    Region                 *string `json:"region,omitempty"`
}

type MsgNetworkSubnetSet struct {
    SubnetId     *string `json:"subnetId,omitempty"`
    Network      *string `json:"network,omitempty"`
}

type MsgCreateReplicationGroupAzureResponse struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgGetUserGroupDetailsResponse struct {
    ServiceType                               *string `json:"serviceType,omitempty"`
    RestrictedConsoleTypes[]                  MsgRestrictedConsoleTypesSet `json:"restrictedConsoleTypes,omitempty"`
    AssociatedLocalGroups[]                   MsgIdNameSet `json:"associatedLocalGroups,omitempty"`
    EnableTwoFactorAuthentication             *string `json:"enableTwoFactorAuthentication,omitempty"`
    LaptopAdmins                              *bool `json:"laptopAdmins,omitempty"`
    Description                               *string `json:"description,omitempty"`
    EnforceFSQuota                            *bool `json:"enforceFSQuota,omitempty"`
    EligibleToAllowMultipleCompanyMembers     *bool `json:"eligibleToAllowMultipleCompanyMembers,omitempty"`
    Enabled                                   *bool `json:"enabled,omitempty"`
    AssociatedEntities[]                      MsgAssocEntitySet `json:"associatedEntities,omitempty"`
    ShowAzureGuidOption                       *bool `json:"showAzureGuidOption,omitempty"`
    Company                                   *MsgIdName `json:"company,omitempty"`
    Id                                        *string `json:"id,omitempty"`
    Plan                                      *MsgIdName `json:"plan,omitempty"`
    Email                                     *string `json:"email,omitempty"`
    EnableLocalAuthentication                 *string `json:"enableLocalAuthentication,omitempty"`
    MultiCommcellUserGroupSyncType            *string `json:"multiCommcellUserGroupSyncType,omitempty"`
    GUID                                      *string `json:"GUID,omitempty"`
    AllowMultipleCompanyMembers               *bool `json:"allowMultipleCompanyMembers,omitempty"`
    GlobalConfigInfo                          *MsgGlobalConfigInfo `json:"globalConfigInfo,omitempty"`
    QuotaLimitInGB                            *int `json:"quotaLimitInGB,omitempty"`
    Users[]                                   MsgIdNameSet `json:"users,omitempty"`
    AzureGUID                                 *string `json:"azureGUID,omitempty"`
    Name                                      *string `json:"name,omitempty"`
    DoNotInheritRestrictConsoleTypes          *bool `json:"doNotInheritRestrictConsoleTypes,omitempty"`
    AssociatedExternalGroups[]                MsgIdNameSet `json:"associatedExternalGroups,omitempty"`
}

type MsgRestrictedConsoleTypesSet struct {
    ConsoleType     *string `json:"consoleType,omitempty"`
}

type MsgAssocEntitySet struct {
    Role               *MsgIdName `json:"role,omitempty"`
    Name               *string `json:"name,omitempty"`
    PermissionList     *MsgPermissionResp `json:"permissionList,omitempty"`
    Id                 *int `json:"id,omitempty"`
    Type               *string `json:"type,omitempty"`
}

type MsgPermissionResp struct {
    PermissionId       *int `json:"permissionId,omitempty"`
    Exclude            *bool `json:"exclude,omitempty"`
    Type               *string `json:"type,omitempty"`
    CategoryName       *string `json:"categoryName,omitempty"`
    CategoryId         *int `json:"categoryId,omitempty"`
    PermissionName     *string `json:"permissionName,omitempty"`
}

type MsgGlobalConfigInfo struct {
    ScopeFilterQuery        *string `json:"scopeFilterQuery,omitempty"`
    Companies[]             MsgGlobalConfigCompanyInfoSet `json:"companies,omitempty"`
    ApplyOnAllCommCells     *bool `json:"applyOnAllCommCells,omitempty"`
    Commcells[]             MsgGlobalConfigCommcellInfoSet `json:"commcells,omitempty"`
    Scope                   *string `json:"scope,omitempty"`
    IsMarkedForDeletion     *bool `json:"isMarkedForDeletion,omitempty"`
    Name                    *string `json:"name,omitempty"`
    ApplyOnAllCompanies     *bool `json:"applyOnAllCompanies,omitempty"`
    Id                      *string `json:"id,omitempty"`
    Status                  *string `json:"status,omitempty"`
}

type MsgDeleteUserGroupResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgModifyUserGroupRequest struct {
    EnableLocalAuthentication            *string `json:"enableLocalAuthentication,omitempty"`
    MultiCommcellUserGroupSyncType       *string `json:"multiCommcellUserGroupSyncType,omitempty"`
    EnableTwoFactorAuthentication        *string `json:"enableTwoFactorAuthentication,omitempty"`
    LaptopAdmins                         *bool `json:"laptopAdmins,omitempty"`
    AllowMultipleCompanyMembers          *bool `json:"allowMultipleCompanyMembers,omitempty"`
    EnforceFSQuota                       *bool `json:"enforceFSQuota,omitempty"`
    QuotaLimitInGB                       *int `json:"quotaLimitInGB,omitempty"`
    ExternalUserGroupsOperationType      *string `json:"externalUserGroupsOperationType,omitempty"`
    NewDescription                       *string `json:"newDescription,omitempty"`
    Enabled                              *bool `json:"enabled,omitempty"`
    Users[]                              MsgIdNameSet `json:"users,omitempty"`
    UserOperationType                    *string `json:"userOperationType,omitempty"`
    RestrictConsoleTypes                 *MsgRestrictConsoleTypes `json:"restrictConsoleTypes,omitempty"`
    NewName                              *string `json:"newName,omitempty"`
    AzureGUID                            *string `json:"azureGUID,omitempty"`
    DoNotInheritRestrictConsoleTypes     *bool `json:"doNotInheritRestrictConsoleTypes,omitempty"`
    ConsoleTypeOperationType             *string `json:"consoleTypeOperationType,omitempty"`
    PlanOperationType                    *string `json:"planOperationType,omitempty"`
    AssociatedExternalGroups[]           MsgIdNameSet `json:"associatedExternalGroups,omitempty"`
}

type MsgRestrictConsoleTypes struct {
    ConsoleType[]   string `json:"consoleType,omitempty"`
}

type MsgModifyUserGroupResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateUserGroupRequest struct {
    MultiCommcellUserGroupSyncType     *string `json:"multiCommcellUserGroupSyncType,omitempty"`
    Name                               *string `json:"name,omitempty"`
    GlobalConfigInfo                   *MsgCreateGlobalConfigInfo `json:"globalConfigInfo,omitempty"`
    Description                        *string `json:"description,omitempty"`
    EnforceFSQuota                     *bool `json:"enforceFSQuota,omitempty"`
    QuotaLimitInGB                     *int `json:"quotaLimitInGB,omitempty"`
}

type MsgCreateUserGroupResponse struct {
    GUID     *string `json:"GUID,omitempty"`
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgCreateWorkloadProtectionGroupAWSRequest struct {
    CloudConnection                *MsgIdName `json:"cloudConnection,omitempty"`
    Workloads[]                    MsgProtectionGroupWorkloadSet `json:"workloads,omitempty"`
    AllCloudAccounts               *bool `json:"allCloudAccounts,omitempty"`
    Type                           *string `json:"type,omitempty"`
    Content[]                      MsgRuleGroupContentSet `json:"content,omitempty"`
    ContentFilter[]                MsgRuleGroupContentSet `json:"contentFilter,omitempty"`
    CloudAccounts[]                MsgCloudAccountSet `json:"cloudAccounts,omitempty"`
    AwsAccountDiscoveryDetails     *MsgAWSOrganizationAccountDiscoveryDetails `json:"awsAccountDiscoveryDetails,omitempty"`
    Name                           *string `json:"name,omitempty"`
    DeleteActions                  *MsgWorkloadProtectionGroupDeleteSettings `json:"deleteActions,omitempty"`
    FilterWorkloads[]              MsgProtectionGroupWorkloadSet `json:"filterWorkloads,omitempty"`
    Plan                           *MsgIdName `json:"plan,omitempty"`
    BackupOnPostCreation           *bool `json:"backupOnPostCreation,omitempty"`
}

type MsgCreateWorkloadProtectionGroupAWSResponse struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgGetDiskStorageDetailsResponse struct {
    General                *MsgDiskStorageGeneralInfo `json:"general,omitempty"`
    Security[]             MsgSecurityAssocSet `json:"security,omitempty"`
    AssociatedPlanList[]   MsgIdNameSet `json:"associatedPlanList,omitempty"`
    Encryption             *MsgEncryption `json:"encryption,omitempty"`
    Name                   *string `json:"name,omitempty"`
    Id                     *int `json:"id,omitempty"`
    BackupLocations[]      MsgIdNameStatusSet `json:"backupLocations,omitempty"`
}

type MsgDiskStorageGeneralInfo struct {
    FreeSpace                *int `json:"freeSpace,omitempty"`
    SizeOnDisk               *int `json:"sizeOnDisk,omitempty"`
    DedupeSavingsPercent     *int `json:"dedupeSavingsPercent,omitempty"`
    Capacity                 *int `json:"capacity,omitempty"`
}

type MsgDeleteDiskStorageResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgModifyDiskStorageRequest struct {
    Security[]         MsgUpdateSecurityAssocSet `json:"security,omitempty"`
    NewName            *string `json:"newName,omitempty"`
    DataEncryption     *MsgEncryption `json:"dataEncryption,omitempty"`
}

type MsgModifyDiskStorageResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateDiskStorageRequest struct {
    Name                       *string `json:"name,omitempty"`
    EnableDeduplication        *bool `json:"enableDeduplication,omitempty"`
    DeduplicationDBStorage[]   MsgDedupePathSet `json:"deduplicationDBStorage,omitempty"`
    Storage[]                  MsgPathSet `json:"storage,omitempty"`
}

type MsgPathSet struct {
    MediaAgent                *MsgIdName `json:"mediaAgent,omitempty"`
    Credentials               *MsgUserNamePassword `json:"credentials,omitempty"`
    BackupLocation            *string `json:"backupLocation,omitempty"`
    SavedCredentials          *MsgIdName `json:"savedCredentials,omitempty"`
    SharedBackupLocations[]   MsgSharedBackupLocationSet `json:"sharedBackupLocations,omitempty"`
}

type MsgSharedBackupLocationSet struct {
    SavedCredentials     *MsgIdName `json:"savedCredentials,omitempty"`
    SharedPath           *MsgSharedPath `json:"sharedPath,omitempty"`
    MountPathId          *int `json:"mountPathId,omitempty"`
}

type MsgSharedPath struct {
    OsType              *string `json:"osType,omitempty"`
    SharedMountPath     *string `json:"sharedMountPath,omitempty"`
}

type MsgCreateDiskStorageResponse struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgCreateDCPlanRequest struct {
    Schedule            *MsgDCPlanJobSchedule `json:"schedule,omitempty"`
    ContentIndexing     *MsgDCPlanCIpolicy `json:"contentIndexing,omitempty"`
    ThreatIndicator     *MsgThreatIndicatorPolicy `json:"threatIndicator,omitempty"`
    Application         *string `json:"application,omitempty"`
    IndexServer         *MsgIdName `json:"indexServer,omitempty"`
    ThreatAnalysis      *bool `json:"threatAnalysis,omitempty"`
    Name                *string `json:"name,omitempty"`
    EntityDetection     *MsgDCPlanEEPolicy `json:"entityDetection,omitempty"`
    ContentAnalyzer[]   MsgIdNameSet `json:"contentAnalyzer,omitempty"`
}

type MsgDCPlanJobSchedule struct {
    PolicyId       *int `json:"policyId,omitempty"`
    Name           *string `json:"name,omitempty"`
    Pattern        *MsgContentIndexingFrequencyPattern `json:"pattern,omitempty"`
    ScheduleId     *int `json:"scheduleId,omitempty"`
}

type MsgContentIndexingFrequencyPattern struct {
    WeeklyDays[]              string `json:"weeklyDays,omitempty"`
    MonthOfYear               *string `json:"monthOfYear,omitempty"`
    DayOfWeek                 *string `json:"dayOfWeek,omitempty"`
    DayOfMonth                *int `json:"dayOfMonth,omitempty"`
    ScheduleFrequencyType     *string `json:"scheduleFrequencyType,omitempty"`
    WeekOfMonth               *string `json:"weekOfMonth,omitempty"`
    StartTime                 *int `json:"startTime,omitempty"`
    Frequency                 *int `json:"frequency,omitempty"`
    TimeZone                  *MsgIdName `json:"timeZone,omitempty"`
    StartDate                 *int `json:"startDate,omitempty"`
    Exceptions[]              MsgScheduleRunExceptionSet `json:"exceptions,omitempty"`
}

type MsgScheduleRunExceptionSet struct {
    OnWeekOfTheMonth[]   string `json:"onWeekOfTheMonth,omitempty"`
    OnDates[]            int `json:"onDates,omitempty"`
    OnDayOfTheWeek[]     string `json:"onDayOfTheWeek,omitempty"`
}

type MsgDCPlanCIpolicy struct {
    FileFilters              *MsgDCPlanCIFileFilters `json:"fileFilters,omitempty"`
    CopyPrecedence           *int `json:"copyPrecedence,omitempty"`
    SearchType               *string `json:"searchType,omitempty"`
    ContentLanguage          *string `json:"contentLanguage,omitempty"`
    ExactSearch              *bool `json:"exactSearch,omitempty"`
    BackupCopy[]             MsgDCBackupCopySet `json:"backupCopy,omitempty"`
    ExtractTextFromImage     *bool `json:"extractTextFromImage,omitempty"`
}

type MsgDCPlanCIFileFilters struct {
    IncludeDocTypes     *string `json:"includeDocTypes,omitempty"`
    ExcludePaths[]      string `json:"excludePaths,omitempty"`
    MinDocSize          *int `json:"minDocSize,omitempty"`
    MaxDocSize          *int `json:"maxDocSize,omitempty"`
}

type MsgDCBackupCopySet struct {
    CopyId            *int `json:"copyId,omitempty"`
    StoragePoolId     *int `json:"storagePoolId,omitempty"`
}

type MsgThreatIndicatorPolicy struct {
    ThreatDetection            *MsgThreatDetectionPolicy `json:"threatDetection,omitempty"`
    ThreatNexus                *MsgThreatNexusPolicy `json:"threatNexus,omitempty"`
    ThreatScan                 *MsgThreatScanPolicy `json:"threatScan,omitempty"`
    AccessNodesInfo            *MsgAccessNodesInfo `json:"accessNodesInfo,omitempty"`
    CorrelationPolicyRules     *MsgCorrelationPolicyRule `json:"correlationPolicyRules,omitempty"`
    EnableSmartScanning        *bool `json:"enableSmartScanning,omitempty"`
}

type MsgThreatDetectionPolicy struct {
    BackupSize        *bool `json:"backupSize,omitempty"`
    CanaryFile        *bool `json:"canaryFile,omitempty"`
    FileExtension     *bool `json:"fileExtension,omitempty"`
    FileActivity      *bool `json:"fileActivity,omitempty"`
    FileType          *bool `json:"fileType,omitempty"`
}

type MsgThreatNexusPolicy struct {
    NetworkAndDataSecurity     *MsgNetworkAndDataSecurity `json:"networkAndDataSecurity,omitempty"`
    Soar                       *MsgSOAR `json:"soar,omitempty"`
    Cspm_dspm                  *MsgCSPM_DSPM `json:"cspm_dspm,omitempty"`
}

type MsgNetworkAndDataSecurity struct {
    Netskope        *bool `json:"netskope,omitempty"`
    Darktrace       *bool `json:"darktrace,omitempty"`
    Crowdstrike     *bool `json:"crowdstrike,omitempty"`
}

type MsgSOAR struct {
    PaloAlto_XSOAR     *bool `json:"paloAlto_XSOAR,omitempty"`
    MsSentinel         *bool `json:"msSentinel,omitempty"`
    Splunk             *bool `json:"splunk,omitempty"`
}

type MsgCSPM_DSPM struct {
    Acante     *bool `json:"acante,omitempty"`
    Dasera     *bool `json:"dasera,omitempty"`
}

type MsgThreatScanPolicy struct {
    YaraRules[]              MsgIdNameSet `json:"yaraRules,omitempty"`
    YaraRule                 *bool `json:"yaraRule,omitempty"`
    IocRules[]               MsgIdNameSet `json:"iocRules,omitempty"`
    FileDataAnalysis         *bool `json:"fileDataAnalysis,omitempty"`
    ThreatAnalysis           *bool `json:"threatAnalysis,omitempty"`
    UseCommvaultHashFeed     *bool `json:"useCommvaultHashFeed,omitempty"`
    UseCustomHashFeed        *bool `json:"useCustomHashFeed,omitempty"`
}

type MsgAccessNodesInfo struct {
    AccessNodesGroup     *MsgIdName `json:"accessNodesGroup,omitempty"`
    AccessNodes[]        MsgIdNameSet `json:"accessNodes,omitempty"`
}

type MsgCorrelationPolicyRule struct {
    ThreatDetection     *MsgThreatDetectionCorrelationRule `json:"threatDetection,omitempty"`
    ThreatNexus         *MsgThreatNexusCorrelationRule `json:"threatNexus,omitempty"`
    ThreatScan          *MsgThreatScanCorrelationRule `json:"threatScan,omitempty"`
}

type MsgThreatDetectionCorrelationRule struct {
    UseLastJobStatus     *bool `json:"useLastJobStatus,omitempty"`
    MinDays              *int `json:"minDays,omitempty"`
}

type MsgThreatNexusCorrelationRule struct {
    EnableThreatNexus     *bool `json:"enableThreatNexus,omitempty"`
    MinDays               *int `json:"minDays,omitempty"`
}

type MsgThreatScanCorrelationRule struct {
    MaxDays              *int `json:"maxDays,omitempty"`
    UseLastJobStatus     *bool `json:"useLastJobStatus,omitempty"`
    MinDays              *int `json:"minDays,omitempty"`
}

type MsgDCPlanEEPolicy struct {
    Entities[]          MsgIdNameSet `json:"entities,omitempty"`
    Classifiers[]       MsgIdNameSet `json:"classifiers,omitempty"`
    CopyPrecendence     *int `json:"copyPrecendence,omitempty"`
}

type MsgGetBlackoutWindowDetailsResponse struct {
    DoNotSubmitJob       *bool `json:"doNotSubmitJob,omitempty"`
    AllDays[]            MsgDaysAndTimesSet `json:"allDays,omitempty"`
    BetweenDates         *MsgStartEnd `json:"betweenDates,omitempty"`
    Weeks[]              string `json:"weeks,omitempty"`
    Name                 *string `json:"name,omitempty"`
    Company              *MsgIdName `json:"company,omitempty"`
    Id                   *int `json:"id,omitempty"`
    BackupOperations[]   string `json:"backupOperations,omitempty"`
}

type MsgDaysAndTimesSet struct {
    Days[]   string `json:"days,omitempty"`
    Time     *MsgStartEnd `json:"time,omitempty"`
}

type MsgStartEnd struct {
    Start     *int64 `json:"start,omitempty"`
    End       *int64 `json:"end,omitempty"`
}

type MsgModifyBlackoutWindowRequest struct {
    DoNotSubmitJob       *bool `json:"doNotSubmitJob,omitempty"`
    AllDays[]            MsgDaysAndTimesSet `json:"allDays,omitempty"`
    BetweenDates         *MsgStartEnd `json:"betweenDates,omitempty"`
    NewName              *string `json:"newName,omitempty"`
    Weeks[]              string `json:"weeks,omitempty"`
    Company              *MsgIdName `json:"company,omitempty"`
    BackupOperations[]   string `json:"backupOperations,omitempty"`
}

type MsgModifyBlackoutWindowResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateBlackoutWindowRequest struct {
    DoNotSubmitJob       *bool `json:"doNotSubmitJob,omitempty"`
    AllDays[]            MsgDaysAndTimesSet `json:"allDays,omitempty"`
    BetweenDates         *MsgStartEnd `json:"betweenDates,omitempty"`
    Weeks[]              string `json:"weeks,omitempty"`
    Name                 *string `json:"name,omitempty"`
    Company              *MsgIdName `json:"company,omitempty"`
    BackupOperations[]   string `json:"backupOperations,omitempty"`
}

type MsgCreateBlackoutWindowResponse struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgDeleteBlackoutWindowResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateBackupLocationRequest struct {
    MediaAgent                *MsgIdName `json:"mediaAgent,omitempty"`
    Credentials               *MsgUserNamePassword `json:"credentials,omitempty"`
    BackupLocation            *string `json:"backupLocation,omitempty"`
    SavedCredentials          *MsgIdName `json:"savedCredentials,omitempty"`
    SharedBackupLocations[]   MsgSharedBackupLocationSet `json:"sharedBackupLocations,omitempty"`
}

type MsgCreateBackupLocationResponse struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgGetBackupLocationDetailsResponse struct {
    MediaAgent           *MsgIdName `json:"mediaAgent,omitempty"`
    DiskAccessPaths[]    MsgAccessPathDetailsSet `json:"diskAccessPaths,omitempty"`
    Access               *string `json:"access,omitempty"`
    Configuration        *MsgDiskStorageConfiguration `json:"configuration,omitempty"`
    FreeSpace            *int `json:"freeSpace,omitempty"`
    Credentials          *MsgCredentialUserName `json:"credentials,omitempty"`
    BackupLocation       *string `json:"backupLocation,omitempty"`
    TotalCapacity        *int `json:"totalCapacity,omitempty"`
    Name                 *string `json:"name,omitempty"`
    SavedCredentials     *MsgIdName `json:"savedCredentials,omitempty"`
    Id                   *int `json:"id,omitempty"`
    Enabled              *bool `json:"enabled,omitempty"`
}

type MsgAccessPathDetailsSet struct {
    Path           *string `json:"path,omitempty"`
    Accessible     *bool `json:"accessible,omitempty"`
    MediaAgent     *MsgIdName `json:"mediaAgent,omitempty"`
    Access         *string `json:"access,omitempty"`
    Id             *int `json:"id,omitempty"`
    UserName       *string `json:"userName,omitempty"`
}

type MsgDiskStorageConfiguration struct {
    EnableBackupLocation                      *bool `json:"enableBackupLocation,omitempty"`
    DisableBackupLocationforFutureBackups     *bool `json:"disableBackupLocationforFutureBackups,omitempty"`
    PrepareForRetirement                      *bool `json:"prepareForRetirement,omitempty"`
}

type MsgCredentialUserName struct {
    Name     *string `json:"name,omitempty"`
}

type MsgDeleteBackupLocationResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgModifyBackupLocationRequest struct {
    MediaAgent                *MsgIdName `json:"mediaAgent,omitempty"`
    Access                    *string `json:"access,omitempty"`
    Credentials               *MsgUserNamePassword `json:"credentials,omitempty"`
    Configuration             *MsgDiskStorageConfiguration `json:"configuration,omitempty"`
    BackupLocation            *string `json:"backupLocation,omitempty"`
    SavedCredentials          *MsgIdName `json:"savedCredentials,omitempty"`
    SharedBackupLocations[]   MsgSharedBackupLocationSet `json:"sharedBackupLocations,omitempty"`
    Enabled                   *bool `json:"enabled,omitempty"`
}

type MsgModifyBackupLocationResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgGetCredentialDetailsAzureRequest struct {
    VendorType      *string `json:"vendorType,omitempty"`
    AccountType     *string `json:"accountType,omitempty"`
    Name            *string `json:"name,omitempty"`
    AccessKeyId     *string `json:"accessKeyId,omitempty"`
    AccountName     *string `json:"accountName,omitempty"`
    AuthType        *string `json:"authType,omitempty"`
    Description     *string `json:"description,omitempty"`
}

type MsgUpdateCredentialAzureRequest struct {
    AccessKeyId     *string `json:"accessKeyId,omitempty"`
    NewName         *string `json:"newName,omitempty"`
    AccountName     *string `json:"accountName,omitempty"`
    Description     *string `json:"description,omitempty"`
}

type MsgUpdateCredentialAzureResponse struct {
}

type MsgCreateCredentialAzureRequest struct {
    VendorType      *string `json:"vendorType,omitempty"`
    AccountType     *string `json:"accountType,omitempty"`
    Name            *string `json:"name,omitempty"`
    AccessKeyId     *string `json:"accessKeyId,omitempty"`
    AccountName     *string `json:"accountName,omitempty"`
    AuthType        *string `json:"authType,omitempty"`
    Description     *string `json:"description,omitempty"`
}

type MsgCreateCredentialAzureResponse struct {
    Id       *int `json:"id,omitempty"`
    Type     *string `json:"type,omitempty"`
}

type MsgDeleteCredentialResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgGetCredentialDetailsAWSRequest struct {
    VendorType          *string `json:"vendorType,omitempty"`
    AccountType         *string `json:"accountType,omitempty"`
    Name                *string `json:"name,omitempty"`
    AccessKeyId         *string `json:"accessKeyId,omitempty"`
    SecretAccessKey     *string `json:"secretAccessKey,omitempty"`
    AuthType            *string `json:"authType,omitempty"`
    Description         *string `json:"description,omitempty"`
}

type MsgUpdateCredentialAWSRequest struct {
    AccessKeyId         *string `json:"accessKeyId,omitempty"`
    SecretAccessKey     *string `json:"secretAccessKey,omitempty"`
    NewName             *string `json:"newName,omitempty"`
    Description         *string `json:"description,omitempty"`
}

type MsgUpdateCredentialAWSResponse struct {
}

type MsgCreateCredentialAWSRequest struct {
    VendorType          *string `json:"vendorType,omitempty"`
    AccountType         *string `json:"accountType,omitempty"`
    Name                *string `json:"name,omitempty"`
    AccessKeyId         *string `json:"accessKeyId,omitempty"`
    SecretAccessKey     *string `json:"secretAccessKey,omitempty"`
    AuthType            *string `json:"authType,omitempty"`
    Description         *string `json:"description,omitempty"`
}

type MsgCreateCredentialAWSResponse struct {
    Id       *int `json:"id,omitempty"`
    Type     *string `json:"type,omitempty"`
}

type MsgGetCredentialDetailsAWSWithRoleArnRequest struct {
    VendorType      *string `json:"vendorType,omitempty"`
    AccountType     *string `json:"accountType,omitempty"`
    Name            *string `json:"name,omitempty"`
    Password        *string `json:"password,omitempty"`
    RoleArn         *string `json:"roleArn,omitempty"`
    AuthType        *string `json:"authType,omitempty"`
    Description     *string `json:"description,omitempty"`
}

type MsgUpdateCredentialAWSWithRoleArnRequest struct {
    Password        *string `json:"password,omitempty"`
    NewName         *string `json:"newName,omitempty"`
    RoleArn         *string `json:"roleArn,omitempty"`
    Description     *string `json:"description,omitempty"`
}

type MsgUpdateCredentialAWSWithRoleArnResponse struct {
}

type MsgCreateCredentialAWSWithRoleArnRequest struct {
    VendorType      *string `json:"vendorType,omitempty"`
    AccountType     *string `json:"accountType,omitempty"`
    Name            *string `json:"name,omitempty"`
    Password        *string `json:"password,omitempty"`
    RoleArn         *string `json:"roleArn,omitempty"`
    AuthType        *string `json:"authType,omitempty"`
    Description     *string `json:"description,omitempty"`
}

type MsgCreateCredentialAWSWithRoleArnResponse struct {
    Id       *int `json:"id,omitempty"`
    Type     *string `json:"type,omitempty"`
}

type MsgGetCredentialDetailsAzureWithTenantIdRequest struct {
    VendorType            *string `json:"vendorType,omitempty"`
    AccountType           *string `json:"accountType,omitempty"`
    Name                  *string `json:"name,omitempty"`
    Environment           *string `json:"environment,omitempty"`
    Endpoints             *MsgAzureEndpoints `json:"endpoints,omitempty"`
    TenantId              *string `json:"tenantId,omitempty"`
    AuthType              *string `json:"authType,omitempty"`
    ApplicationId         *string `json:"applicationId,omitempty"`
    ApplicationSecret     *string `json:"applicationSecret,omitempty"`
    Description           *string `json:"description,omitempty"`
}

type MsgAzureEndpoints struct {
    StorageEndpoint             *string `json:"storageEndpoint,omitempty"`
    ActiveDirectoryEndpoint     *string `json:"activeDirectoryEndpoint,omitempty"`
    ResourceManagerEndpoint     *string `json:"resourceManagerEndpoint,omitempty"`
}

type MsgUpdateCredentialAzureWithTenantIdRequest struct {
    Environment              *string `json:"environment,omitempty"`
    Endpoints                *MsgAzureEndpoints `json:"endpoints,omitempty"`
    NewName                  *string `json:"newName,omitempty"`
    NewApplicationSecret     *string `json:"newApplicationSecret,omitempty"`
    TenantId                 *string `json:"tenantId,omitempty"`
    Description              *string `json:"description,omitempty"`
    AuthType                 *string `json:"authType,omitempty"`
    ApplicationId            *string `json:"applicationId,omitempty"`
}

type MsgUpdateCredentialAzureWithTenantIdResponse struct {
}

type MsgCreateCredentialAzureWithTenantIdRequest struct {
    VendorType            *string `json:"vendorType,omitempty"`
    AccountType           *string `json:"accountType,omitempty"`
    Name                  *string `json:"name,omitempty"`
    Environment           *string `json:"environment,omitempty"`
    Endpoints             *MsgAzureEndpoints `json:"endpoints,omitempty"`
    TenantId              *string `json:"tenantId,omitempty"`
    AuthType              *string `json:"authType,omitempty"`
    ApplicationId         *string `json:"applicationId,omitempty"`
    ApplicationSecret     *string `json:"applicationSecret,omitempty"`
    Description           *string `json:"description,omitempty"`
}

type MsgCreateCredentialAzureWithTenantIdResponse struct {
    Id       *int `json:"id,omitempty"`
    Type     *string `json:"type,omitempty"`
}

type MsgGetPlanByIdResponse struct {
    Settings                  *MsgServerPlanSettings `json:"settings,omitempty"`
    BackupContent             *MsgPlanContent `json:"backupContent,omitempty"`
    DatabaseOptions           *MsgServerPlanDatabaseOptionsInfo `json:"databaseOptions,omitempty"`
    AllowPlanOverride         *bool `json:"allowPlanOverride,omitempty"`
    GlobalConfigInfo          *MsgGlobalConfigInfo `json:"globalConfigInfo,omitempty"`
    Workload                  *MsgPlanWorkloads `json:"workload,omitempty"`
    BackupDestinationIds[]    int `json:"backupDestinationIds,omitempty"`
    PlanTier                  *string `json:"planTier,omitempty"`
    InheritSettings           *MsgServerPlanInheritSettings `json:"inheritSettings,omitempty"`
    Rpo                       *MsgServerPlanRPO `json:"rpo,omitempty"`
    AssociatedEntities[]      MsgIdNameCountSet `json:"associatedEntities,omitempty"`
    ParentInheritSettings     *MsgServerPlanInheritSettings `json:"parentInheritSettings,omitempty"`
    BackupDestinations[]      MsgPlanBackupDestinationSet `json:"backupDestinations,omitempty"`
    Permissions[]             MsgIdNameSet `json:"permissions,omitempty"`
    OverrideRestrictions      *MsgPlanOverrideSettings `json:"overrideRestrictions,omitempty"`
    SnapshotOptions           *MsgPlanSnapshotOptions `json:"snapshotOptions,omitempty"`
    AdditionalProperties      *MsgPlanAdditionalProperties `json:"additionalProperties,omitempty"`
    Plan                      *MsgIdName `json:"plan,omitempty"`
    RegionsConfigured         *bool `json:"regionsConfigured,omitempty"`
}

type MsgServerPlanSettings struct {
    EnableAdvancedView            *bool `json:"enableAdvancedView,omitempty"`
    DeviceStreams                 *int `json:"deviceStreams,omitempty"`
    UseForCloudNative             *bool `json:"useForCloudNative,omitempty"`
    FileSearch                    *MsgPlanFileSearch `json:"fileSearch,omitempty"`
    UpgradedFromStoragePolicy     *bool `json:"upgradedFromStoragePolicy,omitempty"`
}

type MsgPlanFileSearch struct {
    Enabled           *bool `json:"enabled,omitempty"`
    StatusMessage     *string `json:"statusMessage,omitempty"`
    Status            *string `json:"status,omitempty"`
}

type MsgPlanContent struct {
    WindowsIncludedPaths[]                  string `json:"windowsIncludedPaths,omitempty"`
    UnixIncludedPaths[]                     string `json:"unixIncludedPaths,omitempty"`
    MacExcludedPaths[]                      string `json:"macExcludedPaths,omitempty"`
    MacFilterToExcludePaths[]               string `json:"macFilterToExcludePaths,omitempty"`
    MacIncludedPaths[]                      string `json:"macIncludedPaths,omitempty"`
    UnixExcludedPaths[]                     string `json:"unixExcludedPaths,omitempty"`
    UnixNumberOfDataReaders                 *MsgPlanContentDataReaders `json:"unixNumberOfDataReaders,omitempty"`
    BackupSystemState                       *bool `json:"backupSystemState,omitempty"`
    BackupSystemStateOnlyWithFullBackup     *bool `json:"backupSystemStateOnlyWithFullBackup,omitempty"`
    WindowsExcludedPaths[]                  string `json:"windowsExcludedPaths,omitempty"`
    UseVSSForSystemState                    *bool `json:"useVSSForSystemState,omitempty"`
    WindowsNumberOfDataReaders              *MsgPlanContentDataReaders `json:"windowsNumberOfDataReaders,omitempty"`
    MacNumberOfDataReaders                  *MsgPlanContentDataReaders `json:"macNumberOfDataReaders,omitempty"`
    WindowsFilterToExcludePaths[]           string `json:"windowsFilterToExcludePaths,omitempty"`
    UnixFilterToExcludePaths[]              string `json:"unixFilterToExcludePaths,omitempty"`
    ForceUpdateProperties                   *bool `json:"forceUpdateProperties,omitempty"`
}

type MsgPlanContentDataReaders struct {
    Count          *int `json:"count,omitempty"`
    UseOptimal     *bool `json:"useOptimal,omitempty"`
}

type MsgServerPlanDatabaseOptionsInfo struct {
    LogBackupRPOMins              *int `json:"logBackupRPOMins,omitempty"`
    RunFullBackupEvery            *int `json:"runFullBackupEvery,omitempty"`
    CommitFrequencyInHours        *int `json:"commitFrequencyInHours,omitempty"`
    UseDiskCacheForLogBackups     *bool `json:"useDiskCacheForLogBackups,omitempty"`
}

type MsgPlanWorkloads struct {
    WorkloadTypes[]        MsgIdNameSet `json:"workloadTypes,omitempty"`
    WorkloadGroupTypes[]   string `json:"workloadGroupTypes,omitempty"`
    Solutions[]            MsgIdNameSet `json:"solutions,omitempty"`
}

type MsgServerPlanInheritSettings struct {
    RPO               *MsgPlanOverridenOptions `json:"RPO,omitempty"`
    BackupContent     *MsgPlanOverridenOptions `json:"backupContent,omitempty"`
    BasePlan          *MsgIdName `json:"basePlan,omitempty"`
    StoragePool       *MsgPlanOverridenOptions `json:"storagePool,omitempty"`
}

type MsgPlanOverridenOptions struct {
    OverrideBase     *string `json:"overrideBase,omitempty"`
    Overridden       *bool `json:"overridden,omitempty"`
}

type MsgServerPlanRPO struct {
    DoNotSubmitJobForFullBackupWindow     *bool `json:"doNotSubmitJobForFullBackupWindow,omitempty"`
    FullBackupWindow[]                    MsgDayAndTimeSet `json:"fullBackupWindow,omitempty"`
    SLA                                   *MsgSLAOptions `json:"SLA,omitempty"`
    BackupFrequency                       *MsgPlanSchedules `json:"backupFrequency,omitempty"`
    BackupWindow[]                        MsgDayAndTimeSet `json:"backupWindow,omitempty"`
    DoNotSubmitJobForBackupWindow         *bool `json:"doNotSubmitJobForBackupWindow,omitempty"`
}

type MsgDayAndTimeSet struct {
    DayOfWeek[]   string `json:"dayOfWeek,omitempty"`
    StartTime     *int64 `json:"startTime,omitempty"`
    EndTime       *int64 `json:"endTime,omitempty"`
}

type MsgSLAOptions struct {
    ExclusionReason         *string `json:"exclusionReason,omitempty"`
    InheritedSLAPeriod      *int `json:"inheritedSLAPeriod,omitempty"`
    UseSystemDefaultSLA     *bool `json:"useSystemDefaultSLA,omitempty"`
    EnableAfterDelay        *int `json:"enableAfterDelay,omitempty"`
    LogSLAMinutes           *int `json:"logSLAMinutes,omitempty"`
    InheritedFrom           *string `json:"inheritedFrom,omitempty"`
    ExcludeFromSLA          *bool `json:"excludeFromSLA,omitempty"`
    SLAPeriod               *int `json:"SLAPeriod,omitempty"`
}

type MsgPlanSchedules struct {
    Schedules[]       MsgPlanScheduleSet `json:"schedules,omitempty"`
    OperationType     *string `json:"operationType,omitempty"`
}

type MsgPlanScheduleSet struct {
    ScheduleName                      *string `json:"scheduleName,omitempty"`
    TaskOperationType                 *string `json:"taskOperationType,omitempty"`
    ScheduleOption                    *MsgScheduleOption `json:"scheduleOption,omitempty"`
    IsRetentionBasedSyntheticFull     *bool `json:"isRetentionBasedSyntheticFull,omitempty"`
    VmOperationType                   *string `json:"vmOperationType,omitempty"`
    ForDatabasesOnly                  *bool `json:"forDatabasesOnly,omitempty"`
    SchedulePattern                   *MsgSchedulePattern `json:"schedulePattern,omitempty"`
    BackupType                        *string `json:"backupType,omitempty"`
    IsAuxCopySchedule                 *bool `json:"isAuxCopySchedule,omitempty"`
    AdditionalInfo                    *string `json:"additionalInfo,omitempty"`
}

type MsgScheduleOption struct {
    DaysBetweenAutoConvert         *int `json:"daysBetweenAutoConvert,omitempty"`
    LogsDiskUtilizationPercent     *int `json:"logsDiskUtilizationPercent,omitempty"`
    MinBackupIntervalInMins        *int `json:"minBackupIntervalInMins,omitempty"`
    LogFilesThreshold              *int `json:"logFilesThreshold,omitempty"`
    DeleteLogsByAppLvlConfig       *bool `json:"deleteLogsByAppLvlConfig,omitempty"`
    CommitFrequencyInHours         *int `json:"commitFrequencyInHours,omitempty"`
    JobRunningTimeInMins           *int `json:"jobRunningTimeInMins,omitempty"`
    RetentionOption                *MsgRetentionOption `json:"retentionOption,omitempty"`
    AutoConvertBackupType          *bool `json:"autoConvertBackupType,omitempty"`
    O365ItemSelectionOption        *string `json:"o365ItemSelectionOption,omitempty"`
    UseDiskCacheForLogBackups      *bool `json:"useDiskCacheForLogBackups,omitempty"`
}

type MsgRetentionOption struct {
    RetentionType              *string `json:"retentionType,omitempty"`
    RetentionPeriodDays        *int `json:"retentionPeriodDays,omitempty"`
    ApplyRetentionOn           *string `json:"applyRetentionOn,omitempty"`
    RetentionStorageCopies[]   MsgRetentionStorageCopiesSet `json:"retentionStorageCopies,omitempty"`
}

type MsgRetentionStorageCopiesSet struct {
    CopyId              *int `json:"copyId,omitempty"`
    StoragePolicyId     *int `json:"storagePolicyId,omitempty"`
}

type MsgSchedulePattern struct {
    EndDate                       *int `json:"endDate,omitempty"`
    MaxBackupIntervalInMins       *int `json:"maxBackupIntervalInMins,omitempty"`
    Timezone                      *MsgIdName `json:"timezone,omitempty"`
    WeekOfMonth                   *string `json:"weekOfMonth,omitempty"`
    DaysBetweenSyntheticFulls     *int `json:"daysBetweenSyntheticFulls,omitempty"`
    Exceptions[]                  MsgScheduleRunExceptionSet `json:"exceptions,omitempty"`
    Frequency                     *int `json:"frequency,omitempty"`
    WeeklyDays[]                  string `json:"weeklyDays,omitempty"`
    RepeatUntilTime               *int `json:"repeatUntilTime,omitempty"`
    CalendarName                  *string `json:"calendarName,omitempty"`
    MonthOfYear                   *string `json:"monthOfYear,omitempty"`
    DayOfWeek                     *string `json:"dayOfWeek,omitempty"`
    CalendarId                    *int `json:"calendarId,omitempty"`
    DayOfMonth                    *int `json:"dayOfMonth,omitempty"`
    ScheduleFrequencyType         *string `json:"scheduleFrequencyType,omitempty"`
    JobStaggerDurationInMins      *int `json:"jobStaggerDurationInMins,omitempty"`
    StartTime                     *int `json:"startTime,omitempty"`
    NoOfTimes                     *int `json:"noOfTimes,omitempty"`
    RepeatIntervalInMinutes       *int `json:"repeatIntervalInMinutes,omitempty"`
    StartDate                     *int `json:"startDate,omitempty"`
}

type MsgIdNameCountSet struct {
    Name      *string `json:"name,omitempty"`
    Count     *int `json:"count,omitempty"`
    Id        *int `json:"id,omitempty"`
}

type MsgPlanBackupDestinationSet struct {
    IsMirrorCopy                        *bool `json:"isMirrorCopy,omitempty"`
    IsImmutableSnapCopy                 *bool `json:"isImmutableSnapCopy,omitempty"`
    RetentionPeriodDays                 *int `json:"retentionPeriodDays,omitempty"`
    BackupsToCopy                       *string `json:"backupsToCopy,omitempty"`
    RetentionRuleType                   *string `json:"retentionRuleType,omitempty"`
    IsCopyInMaintenanceMode             *bool `json:"isCopyInMaintenanceMode,omitempty"`
    SourceCopy                          *MsgIdName `json:"sourceCopy,omitempty"`
    IsSourceBackupCopy                  *bool `json:"isSourceBackupCopy,omitempty"`
    BackupStartTime                     *int `json:"backupStartTime,omitempty"`
    OverrideRetentionSettings           *bool `json:"overrideRetentionSettings,omitempty"`
    ComplianceLock                      *bool `json:"complianceLock,omitempty"`
    NetAppCloudTarget                   *bool `json:"netAppCloudTarget,omitempty"`
    PlanBackupDestination               *MsgIdName `json:"planBackupDestination,omitempty"`
    CopyType                            *string `json:"copyType,omitempty"`
    StoragePool                         *MsgStoragePool `json:"storagePool,omitempty"`
    IsCopyPromotionRequestSubmitted     *bool `json:"isCopyPromotionRequestSubmitted,omitempty"`
    IsAirgapCopy                        *bool `json:"isAirgapCopy,omitempty"`
    IndelibleComplianceLock             *bool `json:"indelibleComplianceLock,omitempty"`
    CopyPrecedence                      *int `json:"copyPrecedence,omitempty"`
    IsConfiguredForReplication          *bool `json:"isConfiguredForReplication,omitempty"`
    CopyTypeName                        *string `json:"copyTypeName,omitempty"`
    ExtendedRetentionRules              *MsgExtendedRetentionRules `json:"extendedRetentionRules,omitempty"`
    SnapRecoveryPoints                  *int `json:"snapRecoveryPoints,omitempty"`
    FullBackupTypesToCopy               *string `json:"fullBackupTypesToCopy,omitempty"`
    UseExtendedRetentionRules           *bool `json:"useExtendedRetentionRules,omitempty"`
    StoragePoolTypeForCopy              *string `json:"storagePoolTypeForCopy,omitempty"`
    IsDefault                           *bool `json:"isDefault,omitempty"`
    Mappings[]                          MsgSnapshotCopyMappingSet `json:"mappings,omitempty"`
    IsSnapCopy                          *bool `json:"isSnapCopy,omitempty"`
    IsSourceCatalog                     *bool `json:"isSourceCatalog,omitempty"`
    StorageType                         *string `json:"storageType,omitempty"`
    EnableDataAging                     *bool `json:"enableDataAging,omitempty"`
    Region                              *MsgIdName `json:"region,omitempty"`
    StorageTemplateTags[]               MsgIdNameValueSet `json:"storageTemplateTags,omitempty"`
    DataRetentionLockDays               *int `json:"dataRetentionLockDays,omitempty"`
}

type MsgStoragePool struct {
    DeviceType              *MsgDeviceType `json:"deviceType,omitempty"`
    IsArchiveStorage        *bool `json:"isArchiveStorage,omitempty"`
    StorageClass            *string `json:"storageClass,omitempty"`
    RetentionPeriodDays     *int `json:"retentionPeriodDays,omitempty"`
    WormStoragePoolFlag     *int `json:"wormStoragePoolFlag,omitempty"`
    Name                    *string `json:"name,omitempty"`
    Id                      *int `json:"id,omitempty"`
    Type                    *string `json:"type,omitempty"`
    Region                  *MsgIdNameDisplayName `json:"region,omitempty"`
}

type MsgDeviceType struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgIdNameDisplayName struct {
    DisplayName     *string `json:"displayName,omitempty"`
    Name            *string `json:"name,omitempty"`
    Id              *int `json:"id,omitempty"`
}

type MsgExtendedRetentionRules struct {
    ThirdExtendedRetentionRule      *MsgPlanRetentionRule `json:"thirdExtendedRetentionRule,omitempty"`
    FirstExtendedRetentionRule      *MsgPlanRetentionRule `json:"firstExtendedRetentionRule,omitempty"`
    SecondExtendedRetentionRule     *MsgPlanRetentionRule `json:"secondExtendedRetentionRule,omitempty"`
}

type MsgPlanRetentionRule struct {
    IsInfiniteRetention     *bool `json:"isInfiniteRetention,omitempty"`
    RetentionPeriodDays     *int `json:"retentionPeriodDays,omitempty"`
    Type                    *string `json:"type,omitempty"`
}

type MsgSnapshotCopyMappingSet struct {
    Vendor           *string `json:"vendor,omitempty"`
    MappingType      *string `json:"mappingType,omitempty"`
    TargetVendor     *MsgIdName `json:"targetVendor,omitempty"`
    Source           *MsgIdName `json:"source,omitempty"`
    Subclients[]     MsgIdNameSet `json:"subclients,omitempty"`
    SourceVendor     *MsgIdName `json:"sourceVendor,omitempty"`
    Target           *MsgIdName `json:"target,omitempty"`
}

type MsgPlanOverrideSettings struct {
    RPO               *string `json:"RPO,omitempty"`
    BackupContent     *string `json:"backupContent,omitempty"`
    StoragePool       *string `json:"storagePool,omitempty"`
}

type MsgPlanSnapshotOptions struct {
    BackupCopyFrequency        *MsgBackupFrequencyPattern `json:"backupCopyFrequency,omitempty"`
    BackupCopyOptions          *MsgBackupCopyOptions `json:"backupCopyOptions,omitempty"`
    SyncError                  *string `json:"syncError,omitempty"`
    EnableBackupCopy           *bool `json:"enableBackupCopy,omitempty"`
    EnableSnapCatalog          *bool `json:"enableSnapCatalog,omitempty"`
    DeferredCatalogOptions     *MsgdeferredCatalogOptions `json:"deferredCatalogOptions,omitempty"`
    BackupCopyRPOMins          *int `json:"backupCopyRPOMins,omitempty"`
}

type MsgBackupFrequencyPattern struct {
    WeeklyDays[]              string `json:"weeklyDays,omitempty"`
    MonthOfYear               *string `json:"monthOfYear,omitempty"`
    DayOfWeek                 *string `json:"dayOfWeek,omitempty"`
    DayOfMonth                *int `json:"dayOfMonth,omitempty"`
    ScheduleFrequencyType     *string `json:"scheduleFrequencyType,omitempty"`
    WeekOfMonth               *string `json:"weekOfMonth,omitempty"`
    StartTime                 *int `json:"startTime,omitempty"`
    Frequency                 *int `json:"frequency,omitempty"`
}

type MsgBackupCopyOptions struct {
    BackupFullToCopy           *string `json:"backupFullToCopy,omitempty"`
    EnableAlert                *bool `json:"enableAlert,omitempty"`
    BackupTypeToCopy           *string `json:"backupTypeToCopy,omitempty"`
    AlertInHours               *int `json:"alertInHours,omitempty"`
    SkipAfterThresholdDays     *int `json:"skipAfterThresholdDays,omitempty"`
    Action                     *string `json:"action,omitempty"`
    StartTime                  *int `json:"startTime,omitempty"`
}

type MsgdeferredCatalogOptions struct {
    BackupFullToCopy     *string `json:"backupFullToCopy,omitempty"`
    BackupTypeToCopy     *string `json:"backupTypeToCopy,omitempty"`
    StartTime            *int `json:"startTime,omitempty"`
}

type MsgPlanAdditionalProperties struct {
    RPO        *int `json:"RPO,omitempty"`
    Addons     *MsgPlanAddons `json:"addons,omitempty"`
    Status     *string `json:"status,omitempty"`
}

type MsgPlanAddons struct {
    FileSystem     *bool `json:"fileSystem,omitempty"`
    IndexCopy      *bool `json:"indexCopy,omitempty"`
    Database       *bool `json:"database,omitempty"`
    SnapStatus     *string `json:"snapStatus,omitempty"`
    Snap           *bool `json:"snap,omitempty"`
}

type MsgDeletePlanResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgModifyPlanRequest struct {
    RegionToConfigure                   *MsgIdName `json:"regionToConfigure,omitempty"`
    Settings                            *MsgServerPlanSettings `json:"settings,omitempty"`
    BackupContent                       *MsgPlanContent `json:"backupContent,omitempty"`
    DatabaseOptions                     *MsgServerPlanDatabaseOptionsInfo `json:"databaseOptions,omitempty"`
    OverrideInheritSettings             *MsgPlanOverrideInheritSetting `json:"overrideInheritSettings,omitempty"`
    FilesystemAddon                     *bool `json:"filesystemAddon,omitempty"`
    AllowPlanOverride                   *bool `json:"allowPlanOverride,omitempty"`
    Workload                            *MsgPlanWorkloads `json:"workload,omitempty"`
    BackupDestinationIds[]              int `json:"backupDestinationIds,omitempty"`
    PlanTier                            *string `json:"planTier,omitempty"`
    Rpo                                 *MsgServerPlanUpdateRPO `json:"rpo,omitempty"`
    NewName                             *string `json:"newName,omitempty"`
    BackupDestinations[]                MsgPlanBackupDestinationDetailsSet `json:"backupDestinations,omitempty"`
    OverrideRestrictions                *MsgPlanOverrideSettings `json:"overrideRestrictions,omitempty"`
    BackupDestinationsOperationType     *string `json:"backupDestinationsOperationType,omitempty"`
    SnapshotOptions                     *MsgPlanSnapshotOptions `json:"snapshotOptions,omitempty"`
}

type MsgPlanOverrideInheritSetting struct {
    Rpo                   *bool `json:"rpo,omitempty"`
    BackupContent         *bool `json:"backupContent,omitempty"`
    BackupDestination     *bool `json:"backupDestination,omitempty"`
}

type MsgServerPlanUpdateRPO struct {
    DoNotSubmitJobForFullBackupWindow     *bool `json:"doNotSubmitJobForFullBackupWindow,omitempty"`
    FullBackupWindow[]                    MsgDayAndTimeSet `json:"fullBackupWindow,omitempty"`
    SLA                                   *MsgSLAUpdateOptions `json:"SLA,omitempty"`
    BackupFrequency                       *MsgPlanSchedules `json:"backupFrequency,omitempty"`
    BackupWindow[]                        MsgDayAndTimeSet `json:"backupWindow,omitempty"`
    DoNotSubmitJobForBackupWindow         *bool `json:"doNotSubmitJobForBackupWindow,omitempty"`
}

type MsgSLAUpdateOptions struct {
    ExclusionReason         *string `json:"exclusionReason,omitempty"`
    UseSystemDefaultSLA     *bool `json:"useSystemDefaultSLA,omitempty"`
    EnableAfterDelay        *int `json:"enableAfterDelay,omitempty"`
    LogSLAMinutes           *int `json:"logSLAMinutes,omitempty"`
    ExcludeFromSLA          *bool `json:"excludeFromSLA,omitempty"`
    SLAPeriod               *int `json:"SLAPeriod,omitempty"`
}

type MsgPlanBackupDestinationDetailsSet struct {
    General                   *MsgPlanBackupDestinationGeneralInfo `json:"general,omitempty"`
    Mappings[]                MsgSnapshotCopyMappingSet `json:"mappings,omitempty"`
    PlanBackupDestination     *MsgIdName `json:"planBackupDestination,omitempty"`
    RetentionRules            *MsgPlanBackupDestinationRetentionRuleInfo `json:"retentionRules,omitempty"`
    GlobalConfigInfo          *MsgGlobalConfigInfo `json:"globalConfigInfo,omitempty"`
    Region                    *MsgIdNameDisplayName `json:"region,omitempty"`
    Plan                      *MsgIdName `json:"plan,omitempty"`
    Configurable              *bool `json:"configurable,omitempty"`
    BackupType                *MsgPlanBackupDestinationBackupTypeInfo `json:"backupType,omitempty"`
    SnapOptions               *MsgPlanBackupDestinationSnapOptions `json:"snapOptions,omitempty"`
}

type MsgPlanBackupDestinationGeneralInfo struct {
    IsMirrorCopy                        *bool `json:"isMirrorCopy,omitempty"`
    IsImmutableSnapCopy                 *bool `json:"isImmutableSnapCopy,omitempty"`
    IndelibleComplianceLock             *bool `json:"indelibleComplianceLock,omitempty"`
    IsAirgapCopy                        *bool `json:"isAirgapCopy,omitempty"`
    CopyPrecedence                      *int `json:"copyPrecedence,omitempty"`
    IsCopyInMaintenanceMode             *bool `json:"isCopyInMaintenanceMode,omitempty"`
    Storage                             *MsgStoragePool `json:"storage,omitempty"`
    Source                              *MsgIdName `json:"source,omitempty"`
    FinancialCalendar                   *MsgFinancialCalendar `json:"financialCalendar,omitempty"`
    IsActive                            *bool `json:"isActive,omitempty"`
    ComplianceLock                      *bool `json:"complianceLock,omitempty"`
    SnapCopyType                        *string `json:"snapCopyType,omitempty"`
    NetAppCloudTarget                   *bool `json:"netAppCloudTarget,omitempty"`
    IsDefault                           *bool `json:"isDefault,omitempty"`
    IsSnapCopy                          *bool `json:"isSnapCopy,omitempty"`
    CopyType                            *string `json:"copyType,omitempty"`
    StorageType                         *string `json:"storageType,omitempty"`
    StorageTemplateTags[]               MsgIdNameValueSet `json:"storageTemplateTags,omitempty"`
    DataRetentionLockDays               *int `json:"dataRetentionLockDays,omitempty"`
    IsCopyPromotionRequestSubmitted     *bool `json:"isCopyPromotionRequestSubmitted,omitempty"`
}

type MsgFinancialCalendar struct {
    CalendarName              *string `json:"calendarName,omitempty"`
    MonthStartsOn             *int `json:"monthStartsOn,omitempty"`
    MinutesSinceDayStarts     *int `json:"minutesSinceDayStarts,omitempty"`
    CalendarId                *int `json:"calendarId,omitempty"`
    StartingMonthOfYear       *string `json:"startingMonthOfYear,omitempty"`
    WeekStartsOn              *string `json:"weekStartsOn,omitempty"`
}

type MsgPlanBackupDestinationRetentionRuleInfo struct {
    RetentionPeriodDays                 *int `json:"retentionPeriodDays,omitempty"`
    SkipAgingEnableDateTime             *int64 `json:"skipAgingEnableDateTime,omitempty"`
    InheritRetentionForExistingJobs     *bool `json:"inheritRetentionForExistingJobs,omitempty"`
    ExtendedRetentionRules              *MsgExtendedRetentionRules `json:"extendedRetentionRules,omitempty"`
    RetentionRuleType                   *string `json:"retentionRuleType,omitempty"`
    SnapRecoveryPoints                  *int `json:"snapRecoveryPoints,omitempty"`
    EnableDataAging                     *bool `json:"enableDataAging,omitempty"`
    FinancialCalendar                   *MsgFinancialCalendar `json:"financialCalendar,omitempty"`
    SkipAgingEnableTimeZone             *int64 `json:"skipAgingEnableTimeZone,omitempty"`
    UseExtendedRetentionRules           *bool `json:"useExtendedRetentionRules,omitempty"`
    FullBackupTypesToBeRetained         *string `json:"fullBackupTypesToBeRetained,omitempty"`
    OverrideRetentionSettings           *bool `json:"overrideRetentionSettings,omitempty"`
}

type MsgPlanBackupDestinationBackupTypeInfo struct {
    BackupTypesCopiedFrom     *int `json:"backupTypesCopiedFrom,omitempty"`
    BackupTypesToCopy         *string `json:"backupTypesToCopy,omitempty"`
    FinancialCalendar         *MsgFinancialCalendar `json:"financialCalendar,omitempty"`
    FullBackupTypesToCopy     *string `json:"fullBackupTypesToCopy,omitempty"`
}

type MsgPlanBackupDestinationSnapOptions struct {
    IsSourceCatalog             *bool `json:"isSourceCatalog,omitempty"`
    SnapOperationsSupported     *int `json:"snapOperationsSupported,omitempty"`
    IsSourceBackupCopy          *bool `json:"isSourceBackupCopy,omitempty"`
}

type MsgModifyPlanResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateServerPlanRequest struct {
    Settings                 *MsgServerPlanSettings `json:"settings,omitempty"`
    BackupContent            *MsgPlanContent `json:"backupContent,omitempty"`
    FilesystemAddon          *bool `json:"filesystemAddon,omitempty"`
    AllowPlanOverride        *bool `json:"allowPlanOverride,omitempty"`
    PlanName                 *string `json:"planName,omitempty"`
    Workload                 *MsgPlanWorkloads `json:"workload,omitempty"`
    BackupDestinationIds[]   int `json:"backupDestinationIds,omitempty"`
    PlanTier                 *string `json:"planTier,omitempty"`
    BackupDestinations[]     MsgCreatePlanBackupDestinationSet `json:"backupDestinations,omitempty"`
    OverrideRestrictions     *MsgPlanOverrideSettings `json:"overrideRestrictions,omitempty"`
    SnapshotOptions          *MsgCreatePlanSnapshotOptions `json:"snapshotOptions,omitempty"`
    ParentPlan               *MsgIdName `json:"parentPlan,omitempty"`
}

type MsgCreatePlanBackupDestinationSet struct {
    IsMirrorCopy                   *bool `json:"isMirrorCopy,omitempty"`
    RetentionPeriodDays            *int `json:"retentionPeriodDays,omitempty"`
    IsConfiguredForReplication     *bool `json:"isConfiguredForReplication,omitempty"`
    BackupsToCopy                  *string `json:"backupsToCopy,omitempty"`
    BackupDestinationName          *string `json:"backupDestinationName,omitempty"`
    ExtendedRetentionRules         *MsgExtendedRetentionRules `json:"extendedRetentionRules,omitempty"`
    RetentionRuleType              *string `json:"retentionRuleType,omitempty"`
    SnapRecoveryPoints             *int `json:"snapRecoveryPoints,omitempty"`
    SourceCopy                     *MsgIdName `json:"sourceCopy,omitempty"`
    StoragePolicy                  *MsgIdName `json:"storagePolicy,omitempty"`
    FullBackupTypesToCopy          *string `json:"fullBackupTypesToCopy,omitempty"`
    UseExtendedRetentionRules      *bool `json:"useExtendedRetentionRules,omitempty"`
    BackupStartTime                *int `json:"backupStartTime,omitempty"`
    OverrideRetentionSettings      *bool `json:"overrideRetentionSettings,omitempty"`
    OptimizeForInstantClone        *bool `json:"optimizeForInstantClone,omitempty"`
    NetAppCloudTarget              *bool `json:"netAppCloudTarget,omitempty"`
    Mappings[]                     MsgSnapshotCopyMappingSet `json:"mappings,omitempty"`
    IsSnapCopy                     *bool `json:"isSnapCopy,omitempty"`
    StorageType                    *string `json:"storageType,omitempty"`
    Region                         *MsgIdNameGUID `json:"region,omitempty"`
    StoragePool                    *MsgIdName `json:"storagePool,omitempty"`
    StorageTemplateTags[]          MsgIdNameValueSet `json:"storageTemplateTags,omitempty"`
    IsDefault                      *bool `json:"isDefault,omitempty"`
    CopyType                       *string `json:"copyType,omitempty"`
    CopyPrecedence                 *int `json:"copyPrecedence,omitempty"`
}

type MsgCreatePlanSnapshotOptions struct {
    BackupCopyOptions     *MsgBackupCopyOptions `json:"backupCopyOptions,omitempty"`
    EnableBackupCopy      *bool `json:"enableBackupCopy,omitempty"`
    EnableSnapCatalog     *bool `json:"enableSnapCatalog,omitempty"`
    BackupCopyRPOMins     *int `json:"backupCopyRPOMins,omitempty"`
}

type MsgCreateServerPlanResponse struct {
    Plan       *MsgIdNameGUID `json:"plan,omitempty"`
    Errors[]   MsgPlanComponentErrorSet `json:"errors,omitempty"`
}

type MsgPlanComponentErrorSet struct {
    Component        *string `json:"component,omitempty"`
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateBucketforCloudStorageAzureRequest struct {
    Container          *string `json:"container,omitempty"`
    MediaAgent         *MsgIdName `json:"mediaAgent,omitempty"`
    StorageClass       *string `json:"storageClass,omitempty"`
    ServiceHost        *string `json:"serviceHost,omitempty"`
    AccountName        *string `json:"accountName,omitempty"`
    Credentials        *MsgIdName `json:"credentials,omitempty"`
    CloudType          *string `json:"cloudType,omitempty"`
    Authentication     *string `json:"authentication,omitempty"`
    Password           *string `json:"password,omitempty"`
    Port               *int `json:"port,omitempty"`
    ProxyAddress       *string `json:"proxyAddress,omitempty"`
    Username           *string `json:"username,omitempty"`
}

type MsgCreateBucketforCloudStorageAzureResponse struct {
    Name             *string `json:"name,omitempty"`
    Id               *int `json:"id,omitempty"`
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgGetBucketDetailsOfCloudStorageAzureRequest struct {
    Configuration        *MsgCloudBucketConfiguration `json:"configuration,omitempty"`
    Name                 *string `json:"name,omitempty"`
    CloudAccessPaths[]   MsgCloudAccessPathsRespSet `json:"cloudAccessPaths,omitempty"`
    Id                   *int `json:"id,omitempty"`
    Container            *string `json:"container,omitempty"`
    MediaAgent           *MsgIdName `json:"mediaAgent,omitempty"`
    StorageClass         *string `json:"storageClass,omitempty"`
    ServiceHost          *string `json:"serviceHost,omitempty"`
    AccountName          *string `json:"accountName,omitempty"`
    Credentials          *MsgIdName `json:"credentials,omitempty"`
    CloudType            *string `json:"cloudType,omitempty"`
    Authentication       *string `json:"authentication,omitempty"`
    Password             *string `json:"password,omitempty"`
    Port                 *int `json:"port,omitempty"`
    ProxyAddress         *string `json:"proxyAddress,omitempty"`
    Username             *string `json:"username,omitempty"`
    Access               *string `json:"access,omitempty"`
    Enable               *bool `json:"enable,omitempty"`
}

type MsgCloudBucketConfiguration struct {
    Enable                                    *bool `json:"enable,omitempty"`
    DisableBackupLocationForFutureBackups     *bool `json:"disableBackupLocationForFutureBackups,omitempty"`
    PrepareForRetirement                      *bool `json:"prepareForRetirement,omitempty"`
    StorageAcceleratorCredentials             *MsgIdName `json:"storageAcceleratorCredentials,omitempty"`
}

type MsgCloudAccessPathsRespSet struct {
    Bucket           *string `json:"bucket,omitempty"`
    Accessible       *string `json:"accessible,omitempty"`
    MediaAgent       *MsgIdNameDisplayName `json:"mediaAgent,omitempty"`
    Access           *string `json:"access,omitempty"`
    AccessPathId     *int `json:"accessPathId,omitempty"`
    Username         *string `json:"username,omitempty"`
}

type MsgModifyBucketOfCloudStorageAzureRequest struct {
    Container          *string `json:"container,omitempty"`
    MediaAgent         *MsgIdName `json:"mediaAgent,omitempty"`
    StorageClass       *string `json:"storageClass,omitempty"`
    ServiceHost        *string `json:"serviceHost,omitempty"`
    AccountName        *string `json:"accountName,omitempty"`
    Credentials        *MsgIdName `json:"credentials,omitempty"`
    CloudType          *string `json:"cloudType,omitempty"`
    Authentication     *string `json:"authentication,omitempty"`
    Password           *string `json:"password,omitempty"`
    Port               *int `json:"port,omitempty"`
    ProxyAddress       *string `json:"proxyAddress,omitempty"`
    Username           *string `json:"username,omitempty"`
    Access             *string `json:"access,omitempty"`
    Enable             *bool `json:"enable,omitempty"`
    Configuration      *MsgCloudBucketConfiguration `json:"configuration,omitempty"`
}

type MsgModifyBucketOfCloudStorageAzureResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgDeleteBucketOfCloudStorageResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateBucketforCloudStorageS3Request struct {
    Bucket             *string `json:"bucket,omitempty"`
    MediaAgent         *MsgIdName `json:"mediaAgent,omitempty"`
    StorageClass       *string `json:"storageClass,omitempty"`
    ServiceHost        *string `json:"serviceHost,omitempty"`
    Credentials        *MsgIdName `json:"credentials,omitempty"`
    CloudType          *string `json:"cloudType,omitempty"`
    ArnRole            *string `json:"arnRole,omitempty"`
    Authentication     *string `json:"authentication,omitempty"`
    Password           *string `json:"password,omitempty"`
    Port               *int `json:"port,omitempty"`
    ProxyAddress       *string `json:"proxyAddress,omitempty"`
    Username           *string `json:"username,omitempty"`
}

type MsgCreateBucketforCloudStorageS3Response struct {
    Name             *string `json:"name,omitempty"`
    Id               *int `json:"id,omitempty"`
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgGetBucketDetailsOfCloudStorageS3Request struct {
    Configuration        *MsgCloudBucketConfiguration `json:"configuration,omitempty"`
    Name                 *string `json:"name,omitempty"`
    CloudAccessPaths[]   MsgCloudAccessPathsRespSet `json:"cloudAccessPaths,omitempty"`
    Id                   *int `json:"id,omitempty"`
    Bucket               *string `json:"bucket,omitempty"`
    MediaAgent           *MsgIdName `json:"mediaAgent,omitempty"`
    StorageClass         *string `json:"storageClass,omitempty"`
    ServiceHost          *string `json:"serviceHost,omitempty"`
    Credentials          *MsgIdName `json:"credentials,omitempty"`
    CloudType            *string `json:"cloudType,omitempty"`
    ArnRole              *string `json:"arnRole,omitempty"`
    Authentication       *string `json:"authentication,omitempty"`
    Password             *string `json:"password,omitempty"`
    Port                 *int `json:"port,omitempty"`
    ProxyAddress         *string `json:"proxyAddress,omitempty"`
    Username             *string `json:"username,omitempty"`
    Access               *string `json:"access,omitempty"`
    Enable               *bool `json:"enable,omitempty"`
}

type MsgModifyBucketOfCloudStorageS3Request struct {
    Bucket             *string `json:"bucket,omitempty"`
    MediaAgent         *MsgIdName `json:"mediaAgent,omitempty"`
    StorageClass       *string `json:"storageClass,omitempty"`
    ServiceHost        *string `json:"serviceHost,omitempty"`
    Credentials        *MsgIdName `json:"credentials,omitempty"`
    CloudType          *string `json:"cloudType,omitempty"`
    ArnRole            *string `json:"arnRole,omitempty"`
    Authentication     *string `json:"authentication,omitempty"`
    Password           *string `json:"password,omitempty"`
    Port               *int `json:"port,omitempty"`
    ProxyAddress       *string `json:"proxyAddress,omitempty"`
    Username           *string `json:"username,omitempty"`
    Access             *string `json:"access,omitempty"`
    Enable             *bool `json:"enable,omitempty"`
    Configuration      *MsgCloudBucketConfiguration `json:"configuration,omitempty"`
}

type MsgModifyBucketOfCloudStorageS3Response struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateHypervisorAWSRequest struct {
    ForceAccessNodeRegion           *bool `json:"forceAccessNodeRegion,omitempty"`
    EnableCloudConfigProtection     *bool `json:"enableCloudConfigProtection,omitempty"`
    SkipCredentialValidation        *bool `json:"skipCredentialValidation,omitempty"`
    EtcdProtection                  *MsgEtcdProtectionItem `json:"etcdProtection,omitempty"`
    Credentials                     *MsgIdName `json:"credentials,omitempty"`
    Name                            *string `json:"name,omitempty"`
    AccessNodes[]                   MsgaccessNodeModelSet `json:"accessNodes,omitempty"`
    UseHostedInfrastructure         *bool `json:"useHostedInfrastructure,omitempty"`
    WorkloadRegion                  *MsgIdName `json:"workloadRegion,omitempty"`
    WorkloadType                    *string `json:"workloadType,omitempty"`
    SecretKey                       *string `json:"secretKey,omitempty"`
    AccessKey                       *string `json:"accessKey,omitempty"`
    Region                          *string `json:"Region,omitempty"`
    HypervisorType                  *string `json:"hypervisorType,omitempty"`
    UseServiceAccount               *string `json:"useServiceAccount,omitempty"`
    UseIamRole                      *bool `json:"useIamRole,omitempty"`
    RoleARN                         *string `json:"RoleARN,omitempty"`
    EnableAWSAdminAccount           *bool `json:"enableAWSAdminAccount,omitempty"`
    IsSTSAssumeRole                 *bool `json:"isSTSAssumeRole,omitempty"`
}

type MsgCreateHypervisorAWSResponse struct {
    Response     *MsgCreateHypervisorResp `json:"response,omitempty"`
}

type MsgCreateHypervisorResp struct {
    InstanceId         *int `json:"instanceId,omitempty"`
    HypervisorName     *string `json:"hypervisorName,omitempty"`
    WarningCode        *int `json:"warningCode,omitempty"`
    ErrorMessage       *string `json:"errorMessage,omitempty"`
    ErrorCode          *int `json:"errorCode,omitempty"`
    WarningMessage     *string `json:"warningMessage,omitempty"`
    HypervisorId       *int `json:"hypervisorId,omitempty"`
}

type MsgupdateHypervisorAWSRequest struct {
    ActivityControl              *MsgActivityControlOptions `json:"activityControl,omitempty"`
    Settings                     *MsghypervisorSettings `json:"settings,omitempty"`
    Security                     *MsgVMHypervisorSecurityProp `json:"security,omitempty"`
    NewName                      *string `json:"newName,omitempty"`
    SkipCredentialValidation     *bool `json:"skipCredentialValidation,omitempty"`
    Credentials                  *MsgIdName `json:"credentials,omitempty"`
    AccessNodes[]                MsgaccessNodeModelSet `json:"accessNodes,omitempty"`
    FbrUnixMediaAgent            *MsgIdName `json:"fbrUnixMediaAgent,omitempty"`
    SecretKey                    *string `json:"secretKey,omitempty"`
    AccessKey                    *string `json:"accessKey,omitempty"`
    HypervisorType               *string `json:"hypervisorType,omitempty"`
    UseHostedInfrastructure      *bool `json:"useHostedInfrastructure,omitempty"`
    Region                       *string `json:"region,omitempty"`
    UseServiceAccount            *string `json:"useServiceAccount,omitempty"`
    UseIamRole                   *bool `json:"useIamRole,omitempty"`
    RoleARN                      *string `json:"RoleARN,omitempty"`
    EnableAWSAdminAccount        *bool `json:"enableAWSAdminAccount,omitempty"`
}

type MsghypervisorSettings struct {
    MetricsMonitoringPolicy      *MsghypervisorMonitoringPolicy `json:"metricsMonitoringPolicy,omitempty"`
    ApplicationCredentials       *MsgUserNamePassword `json:"applicationCredentials,omitempty"`
    GuestCredentials             *MsgUserNamePassword `json:"guestCredentials,omitempty"`
    MountAccessNode              *MsgIdName `json:"mountAccessNode,omitempty"`
    RegionInfo                   *MsgRegionInfo `json:"regionInfo,omitempty"`
    TimeZone                     *MsgIdName `json:"timeZone,omitempty"`
    EnableRegionBasedBackups     *bool `json:"enableRegionBasedBackups,omitempty"`
    CustomAttributes[]           MsghypervisorCustomAttributeSet `json:"customAttributes,omitempty"`
}

type MsghypervisorMonitoringPolicy struct {
    IsEnabled     *bool `json:"isEnabled,omitempty"`
    Name          *string `json:"name,omitempty"`
    Id            *int `json:"id,omitempty"`
}

type MsgRegionInfo struct {
    DisplayName     *string `json:"displayName,omitempty"`
    Latitude        *string `json:"latitude,omitempty"`
    Name            *string `json:"name,omitempty"`
    Id              *int `json:"id,omitempty"`
    Longitude       *string `json:"longitude,omitempty"`
}

type MsghypervisorCustomAttributeSet struct {
    Type      *int `json:"type,omitempty"`
    Value     *string `json:"value,omitempty"`
}

type MsgVMHypervisorSecurityProp struct {
    ClientOwners             *string `json:"clientOwners,omitempty"`
    AssociatedUserGroups[]   MsgIdNameSet `json:"associatedUserGroups,omitempty"`
}

type MsgupdateHypervisorAWSResponse struct {
    ActivityControl                *MsgActivityControlOptions `json:"activityControl,omitempty"`
    Settings                       *MsghypervisorSettings `json:"settings,omitempty"`
    AccessNodeList                 *MsgaccessNodeListModel `json:"accessNodeList,omitempty"`
    Instance                       *MsgIdName `json:"instance,omitempty"`
    CreationTime                   *int `json:"creationTime,omitempty"`
    Credentials                    *MsgVMExistingCredential `json:"credentials,omitempty"`
    HypervisorCommonProperties     *MsghypervisorCommonProps `json:"hypervisorCommonProperties,omitempty"`
    DisplayName                    *string `json:"displayName,omitempty"`
    DefaultFBRUnixMediaAgent       *MsgIdName `json:"defaultFBRUnixMediaAgent,omitempty"`
    IsProtectionGroupGenerated     *bool `json:"isProtectionGroupGenerated,omitempty"`
    HypervisorType                 *string `json:"hypervisorType,omitempty"`
    UseHostedInfrastructure        *bool `json:"useHostedInfrastructure,omitempty"`
    ProtectionGroup                *MsgIdName `json:"protectionGroup,omitempty"`
    General                        *MsghypervisorGeneralProperties `json:"general,omitempty"`
    AccountDetails                 *MsghypervisorAccountDetails `json:"accountDetails,omitempty"`
    Name                           *string `json:"name,omitempty"`
    Id                             *int `json:"id,omitempty"`
    ClientGroups[]                 MsgIdNameSet `json:"clientGroups,omitempty"`
    ManageSnapshot                 *MsgIdName `json:"manageSnapshot,omitempty"`
    Status                         *string `json:"status,omitempty"`
    VmGroups[]                     MsgIdNameStatusSet `json:"vmGroups,omitempty"`
}

type MsghypervisorCommonProps struct {
    IsRegionBasedBackup             *bool `json:"isRegionBasedBackup,omitempty"`
    EnableCloudConfigProtection     *bool `json:"enableCloudConfigProtection,omitempty"`
    IsDeconfigured                  *bool `json:"isDeconfigured,omitempty"`
    RetirePhase                     *string `json:"retirePhase,omitempty"`
    IsSnapBackupEnabled             *bool `json:"isSnapBackupEnabled,omitempty"`
    Company                         *MsgIdName `json:"company,omitempty"`
    IsIndexingV2                    *bool `json:"isIndexingV2,omitempty"`
    IsSnapshotV2                    *bool `json:"isSnapshotV2,omitempty"`
}

type MsghypervisorGeneralProperties struct {
    VmBackupInfo     *MsgvmBackupInfo `json:"vmBackupInfo,omitempty"`
    Vendor           *string `json:"vendor,omitempty"`
    Version          *string `json:"version,omitempty"`
}

type MsgvmBackupInfo struct {
    VmPendingCount               *int `json:"vmPendingCount,omitempty"`
    VmProtectedCount             *int `json:"vmProtectedCount,omitempty"`
    VmNotProtectedCount          *int `json:"vmNotProtectedCount,omitempty"`
    VmNeverBackedUpCount         *int `json:"vmNeverBackedUpCount,omitempty"`
    VmBackedUpWithErrorCount     *int `json:"vmBackedUpWithErrorCount,omitempty"`
    VmTotalCount                 *int `json:"vmTotalCount,omitempty"`
}

type MsghypervisorAccountDetails struct {
    HostName     *string `json:"hostName,omitempty"`
}

type MsgGetHypervisorsResponse struct {
    ActivityControl                *MsgActivityControlOptions `json:"activityControl,omitempty"`
    Settings                       *MsghypervisorSettings `json:"settings,omitempty"`
    AccessNodeList                 *MsgaccessNodeListModel `json:"accessNodeList,omitempty"`
    Instance                       *MsgIdName `json:"instance,omitempty"`
    CreationTime                   *int `json:"creationTime,omitempty"`
    Credentials                    *MsgVMExistingCredential `json:"credentials,omitempty"`
    HypervisorCommonProperties     *MsghypervisorCommonProps `json:"hypervisorCommonProperties,omitempty"`
    DisplayName                    *string `json:"displayName,omitempty"`
    DefaultFBRUnixMediaAgent       *MsgIdName `json:"defaultFBRUnixMediaAgent,omitempty"`
    IsProtectionGroupGenerated     *bool `json:"isProtectionGroupGenerated,omitempty"`
    HypervisorType                 *string `json:"hypervisorType,omitempty"`
    UseHostedInfrastructure        *bool `json:"useHostedInfrastructure,omitempty"`
    ProtectionGroup                *MsgIdName `json:"protectionGroup,omitempty"`
    General                        *MsghypervisorGeneralProperties `json:"general,omitempty"`
    AccountDetails                 *MsghypervisorAccountDetails `json:"accountDetails,omitempty"`
    Name                           *string `json:"name,omitempty"`
    Id                             *int `json:"id,omitempty"`
    ClientGroups[]                 MsgIdNameSet `json:"clientGroups,omitempty"`
    ManageSnapshot                 *MsgIdName `json:"manageSnapshot,omitempty"`
    Status                         *string `json:"status,omitempty"`
    VmGroups[]                     MsgIdNameStatusSet `json:"vmGroups,omitempty"`
}

type MsgDeleteHypervisorResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateHypervisorAzureRequest struct {
    ForceAccessNodeRegion           *bool `json:"forceAccessNodeRegion,omitempty"`
    EnableCloudConfigProtection     *bool `json:"enableCloudConfigProtection,omitempty"`
    SkipCredentialValidation        *bool `json:"skipCredentialValidation,omitempty"`
    EtcdProtection                  *MsgEtcdProtectionItem `json:"etcdProtection,omitempty"`
    Credentials                     *MsgIdName `json:"credentials,omitempty"`
    Name                            *string `json:"name,omitempty"`
    AccessNodes[]                   MsgaccessNodeModelSet `json:"accessNodes,omitempty"`
    UseHostedInfrastructure         *bool `json:"useHostedInfrastructure,omitempty"`
    WorkloadRegion                  *MsgIdName `json:"workloadRegion,omitempty"`
    WorkloadType                    *string `json:"workloadType,omitempty"`
    ManagedIdentityAuthType         *string `json:"managedIdentityAuthType,omitempty"`
    IsAuthorizedUsingMTA            *bool `json:"isAuthorizedUsingMTA,omitempty"`
    HypervisorType                  *string `json:"hypervisorType,omitempty"`
    SubscriptionId                  *string `json:"subscriptionId,omitempty"`
    UseManagedIdentity              *bool `json:"useManagedIdentity,omitempty"`
    UseSharedInfrastructure         *bool `json:"useSharedInfrastructure,omitempty"`
}

type MsgCreateHypervisorAzureResponse struct {
    Response     *MsgCreateHypervisorResp `json:"response,omitempty"`
}

type MsgupdateHypervisorAzureRequest struct {
    ActivityControl              *MsgActivityControlOptions `json:"activityControl,omitempty"`
    Settings                     *MsghypervisorSettings `json:"settings,omitempty"`
    Security                     *MsgVMHypervisorSecurityProp `json:"security,omitempty"`
    NewName                      *string `json:"newName,omitempty"`
    SkipCredentialValidation     *bool `json:"skipCredentialValidation,omitempty"`
    Credentials                  *MsgIdName `json:"credentials,omitempty"`
    AccessNodes[]                MsgaccessNodeModelSet `json:"accessNodes,omitempty"`
    FbrUnixMediaAgent            *MsgIdName `json:"fbrUnixMediaAgent,omitempty"`
    ApplicationPassword          *string `json:"ApplicationPassword,omitempty"`
    TenantId                     *string `json:"tenantId,omitempty"`
    ServerName                   *string `json:"serverName,omitempty"`
    IsAuthorizedUsingMTA         *bool `json:"isAuthorizedUsingMTA,omitempty"`
    HypervisorType               *string `json:"hypervisorType,omitempty"`
    UseHostedInfrastructure      *bool `json:"useHostedInfrastructure,omitempty"`
    SubscriptionId               *string `json:"subscriptionId,omitempty"`
    ApplicationId                *string `json:"ApplicationId,omitempty"`
    UseManagedIdentity           *bool `json:"useManagedIdentity,omitempty"`
}

type MsgupdateHypervisorAzureResponse struct {
    ActivityControl                *MsgActivityControlOptions `json:"activityControl,omitempty"`
    Settings                       *MsghypervisorSettings `json:"settings,omitempty"`
    AccessNodeList                 *MsgaccessNodeListModel `json:"accessNodeList,omitempty"`
    Instance                       *MsgIdName `json:"instance,omitempty"`
    CreationTime                   *int `json:"creationTime,omitempty"`
    Credentials                    *MsgVMExistingCredential `json:"credentials,omitempty"`
    HypervisorCommonProperties     *MsghypervisorCommonProps `json:"hypervisorCommonProperties,omitempty"`
    DisplayName                    *string `json:"displayName,omitempty"`
    DefaultFBRUnixMediaAgent       *MsgIdName `json:"defaultFBRUnixMediaAgent,omitempty"`
    IsProtectionGroupGenerated     *bool `json:"isProtectionGroupGenerated,omitempty"`
    HypervisorType                 *string `json:"hypervisorType,omitempty"`
    UseHostedInfrastructure        *bool `json:"useHostedInfrastructure,omitempty"`
    ProtectionGroup                *MsgIdName `json:"protectionGroup,omitempty"`
    General                        *MsghypervisorGeneralProperties `json:"general,omitempty"`
    AccountDetails                 *MsghypervisorAccountDetails `json:"accountDetails,omitempty"`
    Name                           *string `json:"name,omitempty"`
    Id                             *int `json:"id,omitempty"`
    ClientGroups[]                 MsgIdNameSet `json:"clientGroups,omitempty"`
    ManageSnapshot                 *MsgIdName `json:"manageSnapshot,omitempty"`
    Status                         *string `json:"status,omitempty"`
    VmGroups[]                     MsgIdNameStatusSet `json:"vmGroups,omitempty"`
}

type MsgGetRoleDetailsResponse struct {
    Security[]           MsgSecurityAssocSet `json:"security,omitempty"`
    Permissions[]        MsgPermissionCategoryTypeSet `json:"permissions,omitempty"`
    Name                 *string `json:"name,omitempty"`
    GlobalConfigInfo     *MsgGlobalConfigInfo `json:"globalConfigInfo,omitempty"`
    Description          *string `json:"description,omitempty"`
    Id                   *int `json:"id,omitempty"`
    VisibleToAll         *bool `json:"visibleToAll,omitempty"`
    Status               *string `json:"status,omitempty"`
}

type MsgPermissionCategoryTypeSet struct {
    Permission     *MsgIdName `json:"permission,omitempty"`
    Category       *MsgIdName `json:"category,omitempty"`
    Type           *string `json:"type,omitempty"`
}

type MsgDeleteRolesResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgModifyRoleRequest struct {
    PermissionOperationType     *string `json:"permissionOperationType,omitempty"`
    Security[]                  MsgUpdateSecurityAssocSet `json:"security,omitempty"`
    NewName                     *string `json:"newName,omitempty"`
    PermissionList[]            MsgPermissionsSet `json:"permissionList,omitempty"`
    Description                 *string `json:"description,omitempty"`
    VisibleToAll                *bool `json:"visibleToAll,omitempty"`
    Enabled                     *bool `json:"enabled,omitempty"`
}

type MsgPermissionsSet struct {
    Permission     *MsgIdName `json:"permission,omitempty"`
    Category       *MsgIdName `json:"category,omitempty"`
}

type MsgModifyRoleResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateNewRoleRequest struct {
    Name                 *string `json:"name,omitempty"`
    GlobalConfigInfo     *MsgCreateGlobalConfigInfo `json:"globalConfigInfo,omitempty"`
    PermissionList[]     MsgPermissionsSet `json:"permissionList,omitempty"`
    Description          *string `json:"description,omitempty"`
    VisibleToAll         *bool `json:"visibleToAll,omitempty"`
    Enabled              *bool `json:"enabled,omitempty"`
}

type MsgCreateNewRoleResponse struct {
    GUID     *string `json:"GUID,omitempty"`
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgGetBackupDestinationDetailsWithoutPlanInfoResponse struct {
    IsMirrorCopy                  *bool `json:"isMirrorCopy,omitempty"`
    CopyPrecedence                *int `json:"copyPrecedence,omitempty"`
    RetentionPeriodDays           *int `json:"retentionPeriodDays,omitempty"`
    CopyTypeName                  *string `json:"copyTypeName,omitempty"`
    BackupsToCopy                 *string `json:"backupsToCopy,omitempty"`
    ExtendedRetentionRules        *MsgExtendedRetentionRules `json:"extendedRetentionRules,omitempty"`
    RetentionRuleType             *string `json:"retentionRuleType,omitempty"`
    SnapRecoveryPoints            *int `json:"snapRecoveryPoints,omitempty"`
    SourceCopy                    *MsgIdName `json:"sourceCopy,omitempty"`
    FullBackupTypesToCopy         *string `json:"fullBackupTypesToCopy,omitempty"`
    UseExtendedRetentionRules     *bool `json:"useExtendedRetentionRules,omitempty"`
    BackupStartTime               *int `json:"backupStartTime,omitempty"`
    OverrideRetentionSettings     *bool `json:"overrideRetentionSettings,omitempty"`
    NetAppCloudTarget             *bool `json:"netAppCloudTarget,omitempty"`
    IsDefault                     *bool `json:"isDefault,omitempty"`
    Mappings[]                    MsgSnapshotCopyMappingSet `json:"mappings,omitempty"`
    IsSnapCopy                    *bool `json:"isSnapCopy,omitempty"`
    Name                          *string `json:"name,omitempty"`
    CopyType                      *string `json:"copyType,omitempty"`
    StorageType                   *string `json:"storageType,omitempty"`
    EnableDataAging               *bool `json:"enableDataAging,omitempty"`
    Id                            *int `json:"id,omitempty"`
    Region                        *MsgIdNameDisplayName `json:"region,omitempty"`
    StoragePool                   *MsgStoragePool `json:"storagePool,omitempty"`
}

type MsgDeleteBackupDestinationWithoutPlanInfoResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgModifyBackupDestinationWithoutPlanInfoRequest struct {
    RetentionPeriodDays           *int `json:"retentionPeriodDays,omitempty"`
    BackupsToCopy                 *string `json:"backupsToCopy,omitempty"`
    ExtendedRetentionRules        *MsgExtendedRetentionRules `json:"extendedRetentionRules,omitempty"`
    RetentionRuleType             *string `json:"retentionRuleType,omitempty"`
    SnapRecoveryPoints            *int `json:"snapRecoveryPoints,omitempty"`
    SourceCopy                    *MsgIdName `json:"sourceCopy,omitempty"`
    UseExtendedRetentionRules     *bool `json:"useExtendedRetentionRules,omitempty"`
    BackupStartTime               *int `json:"backupStartTime,omitempty"`
    OverrideRetentionSettings     *bool `json:"overrideRetentionSettings,omitempty"`
    Mappings[]                    MsgSnapshotCopyMappingSet `json:"mappings,omitempty"`
    Name                          *string `json:"name,omitempty"`
    EnableDataAging               *bool `json:"enableDataAging,omitempty"`
    Region                        *MsgIdName `json:"region,omitempty"`
}

type MsgModifyBackupDestinationWithoutPlanInfoResponse struct {
    PlanBackupDestination[]   MsgIdNameSet `json:"planBackupDestination,omitempty"`
    StoragePolicyId           *int `json:"storagePolicyId,omitempty"`
    FailedDestinations[]      string `json:"failedDestinations,omitempty"`
    Error                     *MsgGenericResp `json:"error,omitempty"`
}

type MsgGenericResp struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateBackupDestinationWithoutPlanInfoRequest struct {
    BackupDestinations[]   MsgCreateBackupDestinationSet `json:"backupDestinations,omitempty"`
}

type MsgCreateBackupDestinationSet struct {
    IsMirrorCopy                  *bool `json:"isMirrorCopy,omitempty"`
    RetentionPeriodDays           *int `json:"retentionPeriodDays,omitempty"`
    BackupsToCopy                 *string `json:"backupsToCopy,omitempty"`
    ExtendedRetentionRules        *MsgExtendedRetentionRules `json:"extendedRetentionRules,omitempty"`
    RetentionRuleType             *string `json:"retentionRuleType,omitempty"`
    SnapRecoveryPoints            *int `json:"snapRecoveryPoints,omitempty"`
    SourceCopy                    *MsgIdName `json:"sourceCopy,omitempty"`
    FullBackupTypesToCopy         *string `json:"fullBackupTypesToCopy,omitempty"`
    UseExtendedRetentionRules     *bool `json:"useExtendedRetentionRules,omitempty"`
    BackupStartTime               *int `json:"backupStartTime,omitempty"`
    OverrideRetentionSettings     *bool `json:"overrideRetentionSettings,omitempty"`
    OptimizeForInstantClone       *bool `json:"optimizeForInstantClone,omitempty"`
    NetAppCloudTarget             *bool `json:"netAppCloudTarget,omitempty"`
    Mappings[]                    MsgSnapshotCopyMappingSet `json:"mappings,omitempty"`
    IsSnapCopy                    *bool `json:"isSnapCopy,omitempty"`
    Name                          *string `json:"name,omitempty"`
    StorageType                   *string `json:"storageType,omitempty"`
    Region                        *MsgIdName `json:"region,omitempty"`
    StoragePool                   *MsgIdName `json:"storagePool,omitempty"`
}

type MsgCreateBackupDestinationWithoutPlanInfoResponse struct {
    PlanBackupDestination[]   MsgPlanBackupDestinationBasicRespSet `json:"planBackupDestination,omitempty"`
    FailedDestinations[]      string `json:"failedDestinations,omitempty"`
    Error                     *MsgGenericResp `json:"error,omitempty"`
}

type MsgPlanBackupDestinationBasicRespSet struct {
    IsDefault     *bool `json:"isDefault,omitempty"`
    Name          *string `json:"name,omitempty"`
    Id            *int `json:"id,omitempty"`
}

type MsgAddMediaAgentRequest struct {
    MediaAgents[]   MsgIdNameSet `json:"mediaAgents,omitempty"`
}

type MsgAddMediaAgentResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgDeleteDiskAccessPathResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgModifyDiskAccessPathRequest struct {
    Access      *string `json:"access,omitempty"`
    Enabled     *bool `json:"enabled,omitempty"`
}

type MsgModifyDiskAccessPathResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgGetApplicationGroupDetailsResponse struct {
    Name                          *string `json:"name,omitempty"`
    Id                            *int `json:"id,omitempty"`
    ApplicationCount              *MsgKubernetesApplicationCountInfo `json:"applicationCount,omitempty"`
    ActivityControl               *MsgApplicationGroupActivityControl `json:"activityControl,omitempty"`
    LastBackup                    *MsgLastBackupJobInfo `json:"lastBackup,omitempty"`
    IsDefaultApplicationGroup     *bool `json:"isDefaultApplicationGroup,omitempty"`
    Timezone                      *MsgIdName `json:"timezone,omitempty"`
    NextBackupTime                *int `json:"nextBackupTime,omitempty"`
    AccessNodes[]                 MsgIdNameSet `json:"accessNodes,omitempty"`
    Options                       *MsgApplicationGroupGetOptions `json:"options,omitempty"`
    IsETCDApplicationGroup        *bool `json:"isETCDApplicationGroup,omitempty"`
    Filters                       *MsgKubernetesApplicationGroupFilterItem `json:"filters,omitempty"`
    Plan                          *MsgIdName `json:"plan,omitempty"`
    Content                       *MsgKubernetesApplicationGroupContentItem `json:"content,omitempty"`
    Tags[]                        MsgIdNameValueSet `json:"tags,omitempty"`
    Cluster                       *MsgIdNameDisplayName `json:"cluster,omitempty"`
    Instance                      *MsgIdName `json:"instance,omitempty"`
    Backupset                     *MsgIdName `json:"backupset,omitempty"`
}

type MsgApplicationGroupActivityControl struct {
    EnableBackup     *bool `json:"enableBackup,omitempty"`
}

type MsgApplicationGroupGetOptions struct {
    BackupStreams                         *int `json:"backupStreams,omitempty"`
    ScheduleWorkerToConfigNamespace       *bool `json:"scheduleWorkerToConfigNamespace,omitempty"`
    WorkerResources                       *MsgApplicationGroupWorkerResourcesOptions `json:"workerResources,omitempty"`
    WorkerServiceAccount                  *string `json:"workerServiceAccount,omitempty"`
    OnSnapFailureFallbackToLiveVolume     *bool `json:"onSnapFailureFallbackToLiveVolume,omitempty"`
    WorkerNamespace                       *string `json:"workerNamespace,omitempty"`
    JobStartTime                          *int `json:"jobStartTime,omitempty"`
}

type MsgApplicationGroupWorkerResourcesOptions struct {
    MemoryRequests     *string `json:"memoryRequests,omitempty"`
    MemoryLimits       *string `json:"memoryLimits,omitempty"`
    CpuLimits          *string `json:"cpuLimits,omitempty"`
    CpuRequests        *string `json:"cpuRequests,omitempty"`
}

type MsgKubernetesApplicationGroupFilterItem struct {
    SkipStatelessApps     *bool `json:"skipStatelessApps,omitempty"`
    LabelSelectors[]      MsgKubernetesContentSelectorsSet `json:"labelSelectors,omitempty"`
    Applications[]        MsgKubernetesContentApplicationsSet `json:"applications,omitempty"`
}

type MsgKubernetesContentSelectorsSet struct {
    SelectorLevel     *string `json:"selectorLevel,omitempty"`
    SelectorValue     *string `json:"selectorValue,omitempty"`
}

type MsgKubernetesContentApplicationsSet struct {
    GUID     *string `json:"GUID,omitempty"`
    Name     *string `json:"name,omitempty"`
    Type     *string `json:"type,omitempty"`
}

type MsgKubernetesApplicationGroupContentItem struct {
    LabelSelectors[]   MsgKubernetesContentSelectorsSet `json:"labelSelectors,omitempty"`
    Applications[]     MsgKubernetesContentApplicationsSet `json:"applications,omitempty"`
}

type MsgDeleteKubernetesAppGroupResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgUpdateKubernetesAppGroupOpRequest struct {
    Name                *string `json:"name,omitempty"`
    Filters             *MsgKubernetesApplicationGroupFilters `json:"filters,omitempty"`
    Plan                *MsgIdName `json:"plan,omitempty"`
    Content             *MsgKubernetesApplicationGroupContent `json:"content,omitempty"`
    ActivityControl     *MsgApplicationGroupActivityControl `json:"activityControl,omitempty"`
    Timezone            *MsgIdName `json:"timezone,omitempty"`
    Options             *MsgApplicationGroupGetOptions `json:"options,omitempty"`
    Tags[]              MsgNameValueSet `json:"tags,omitempty"`
}

type MsgKubernetesApplicationGroupFilters struct {
    Overwrite             *bool `json:"overwrite,omitempty"`
    SkipStatelessApps     *bool `json:"skipStatelessApps,omitempty"`
    LabelSelectors[]      MsgKubernetesContentSelectorsSet `json:"labelSelectors,omitempty"`
    Applications[]        MsgKubernetesContentApplicationsSet `json:"applications,omitempty"`
}

type MsgKubernetesApplicationGroupContent struct {
    Overwrite          *bool `json:"overwrite,omitempty"`
    LabelSelectors[]   MsgKubernetesContentSelectorsSet `json:"labelSelectors,omitempty"`
    Applications[]     MsgKubernetesContentApplicationsSet `json:"applications,omitempty"`
}

type MsgUpdateKubernetesAppGroupOpResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateKubernetesApplicationGroupRequest struct {
    Name        *string `json:"name,omitempty"`
    Filters     *MsgKubernetesApplicationGroupFilters `json:"filters,omitempty"`
    Plan        *MsgIdName `json:"plan,omitempty"`
    Content     *MsgKubernetesApplicationGroupContent `json:"content,omitempty"`
    Cluster     *MsgIdName `json:"cluster,omitempty"`
}

type MsgCreateKubernetesApplicationGroupResponse struct {
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgPOSTFirewallTopologyRequest struct {
    FirewallGroups[]     MsgFirewallTopologyGroupsSet `json:"firewallGroups,omitempty"`
    TopologyName         *string `json:"topologyName,omitempty"`
    ClientType           *string `json:"clientType,omitempty"`
    UseWildCardProxy     *bool `json:"useWildCardProxy,omitempty"`
    TopologyType         *string `json:"topologyType,omitempty"`
    TunnelsPerRoute      *int `json:"tunnelsPerRoute,omitempty"`
    TunnelProtocol       *string `json:"tunnelProtocol,omitempty"`
    EncryptTraffic       *bool `json:"encryptTraffic,omitempty"`
}

type MsgFirewallTopologyGroupsSet struct {
    GroupType           *string `json:"groupType,omitempty"`
    ClientGroupId       *int `json:"clientGroupId,omitempty"`
    AdvancedOptions     *MsgFirewallGroupAdvancedOptions `json:"advancedOptions,omitempty"`
    Mnemonic            *string `json:"mnemonic,omitempty"`
}

type MsgFirewallGroupAdvancedOptions struct {
    KeepAliveInterval     *int `json:"keepAliveInterval,omitempty"`
    TunnelPort            *int `json:"tunnelPort,omitempty"`
}

type MsgPOSTFirewallTopologyResponse struct {
    TopologyId     *int `json:"topologyId,omitempty"`
    Error          *MsgGenericResp `json:"error,omitempty"`
}

type MsgGETFirewallTopologyDetailsResponse struct {
    TopologyDetails     *MsgFirewallTopologyDetails `json:"topologyDetails,omitempty"`
}

type MsgFirewallTopologyDetails struct {
    FirewallGroups[]     MsgFirewallTopologyGroupsSet `json:"firewallGroups,omitempty"`
    ClientType           *string `json:"clientType,omitempty"`
    UseWildCardProxy     *bool `json:"useWildCardProxy,omitempty"`
    TopologyType         *string `json:"topologyType,omitempty"`
    TunnelsPerRoute      *int `json:"tunnelsPerRoute,omitempty"`
    Topology             *MsgIdName `json:"topology,omitempty"`
    TunnelProtocol       *string `json:"tunnelProtocol,omitempty"`
    EncryptTraffic       *bool `json:"encryptTraffic,omitempty"`
}

type MsgDELETEFirewallTopologyResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgPUTFirewallTopologyRequest struct {
    FirewallGroups[]     MsgFirewallTopologyGroupsSet `json:"firewallGroups,omitempty"`
    TopologyName         *string `json:"topologyName,omitempty"`
    ClientType           *string `json:"clientType,omitempty"`
    UseWildCardProxy     *bool `json:"useWildCardProxy,omitempty"`
    TopologyType         *string `json:"topologyType,omitempty"`
    TunnelsPerRoute      *int `json:"tunnelsPerRoute,omitempty"`
    TunnelProtocol       *string `json:"tunnelProtocol,omitempty"`
    EncryptTraffic       *bool `json:"encryptTraffic,omitempty"`
}

type MsgPUTFirewallTopologyResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgCreateRegionRequest struct {
    Name                 *string `json:"name,omitempty"`
    GlobalConfigInfo     *MsgCreateGlobalConfigInfo `json:"globalConfigInfo,omitempty"`
    Locations[]          MsgLocationDetailsSet `json:"locations,omitempty"`
    Type                 *string `json:"type,omitempty"`
}

type MsgLocationDetailsSet struct {
    Country       *string `json:"country,omitempty"`
    City          *string `json:"city,omitempty"`
    Latitude      *float64 `json:"latitude,omitempty"`
    State         *string `json:"state,omitempty"`
    Longitude     *float64 `json:"longitude,omitempty"`
}

type MsgCreateRegionResponse struct {
    GUID     *string `json:"GUID,omitempty"`
    Name     *string `json:"name,omitempty"`
    Id       *int `json:"id,omitempty"`
}

type MsgGetRegionDetailsResponse struct {
    RegionType                     *string `json:"regionType,omitempty"`
    DisplayName                    *string `json:"displayName,omitempty"`
    Name                           *string `json:"name,omitempty"`
    GlobalConfigInfo               *MsgGlobalConfigInfo `json:"globalConfigInfo,omitempty"`
    Locations[]                    MsgLocationDetailsWithZoneSet `json:"locations,omitempty"`
    Id                             *int `json:"id,omitempty"`
    AssociatedRegionBasedPlans     *MsgAssociatedRegionBasedPlans `json:"associatedRegionBasedPlans,omitempty"`
    AssociatedServers              *MsgRegionAssociatedServers `json:"associatedServers,omitempty"`
}

type MsgLocationDetailsWithZoneSet struct {
    Continent     *string `json:"continent,omitempty"`
    Country       *string `json:"country,omitempty"`
    City          *string `json:"city,omitempty"`
    Zone          *MsgIdName `json:"zone,omitempty"`
    Latitude      *float64 `json:"latitude,omitempty"`
    State         *string `json:"state,omitempty"`
    Longitude     *float64 `json:"longitude,omitempty"`
}

type MsgAssociatedRegionBasedPlans struct {
    PlansCount     *int `json:"plansCount,omitempty"`
    Plans[]        MsgAssociatedRegionBasedPlansListSet `json:"plans,omitempty"`
}

type MsgAssociatedRegionBasedPlansListSet struct {
    Type                  *string `json:"type,omitempty"`
    Plan                  *MsgIdName `json:"plan,omitempty"`
    AssociatedServers     *int `json:"associatedServers,omitempty"`
}

type MsgRegionAssociatedServers struct {
    Servers[]        MsgRegionAssociatedServersListSet `json:"servers,omitempty"`
    ServersCount     *int `json:"serversCount,omitempty"`
}

type MsgRegionAssociatedServersListSet struct {
    Server        *MsgIdName `json:"server,omitempty"`
    Latitude      *float64 `json:"latitude,omitempty"`
    Longitude     *float64 `json:"longitude,omitempty"`
}

type MsgDeleteRegionResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgUpdateRegionRequest struct {
    NewName                    *string `json:"newName,omitempty"`
    Locations[]                MsgLocationDetailsWithZoneSet `json:"locations,omitempty"`
    LocationsOperationType     *string `json:"locationsOperationType,omitempty"`
}

type MsgUpdateRegionResponse struct {
    ErrorMessage     *string `json:"errorMessage,omitempty"`
    ErrorCode        *int `json:"errorCode,omitempty"`
}

type MsgGetCloudConnectionDetailsResponse struct {
    CloudConnection     *MsgCloudConnectionDetails `json:"cloudConnection,omitempty"`
}

type MsgCloudConnectionDetails struct {
    DisplayName              *string `json:"displayName,omitempty"`
    Name                     *string `json:"name,omitempty"`
    Id                       *int `json:"id,omitempty"`
    CloudType                *string `json:"cloudType,omitempty"`
    Company                  *MsgcompanyInfo `json:"company,omitempty"`
    ConfigType               *string `json:"configType,omitempty"`
    ConnectionType           *string `json:"connectionType,omitempty"`
    Credentials              *MsgCloudConnectionCredentialsInfo `json:"credentials,omitempty"`
    CloudSpecificDetails     *MsgCloudSpecificCloudConnectionDetails `json:"cloudSpecificDetails,omitempty"`
    AccessNodes[]            MsgAccessNodeItemSet `json:"accessNodes,omitempty"`
    DiscoveryStatus          *string `json:"discoveryStatus,omitempty"`
    LastDiscoveryDetails     *MsgDiscoveryOperationDetails `json:"lastDiscoveryDetails,omitempty"`
    DiscoveredAccounts[]     MsgCloudAccountDetailsSet `json:"discoveredAccounts,omitempty"`
}

type MsgCloudConnectionCredentialsInfo struct {
    CredentialType     *string `json:"credentialType,omitempty"`
    CredentialId       *int `json:"credentialId,omitempty"`
}

type MsgCloudSpecificCloudConnectionDetails struct {
    GoogleCloud     *MsgGCPCloudConnectionConfiguration `json:"googleCloud,omitempty"`
    Aws             *MsgAWSCloudConnectionDetails `json:"aws,omitempty"`
    Azure           *MsgAzureCloudConnectionConfiguration `json:"azure,omitempty"`
}

type MsgGCPCloudConnectionConfiguration struct {
    Projects[]              MsgCloudAccountSet `json:"projects,omitempty"`
    DiscoverAllProjects     *bool `json:"discoverAllProjects,omitempty"`
    ServiceAccount          *string `json:"serviceAccount,omitempty"`
}

type MsgAWSCloudConnectionDetails struct {
    Regions                       *string `json:"regions,omitempty"`
    OrganizationConfiguration     *MsgAWSCloudConnectionOrganizationConfiguration `json:"organizationConfiguration,omitempty"`
    IamRoleAccountId              *string `json:"iamRoleAccountId,omitempty"`
    OrganizationDetails           *MsgAWSOrganizationDetails `json:"organizationDetails,omitempty"`
}

type MsgAWSCloudConnectionOrganizationConfiguration struct {
    OwnerDetectionConfiguration     *MsgAWSCloudConnectionOwnerDiscoveryConfiguration `json:"ownerDetectionConfiguration,omitempty"`
    EnableOwnerDetection            *bool `json:"enableOwnerDetection,omitempty"`
    Content                         *MsgAWSCloudConnectionOrganizationContent `json:"content,omitempty"`
}

type MsgAWSCloudConnectionOwnerDiscoveryConfiguration struct {
    IdentityCenterRegion     *string `json:"identityCenterRegion,omitempty"`
    OwnerPermissionSets[]    string `json:"ownerPermissionSets,omitempty"`
}

type MsgAWSCloudConnectionOrganizationContent struct {
    DiscoverAllAccounts     *bool `json:"discoverAllAccounts,omitempty"`
    Accounts[]              MsgCloudAccountSet `json:"accounts,omitempty"`
}

type MsgAWSOrganizationDetails struct {
    OrganizationId         *string `json:"organizationId,omitempty"`
    OrganizationArn        *string `json:"organizationArn,omitempty"`
    MasterAccountId        *string `json:"masterAccountId,omitempty"`
    MasterAccountArn       *string `json:"masterAccountArn,omitempty"`
    MasterAccountEmail     *string `json:"masterAccountEmail,omitempty"`
}

type MsgAzureCloudConnectionConfiguration struct {
    Environment                 *string `json:"environment,omitempty"`
    Subscriptions[]             MsgCloudAccountSet `json:"subscriptions,omitempty"`
    TenantName                  *string `json:"tenantName,omitempty"`
    TenantId                    *string `json:"tenantId,omitempty"`
    DiscoverAllSubscription     *bool `json:"discoverAllSubscription,omitempty"`
    IsCustomConfig              *bool `json:"isCustomConfig,omitempty"`
}

type MsgDiscoveryOperationDetails struct {
    EndTime     *int64 `json:"endTime,omitempty"`
    Errors[]    string `json:"errors,omitempty"`
}

type MsgCloudAccountDetailsSet struct {
    Name             *string `json:"name,omitempty"`
    Id               *string `json:"id,omitempty"`
    Uuid             *string `json:"uuid,omitempty"`
    Email            *string `json:"email,omitempty"`
    CredentialId     *int `json:"credentialId,omitempty"`
    Errors[]         string `json:"errors,omitempty"`
    Status           *string `json:"status,omitempty"`
}

type MsgUpdateCloudConnectionRequest struct {
    Credentials                    *MsgCloudConnectionCredentialsInfo `json:"credentials,omitempty"`
    DisplayName                    *string `json:"displayName,omitempty"`
    CloudSpecificConfiguration     *MsgCloudSpecificCloudConnectionConfiguration `json:"cloudSpecificConfiguration,omitempty"`
    AccessNodes[]                  MsgAccessNodeItemSet `json:"accessNodes,omitempty"`
}

type MsgCloudSpecificCloudConnectionConfiguration struct {
    GoogleCloud     *MsgGCPCloudConnectionConfiguration `json:"googleCloud,omitempty"`
    Aws             *MsgAWSCloudConnectionConfiguration `json:"aws,omitempty"`
    Azure           *MsgAzureCloudConnectionConfiguration `json:"azure,omitempty"`
}

type MsgAWSCloudConnectionConfiguration struct {
    Regions                       *string `json:"regions,omitempty"`
    OrganizationConfiguration     *MsgAWSCloudConnectionOrganizationConfiguration `json:"organizationConfiguration,omitempty"`
    IamRoleAccountId              *string `json:"iamRoleAccountId,omitempty"`
}

type MsgCreateCloudConnectionRequest struct {
    Credentials                    *MsgCloudConnectionCredentialsInfo `json:"credentials,omitempty"`
    CloudType                      *string `json:"cloudType,omitempty"`
    CloudSpecificConfiguration     *MsgCloudSpecificCloudConnectionConfiguration `json:"cloudSpecificConfiguration,omitempty"`
    StartDiscoveryJob              *bool `json:"startDiscoveryJob,omitempty"`
    Name                           *string `json:"name,omitempty"`
    AccessNodes[]                  MsgAccessNodeItemSet `json:"accessNodes,omitempty"`
    ConnectionType                 *string `json:"connectionType,omitempty"`
    EnableDiscovery                *bool `json:"enableDiscovery,omitempty"`
}

type MsgCreateCloudConnectionResponse struct {
    CloudDiscoveryJobId     *int `json:"cloudDiscoveryJobId,omitempty"`
    Name                    *string `json:"name,omitempty"`
    Id                      *int `json:"id,omitempty"`
    Error                   *MsgGenericResp `json:"error,omitempty"`
}

type MsgGetVMGroupResponse struct {
    Summary                   *MsgvmGroupDetailsSummary `json:"summary,omitempty"`
    ActivityControl           *MsgActivityControlOptions `json:"activityControl,omitempty"`
    Settings                  *MsgvmGroupSettings `json:"settings,omitempty"`
    AccessNodeList            *MsgaccessNodeListModel `json:"accessNodeList,omitempty"`
    CreationTime              *int `json:"creationTime,omitempty"`
    DiskFilters[]             MsgvmDiskFilterPropSet `json:"diskFilters,omitempty"`
    VmBackupInfo              *MsgvmBackupInfo `json:"vmBackupInfo,omitempty"`
    SecurityAssociations[]    MsgSecurityAssocSet `json:"securityAssociations,omitempty"`
    Filters[]                 MsgvmContentSet `json:"filters,omitempty"`
    Content[]                 MsgvmContentSet `json:"content,omitempty"`
    LastBackup                *MsgLastBackupJobInfo `json:"lastBackup,omitempty"`
    CommonProperties          *MsgVMGroupCommonProperties `json:"commonProperties,omitempty"`
    SnapshotManagement        *MsgsnapCopyInfo `json:"snapshotManagement,omitempty"`
    Name                      *string `json:"name,omitempty"`
    Id                        *int `json:"id,omitempty"`
    ApplicationValidation     *MsgvmAppValidation `json:"applicationValidation,omitempty"`
    Status                    *int `json:"status,omitempty"`
    MeditechSystems           *MsgmeditechPropResp `json:"meditechSystems,omitempty"`
}

type MsgvmGroupDetailsSummary struct {
    LastBackupSize           *int64 `json:"lastBackupSize,omitempty"`
    IsDefaultVMGroup         *bool `json:"isDefaultVMGroup,omitempty"`
    HypervisorName           *string `json:"hypervisorName,omitempty"`
    BackupActivityStatus     *string `json:"backupActivityStatus,omitempty"`
    NextBackupTime           *int `json:"nextBackupTime,omitempty"`
    ReplicationGroup         *MsgIdName `json:"replicationGroup,omitempty"`
    TimeZone                 *MsgIdName `json:"timeZone,omitempty"`
    Region                   *MsgRegionInfo `json:"region,omitempty"`
    Plan                     *MsgIdName `json:"plan,omitempty"`
    LastBackupTime           *int `json:"lastBackupTime,omitempty"`
}

type MsgvmGroupSettings struct {
    EncryptionFlag                            *string `json:"encryptionFlag,omitempty"`
    UseBackupsetDiskFilters                   *bool `json:"useBackupsetDiskFilters,omitempty"`
    QuiesceGuestFileSystemAndApplications     *bool `json:"quiesceGuestFileSystemAndApplications,omitempty"`
    CollectFileDetailsforGranularRecovery     *bool `json:"collectFileDetailsforGranularRecovery,omitempty"`
    SnapshotStorageType                       *string `json:"snapshotStorageType,omitempty"`
    JobStartTime                              *int `json:"jobStartTime,omitempty"`
    CustomSnapshotResourceGroup               *string `json:"customSnapshotResourceGroup,omitempty"`
    RegionalSnapshot                          *bool `json:"regionalSnapshot,omitempty"`
    VmBackupType                              *string `json:"vmBackupType,omitempty"`
    IsVMGroupDiskFiltersIncluded              *bool `json:"isVMGroupDiskFiltersIncluded,omitempty"`
    AllowEmptySubclient                       *bool `json:"allowEmptySubclient,omitempty"`
    DatastoreFreespaceRequired                *int `json:"datastoreFreespaceRequired,omitempty"`
    CollectFileDetailsFromSnapshotCopy        *bool `json:"collectFileDetailsFromSnapshotCopy,omitempty"`
    CrossAccount                              *MsgAmazonCrossAccount `json:"crossAccount,omitempty"`
    CanChangeEncryptionSetting                *bool `json:"canChangeEncryptionSetting,omitempty"`
    AutoDetectVMOwner                         *bool `json:"autoDetectVMOwner,omitempty"`
    NoOfReaders                               *int `json:"noOfReaders,omitempty"`
    UseChangedBlockTrackingOnVM               *bool `json:"useChangedBlockTrackingOnVM,omitempty"`
    IsSnapshotV2                              *bool `json:"isSnapshotV2,omitempty"`
    UseVMCheckpointSetting                    *bool `json:"useVMCheckpointSetting,omitempty"`
    ApplicationCredentials                    *MsgapplicationCredentialInfo `json:"applicationCredentials,omitempty"`
    GuestCredentials                          *MsgguestCredentialInfo `json:"guestCredentials,omitempty"`
    SoftwareCompression                       *string `json:"softwareCompression,omitempty"`
    DatastoreFreespaceCheck                   *bool `json:"datastoreFreespaceCheck,omitempty"`
    CustomSnapshotTags[]                      MsgresourceTagSet `json:"customSnapshotTags,omitempty"`
    IsApplicationAware                        *bool `json:"isApplicationAware,omitempty"`
    TransportMode                             *string `json:"transportMode,omitempty"`
}

type MsgAmazonCrossAccount struct {
    ShareOnly              *bool `json:"shareOnly,omitempty"`
    FullCopy               *bool `json:"fullCopy,omitempty"`
    DestinationAccount     *MsgIdName `json:"destinationAccount,omitempty"`
}

type MsgapplicationCredentialInfo struct {
    SavedCredentials     *MsgIdName `json:"savedCredentials,omitempty"`
}

type MsgresourceTagSet struct {
    Name      *string `json:"name,omitempty"`
    Value     *string `json:"value,omitempty"`
}

type MsgvmDiskFilterPropSet struct {
    Rules[]       MsgvmDiskFilterSet `json:"rules,omitempty"`
    Overwrite     *bool `json:"overwrite,omitempty"`
}

type MsgvmDiskFilterSet struct {
    Condition             *string `json:"condition,omitempty"`
    VmName                *string `json:"vmName,omitempty"`
    Children[]            Msg_vmDiskFilterSet `json:"children,omitempty"`
    Name                  *string `json:"name,omitempty"`
    FilterSubResource     *bool `json:"filterSubResource,omitempty"`
    FilterType            *string `json:"filterType,omitempty"`
    Overwrite             *bool `json:"overwrite,omitempty"`
    Value                 *string `json:"value,omitempty"`
    VmGuid                *string `json:"vmGuid,omitempty"`
}

type Msg_vmDiskFilterSet struct {
    Condition             *string `json:"condition,omitempty"`
    VmName                *string `json:"vmName,omitempty"`
    Name                  *string `json:"name,omitempty"`
    FilterSubResource     *bool `json:"filterSubResource,omitempty"`
    FilterType            *string `json:"filterType,omitempty"`
    Overwrite             *bool `json:"overwrite,omitempty"`
    Value                 *string `json:"value,omitempty"`
    VmGuid                *string `json:"vmGuid,omitempty"`
}

type MsgvmContentSet struct {
    RuleGroups[]   MsgRuleGroupContentSet `json:"ruleGroups,omitempty"`
    Overwrite      *bool `json:"overwrite,omitempty"`
}

type MsgVMGroupCommonProperties struct {
    DataBackupStoragePolicy        *MsgIdName `json:"dataBackupStoragePolicy,omitempty"`
    IsDeletedHypervisor            *bool `json:"isDeletedHypervisor,omitempty"`
    Instance                       *MsgIdName `json:"instance,omitempty"`
    IsProtectionGroupGenerated     *bool `json:"isProtectionGroupGenerated,omitempty"`
    Backupset                      *MsgIdName `json:"backupset,omitempty"`
    IsIndexingV2                   *bool `json:"isIndexingV2,omitempty"`
    HypervisorType                 *string `json:"hypervisorType,omitempty"`
    IndexingInfo                   *MsgindexingInfo `json:"indexingInfo,omitempty"`
    IsHypervisorDeconfigured       *bool `json:"isHypervisorDeconfigured,omitempty"`
    IDataAgent                     *MsgIdName `json:"iDataAgent,omitempty"`
    IsETCDSubclient                *bool `json:"isETCDSubclient,omitempty"`
    Hypervisor                     *MsgIdName `json:"hypervisor,omitempty"`
    ShowFullBackupLevel            *bool `json:"showFullBackupLevel,omitempty"`
}

type MsgindexingInfo struct {
    Message     *string `json:"message,omitempty"`
    Status      *string `json:"status,omitempty"`
}

type MsgsnapCopyInfo struct {
    UseSeparateProxyForSnapToTape     *bool `json:"useSeparateProxyForSnapToTape,omitempty"`
    SnapEngine                        *MsgIdName `json:"snapEngine,omitempty"`
    IsIndependentDisksEnabled         *bool `json:"isIndependentDisksEnabled,omitempty"`
    BackupCopyInterface               *string `json:"backupCopyInterface,omitempty"`
    EnableHardwareSnapshot            *bool `json:"enableHardwareSnapshot,omitempty"`
    SnapMountProxy                    *MsgIdName `json:"snapMountProxy,omitempty"`
    VmApplicationUserName             *string `json:"vmApplicationUserName,omitempty"`
    SnapMountESXHost                  *string `json:"snapMountESXHost,omitempty"`
    IsRawDeviceMapsEnabled            *bool `json:"isRawDeviceMapsEnabled,omitempty"`
}

type MsgvmAppValidation struct {
    RecoveryTarget              *MsgIdName `json:"recoveryTarget,omitempty"`
    Schedule                    *MsgValidationScheduleObject `json:"schedule,omitempty"`
    MaximumNoOfThreads          *int `json:"maximumNoOfThreads,omitempty"`
    GuestCredentials            *MsgguestCredentialInfo `json:"guestCredentials,omitempty"`
    KeepValidatedVMsRunning     *bool `json:"keepValidatedVMsRunning,omitempty"`
    ValidateVMBackups           *bool `json:"validateVMBackups,omitempty"`
    UseSourceVmESXToMount       *bool `json:"useSourceVmESXToMount,omitempty"`
    CustomValidationScript      *MsgappValidationScript `json:"customValidationScript,omitempty"`
    Copy                        *MsgAppValidationSourceCopy `json:"copy,omitempty"`
}

type MsgValidationScheduleObject struct {
    IsScheduleEnabled     *bool `json:"isScheduleEnabled,omitempty"`
    Description           *string `json:"description,omitempty"`
    Id                    *int `json:"id,omitempty"`
    TaskId                *int `json:"taskId,omitempty"`
}

type MsgappValidationScript struct {
    Windows     *MsgValidationScript `json:"windows,omitempty"`
    Unix        *MsgValidationScript `json:"unix,omitempty"`
}

type MsgValidationScript struct {
    Path                    *string `json:"path,omitempty"`
    UNCCredentials          *MsgUserNamePassword `json:"UNCCredentials,omitempty"`
    UNCSavedCredentials     *MsgIdName `json:"UNCSavedCredentials,omitempty"`
    Arguments               *string `json:"arguments,omitempty"`
    IsDisabled              *bool `json:"isDisabled,omitempty"`
    IsLocal                 *bool `json:"isLocal,omitempty"`
}

type MsgAppValidationSourceCopy struct {
    CopyPrecedence        *int `json:"copyPrecedence,omitempty"`
    IsSnapCopy            *bool `json:"isSnapCopy,omitempty"`
    Name                  *string `json:"name,omitempty"`
    Id                    *int `json:"id,omitempty"`
    IsActive              *bool `json:"isActive,omitempty"`
    BackupDestination     *MsgIdName `json:"backupDestination,omitempty"`
}

type MsgmeditechPropResp struct {
    SystemName       *string `json:"systemName,omitempty"`
    ListenerIP       *string `json:"listenerIP,omitempty"`
    UserAccount      *MsgUserNamePassword `json:"userAccount,omitempty"`
    ListenerPort     *int `json:"listenerPort,omitempty"`
    MBFtimeout       *int `json:"MBFtimeout,omitempty"`
}

type MsgDeleteVMGroupResponse struct {
    ErrorCode     *int `json:"errorCode,omitempty"`
    Entity        *MsgvmgroupdeleteEntityResponse `json:"entity,omitempty"`
}

type MsgvmgroupdeleteEntityResponse struct {
    SubclientId       *int `json:"subclientId,omitempty"`
    InstanceName      *string `json:"instanceName,omitempty"`
    ClientName        *string `json:"clientName,omitempty"`
    AppName           *string `json:"appName,omitempty"`
    BackupsetName     *string `json:"backupsetName,omitempty"`
    SubclientName     *string `json:"subclientName,omitempty"`
}

type MsgUpdateVMGroupRequest struct {
    ActivityControl           *MsgActivityControlOptions `json:"activityControl,omitempty"`
    Settings                  *MsgvmGroupSettings `json:"settings,omitempty"`
    DiskFilters               *MsgvmDiskFilterProp `json:"diskFilters,omitempty"`
    SecurityAssociations[]    MsgSecurityAssocSet `json:"securityAssociations,omitempty"`
    TimeZone                  *MsgIdName `json:"timeZone,omitempty"`
    Storage                   *MsgIdName `json:"storage,omitempty"`
    Filters                   *MsgvmContent `json:"filters,omitempty"`
    AccessNode[]              MsgaccessNodeModelSet `json:"accessNode,omitempty"`
    Content                   *MsgvmContent `json:"content,omitempty"`
    SnapshotManagement        *MsgsnapCopyInfo `json:"snapshotManagement,omitempty"`
    EnableFileIndexing        *bool `json:"enableFileIndexing,omitempty"`
    NewName                   *string `json:"newName,omitempty"`
    Name                      *string `json:"name,omitempty"`
    ApplicationValidation     *MsgvmAppValidation `json:"applicationValidation,omitempty"`
    Plan                      *MsgIdName `json:"plan,omitempty"`
    RemovePlanAssociation     *bool `json:"removePlanAssociation,omitempty"`
    MeditechSystems           *MsgmeditechPropResp `json:"meditechSystems,omitempty"`
}

type MsgvmDiskFilterProp struct {
    Rules[]       MsgvmDiskFilterSet `json:"rules,omitempty"`
    Overwrite     *bool `json:"overwrite,omitempty"`
}

type MsgvmContent struct {
    RuleGroups[]   MsgRuleGroupContentSet `json:"ruleGroups,omitempty"`
    Overwrite      *bool `json:"overwrite,omitempty"`
}

type MsgUpdateVMGroupResponse struct {
    Response           []MsgUpdateVMGroupResult `json:"response,omitempty"`
    WarningCode        *int `json:"warningCode,omitempty"`
    ErrorMessage       *string `json:"errorMessage,omitempty"`
    ErrorCode          *int `json:"errorCode,omitempty"`
    WarningMessage     *string `json:"warningMessage,omitempty"`
}

type MsgUpdateVMGroupResult struct {
    ErrorCode      *int `json:"errorCode,omitempty"`
    ErrorMessage   *string `json:"errorMessage,omitempty"`
    WarningCode    *int `json:"warningCode,omitempty"`
    WarningMessage *string `json:"warningMessage,omitempty"`
}

// v5/VmGroup – Create structs (matches CreateV5VmGroup YAML spec)

type MsgVirtualMachineContentV5Set struct {
    GuestCredentialAssocId     *int                     `json:"guestCredentialAssocId,omitempty"`
    GuestCredentials           *MsgVMGuestCredentials   `json:"guestCredentials,omitempty"`
    Name                       *string                  `json:"name,omitempty"`
    GUID                       *string                  `json:"GUID,omitempty"`
    Description                *string                  `json:"description,omitempty"`
    Type                       *string                  `json:"type,omitempty"`
    ExistingCredential         *MsgVMExistingCredential `json:"existingCredential,omitempty"`
}

type MsgVmContentV5 struct {
    RuleGroups[]      MsgRuleGroupContentSet         `json:"ruleGroups,omitempty"`
    VirtualMachines[] MsgVirtualMachineContentV5Set  `json:"virtualMachines,omitempty"`
    Overwrite         *bool                          `json:"overwrite,omitempty"`
}

type MsgCreateVMGroupV5Request struct {
    Meditech          *MsgmeditechPropResp `json:"Meditech,omitempty"`
    Hypervisor        *MsgIdName           `json:"Hypervisor,omitempty"`
    Name              *string              `json:"name,omitempty"`
    Storage           *MsgIdName           `json:"storage,omitempty"`
    EnableIntellisnap *bool                `json:"enableIntellisnap,omitempty"`
    Plan              *MsgIdName           `json:"plan,omitempty"`
    Content           *MsgVmContentV5      `json:"content,omitempty"`
}

type MsgCreateVMGroupV5Response struct {
    SubclientId    *int    `json:"subclientId,omitempty"`
    WarningCode    *int    `json:"warningCode,omitempty"`
    ErrorMessage   *string `json:"errorMessage,omitempty"`
    ErrorCode      *int    `json:"errorCode,omitempty"`
    WarningMessage *string `json:"warningMessage,omitempty"`
}
