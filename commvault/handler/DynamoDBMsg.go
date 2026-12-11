package handler

import (
	"encoding/json"
)

// ---------------------------------------------------------------------------
// Shared helper types
// ---------------------------------------------------------------------------

// MsgDynamoDBPlanEntity holds the plan identifier used in instance and subclient
// create/modify payloads.
type MsgDynamoDBPlanEntity struct {
	PlanId   *int    `json:"planId,omitempty"`
	PlanName *string `json:"planName,omitempty"`
	PlanType *int    `json:"planType,omitempty"`
}

// MsgDynamoDBCredentials holds the credential information for the cloud account.
type MsgDynamoDBCredentials struct {
	CredentialId   *int    `json:"credentialId,omitempty"`
	CredentialName *string `json:"credentialName,omitempty"`
}

// MsgDynamoDBAmazonInstanceInfo holds IAM-role and other Amazon-specific info.
type MsgDynamoDBAmazonInstanceInfo struct {
	UseIamRole *bool `json:"useIamRole,omitempty"`
}

// MsgDynamoDBAccessNodeClient holds the access-node client entity.
// _type_ can be a string enum ("CLIENT_ENTITY", "CLIENTGROUP_ENTITY") or the
// legacy integer 3; we normalise using cloudNamedEnum on unmarshal.
type MsgDynamoDBAccessNodeClient struct {
	ClientId   *int    `json:"clientId,omitempty"`
	ClientName *string `json:"clientName,omitempty"`
	Type       *string `json:"_type_,omitempty"`
}

// UnmarshalJSON normalises the _type_ field (integer 3 -> "CLIENT_ENTITY").
func (m *MsgDynamoDBAccessNodeClient) UnmarshalJSON(data []byte) error {
	type alias MsgDynamoDBAccessNodeClient
	var raw struct {
		*alias
		Type json.RawMessage `json:"_type_"`
	}
	raw.alias = (*alias)(m)
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	var err error
	m.Type, err = cloudNamedEnum(raw.Type, map[string]string{
		"3": "CLIENT_ENTITY",
		"4": "CLIENTGROUP_ENTITY",
	})
	return err
}

// MsgDynamoDBMemberServer wraps a single access-node client.
type MsgDynamoDBMemberServer struct {
	Client *MsgDynamoDBAccessNodeClient `json:"client,omitempty"`
}

// MsgDynamoDBAccessNodes holds the list of member servers.
type MsgDynamoDBAccessNodes struct {
	MemberServers []MsgDynamoDBMemberServer `json:"memberServers"`
}

// MsgDynamoDBGeneralCloudProperties holds general cloud configuration.
type MsgDynamoDBGeneralCloudProperties struct {
	Credentials        *MsgDynamoDBCredentials        `json:"credentials,omitempty"`
	RegionEndPoints    *string                        `json:"regionEndPoints,omitempty"`
	AccessNodes        *MsgDynamoDBAccessNodes        `json:"accessNodes,omitempty"`
	AmazonInstanceInfo *MsgDynamoDBAmazonInstanceInfo `json:"amazonInstanceInfo,omitempty"`
}

// MsgDynamoDBCloudAppsInstance holds cloud-apps instance properties.
type MsgDynamoDBCloudAppsInstance struct {
	InstanceType           interface{}                        `json:"instanceType,omitempty"`
	GeneralCloudProperties *MsgDynamoDBGeneralCloudProperties `json:"generalCloudProperties,omitempty"`
	CredentialType         *int                               `json:"credentialType,omitempty"`
}

// MsgDynamoDBInstance holds the core instance entity fields.
type MsgDynamoDBInstance struct {
	ClientName    *string `json:"clientName,omitempty"`
	InstanceName  *string `json:"instanceName,omitempty"`
	ClientId      *int    `json:"clientId,omitempty"`
	InstanceId    *int    `json:"instanceId,omitempty"`
	ApplicationId *int    `json:"applicationId,omitempty"`
	AppName       *string `json:"appName,omitempty"`
	SubclientId   *int    `json:"subclientId,omitempty"`
}

// ---------------------------------------------------------------------------
// Instance Create
// ---------------------------------------------------------------------------

// MsgCreateDynamoDBInstanceProperties wraps all instance properties for create.
type MsgCreateDynamoDBInstanceProperties struct {
	UseResourcePoolInfo *bool                         `json:"useResourcePoolInfo,omitempty"`
	Instance            *MsgDynamoDBInstance          `json:"instance,omitempty"`
	CloudAppsInstance   *MsgDynamoDBCloudAppsInstance `json:"cloudAppsInstance,omitempty"`
	PlanEntity          *MsgDynamoDBPlanEntity        `json:"planEntity,omitempty"`
}

// MsgCreateDynamoDBInstanceRequest is the top-level request body for POST /Instance.
type MsgCreateDynamoDBInstanceRequest struct {
	InstanceProperties *MsgCreateDynamoDBInstanceProperties `json:"instanceProperties,omitempty"`
}

// MsgCreateDynamoDBInstanceEntity is the entity returned on success.
type MsgCreateDynamoDBInstanceEntity struct {
	SubclientId  *int    `json:"subclientId,omitempty"`
	ClientId     *int    `json:"clientId,omitempty"`
	InstanceName *string `json:"instanceName,omitempty"`
	InstanceId   *int    `json:"instanceId,omitempty"`
}

// MsgCreateDynamoDBInstanceResponseBody is the inner "response" object.
type MsgCreateDynamoDBInstanceResponseBody struct {
	WarningCode    *int                             `json:"warningCode,omitempty"`
	ErrorCode      *int                             `json:"errorCode,omitempty"`
	WarningMessage *string                          `json:"warningMessage,omitempty"`
	Entity         *MsgCreateDynamoDBInstanceEntity `json:"entity,omitempty"`
}

// MsgCreateDynamoDBInstanceResponse is the top-level response for POST /Instance.
type MsgCreateDynamoDBInstanceResponse struct {
	ProcessingInstructionInfo *MsgProcessingInstructionInfo          `json:"processinginstructioninfo,omitempty"`
	Response                  *MsgCreateDynamoDBInstanceResponseBody `json:"response,omitempty"`
	ErrorCode                 *int                                   `json:"errorCode,omitempty"`
	ErrorMessage              *string                                `json:"errorMessage,omitempty"`
}

// ---------------------------------------------------------------------------
// Instance Read
// ---------------------------------------------------------------------------

// MsgDynamoDBCloudDBInstance holds the cloudDBInstance fields returned on read.
type MsgDynamoDBCloudDBInstance struct {
	OverRideAccessNode *bool                   `json:"overRideAccessNode,omitempty"`
	AccessNodes        *MsgDynamoDBAccessNodes `json:"accessNodes,omitempty"`
}

// MsgGetDynamoDBInstancePropertiesItem is one element of the instanceProperties array.
type MsgGetDynamoDBInstancePropertiesItem struct {
	Instance          *MsgDynamoDBInstance          `json:"instance,omitempty"`
	CloudAppsInstance *MsgDynamoDBCloudAppsInstance `json:"cloudAppsInstance,omitempty"`
	PlanEntity        *MsgDynamoDBPlanEntity        `json:"planEntity,omitempty"`
	CloudDBInstance   *MsgDynamoDBCloudDBInstance   `json:"cloudDBInstance,omitempty"`
}

// MsgGetDynamoDBInstancePropertiesResponse is the top-level response for GET /Instance/{id}.
type MsgGetDynamoDBInstancePropertiesResponse struct {
	InstanceProperties []MsgGetDynamoDBInstancePropertiesItem `json:"instanceProperties,omitempty"`
	ErrorCode          *int                                   `json:"errorCode,omitempty"`
	ErrorMessage       *string                                `json:"errorMessage,omitempty"`
}

// ---------------------------------------------------------------------------
// Instance Modify
// ---------------------------------------------------------------------------

// MsgModifyDynamoDBInstanceProperties wraps all instance properties for modify.
type MsgModifyDynamoDBInstanceProperties struct {
	Instance          *MsgDynamoDBInstance          `json:"instance,omitempty"`
	CloudAppsInstance *MsgDynamoDBCloudAppsInstance `json:"cloudAppsInstance,omitempty"`
	PlanEntity        *MsgDynamoDBPlanEntity        `json:"planEntity,omitempty"`
}

// MsgModifyDynamoDBInstanceRequest is the top-level request for POST /Instance/{id}.
type MsgModifyDynamoDBInstanceRequest struct {
	InstanceProperties *MsgModifyDynamoDBInstanceProperties `json:"instanceProperties,omitempty"`
}

// MsgModifyDynamoDBInstanceResponseItem is one element of the response array.
type MsgModifyDynamoDBInstanceResponseItem struct {
	WarningCode    *int                             `json:"warningCode,omitempty"`
	ErrorCode      *int                             `json:"errorCode,omitempty"`
	WarningMessage *string                          `json:"warningMessage,omitempty"`
	Entity         *MsgCreateDynamoDBInstanceEntity `json:"entity,omitempty"`
}

// MsgModifyDynamoDBInstanceResponse is the top-level response for POST /Instance/{id}.
type MsgModifyDynamoDBInstanceResponse struct {
	ProcessingInstructionInfo *MsgProcessingInstructionInfo           `json:"processinginstructioninfo,omitempty"`
	Response                  []MsgModifyDynamoDBInstanceResponseItem `json:"response,omitempty"`
}

// ---------------------------------------------------------------------------
// Instance Delete
// ---------------------------------------------------------------------------

// MsgDeleteDynamoDBInstanceResponseItem is one element of the delete response.
type MsgDeleteDynamoDBInstanceResponseItem struct {
	WarningCode    *int                             `json:"warningCode,omitempty"`
	ErrorCode      *int                             `json:"errorCode,omitempty"`
	WarningMessage *string                          `json:"warningMessage,omitempty"`
	Entity         *MsgCreateDynamoDBInstanceEntity `json:"entity,omitempty"`
}

// MsgDeleteDynamoDBInstanceResponse is the top-level response for DELETE /Instance/{id}.
type MsgDeleteDynamoDBInstanceResponse struct {
	ProcessingInstructionInfo *MsgProcessingInstructionInfo           `json:"processinginstructioninfo,omitempty"`
	Response                  []MsgDeleteDynamoDBInstanceResponseItem `json:"response,omitempty"`
}

// ---------------------------------------------------------------------------
// Subclient shared types
// ---------------------------------------------------------------------------

// MsgDynamoDBSubclientEntity holds the entity fields for subclient create.
type MsgDynamoDBSubclientEntity struct {
	ClientName    *string `json:"clientName,omitempty"`
	InstanceName  *string `json:"instanceName,omitempty"`
	DisplayName   *string `json:"displayName,omitempty"`
	InstanceId    *int    `json:"instanceId,omitempty"`
	InstanceGUID  *string `json:"instanceGUID,omitempty"`
	ClientId      *int    `json:"clientId,omitempty"`
	AppName       *string `json:"appName,omitempty"`
	ApplicationId *int    `json:"applicationId,omitempty"`
	BackupsetId   *int    `json:"backupsetId,omitempty"`
	SubclientId   *int    `json:"subclientId,omitempty"`
	SubclientName *string `json:"subclientName,omitempty"`
}

// MsgDynamoDBCommonProperties holds common subclient properties.
type MsgDynamoDBCommonProperties struct {
	NumberOfBackupStreams *int `json:"numberOfBackupStreams,omitempty"`
}

// MsgDynamoDBSubclient holds DynamoDB-specific subclient properties.
type MsgDynamoDBSubclient struct {
	TemporaryReadThroughput *int `json:"temporaryReadThroughput,omitempty"`
}

// MsgDynamoDBCloudAppsSubClientProp holds cloud-apps subclient properties.
type MsgDynamoDBCloudAppsSubClientProp struct {
	InstanceType      interface{}           `json:"instanceType,omitempty"`
	DynamoDBSubclient *MsgDynamoDBSubclient `json:"dynamoDBSubclient,omitempty"`
}

// MsgDynamoDBContentChild is one element of cloudDbContent.children.
type MsgDynamoDBContentChild struct {
	DisplayName      *string         `json:"displayName,omitempty"`
	Name             *string         `json:"name,omitempty"`
	Path             *string         `json:"path,omitempty"`
	Type             json.RawMessage `json:"type,omitempty"`
	AllOrAnyChildren *bool           `json:"allOrAnyChildren,omitempty"`
	Negation         *bool           `json:"negation,omitempty"`
}

// MsgDynamoDBCloudDbContent holds the content definition for a subclient.
type MsgDynamoDBCloudDbContent struct {
	Children []MsgDynamoDBContentChild `json:"children"`
}

// ---------------------------------------------------------------------------
// Subclient Create
// ---------------------------------------------------------------------------

// MsgCreateDynamoDBSubclientProperties wraps all subclient properties for create.
type MsgCreateDynamoDBSubclientProperties struct {
	SubClientEntity        *MsgDynamoDBSubclientEntity        `json:"subClientEntity,omitempty"`
	CommonProperties       *MsgDynamoDBCommonProperties       `json:"commonProperties,omitempty"`
	PlanEntity             *MsgDynamoDBPlanEntity             `json:"planEntity,omitempty"`
	ContentOperationType   *int                               `json:"contentOperationType,omitempty"`
	CloudAppsSubClientProp *MsgDynamoDBCloudAppsSubClientProp `json:"cloudAppsSubClientProp,omitempty"`
	CloudDbContent         *MsgDynamoDBCloudDbContent         `json:"cloudDbContent,omitempty"`
}

// MsgCreateDynamoDBSubclientRequest is the top-level request for POST /Subclient.
type MsgCreateDynamoDBSubclientRequest struct {
	SubClientProperties *MsgCreateDynamoDBSubclientProperties `json:"subClientProperties,omitempty"`
}

// MsgCreateDynamoDBSubclientEntity is the entity returned in the create response.
type MsgCreateDynamoDBSubclientEntity struct {
	SubclientId *int `json:"subclientId,omitempty"`
}

// MsgCreateDynamoDBSubclientResponseBody is the inner response object.
type MsgCreateDynamoDBSubclientResponseBody struct {
	WarningCode    *int                              `json:"warningCode,omitempty"`
	ErrorCode      *int                              `json:"errorCode,omitempty"`
	WarningMessage *string                           `json:"warningMessage,omitempty"`
	Entity         *MsgCreateDynamoDBSubclientEntity `json:"entity,omitempty"`
}

// MsgCreateDynamoDBSubclientResponse is the top-level response for POST /Subclient.
type MsgCreateDynamoDBSubclientResponse struct {
	ProcessingInstructionInfo *MsgProcessingInstructionInfo           `json:"processinginstructioninfo,omitempty"`
	Response                  *MsgCreateDynamoDBSubclientResponseBody `json:"response,omitempty"`
}

// ---------------------------------------------------------------------------
// Subclient List
// ---------------------------------------------------------------------------

// MsgDynamoDBSubclientListItem is one entry returned by GET /Subclient (list).
type MsgDynamoDBSubclientListItem struct {
	SubClientEntity        *MsgDynamoDBSubclientEntityRead    `json:"subClientEntity,omitempty"`
	PlanEntity             *MsgDynamoDBPlanEntity             `json:"planEntity,omitempty"`
	CloudAppsSubClientProp *MsgDynamoDBCloudAppsSubClientProp `json:"cloudAppsSubClientProp,omitempty"`
	CloudDbContent         *MsgDynamoDBCloudDbContent         `json:"cloudDbContent,omitempty"`
	CommonProperties       *MsgDynamoDBCommonProperties       `json:"commonProperties,omitempty"`
}

// MsgDynamoDBSubclientListResponse is the top-level response for GET /Subclient.
type MsgDynamoDBSubclientListResponse struct {
	FilterQueryCount    *int                           `json:"filterQueryCount,omitempty"`
	SubClientProperties []MsgDynamoDBSubclientListItem `json:"subClientProperties,omitempty"`
}

// ---------------------------------------------------------------------------
// Subclient Read
// ---------------------------------------------------------------------------

// MsgDynamoDBSubclientEntityRead holds the entity fields returned on subclient read.
type MsgDynamoDBSubclientEntityRead struct {
	ClientName    *string `json:"clientName,omitempty"`
	InstanceName  *string `json:"instanceName,omitempty"`
	DisplayName   *string `json:"displayName,omitempty"`
	BackupsetId   *int    `json:"backupsetId,omitempty"`
	InstanceId    *int    `json:"instanceId,omitempty"`
	SubclientId   *int    `json:"subclientId,omitempty"`
	ClientId      *int    `json:"clientId,omitempty"`
	AppName       *string `json:"appName,omitempty"`
	BackupsetName *string `json:"backupsetName,omitempty"`
	ApplicationId *int    `json:"applicationId,omitempty"`
	SubclientName *string `json:"subclientName,omitempty"`
}

// MsgGetDynamoDBSubclientPropertiesItem is one entry in the subClientProperties array.
type MsgGetDynamoDBSubclientPropertiesItem struct {
	SubClientEntity        *MsgDynamoDBSubclientEntityRead    `json:"subClientEntity,omitempty"`
	PlanEntity             *MsgDynamoDBPlanEntity             `json:"planEntity,omitempty"`
	CloudAppsSubClientProp *MsgDynamoDBCloudAppsSubClientProp `json:"cloudAppsSubClientProp,omitempty"`
	CloudDbContent         *MsgDynamoDBCloudDbContent         `json:"cloudDbContent,omitempty"`
	CommonProperties       *MsgDynamoDBCommonProperties       `json:"commonProperties,omitempty"`
}

// MsgGetDynamoDBSubclientPropertiesResponse is the top-level response for GET /Subclient/{id}.
type MsgGetDynamoDBSubclientPropertiesResponse struct {
	SubClientProperties []MsgGetDynamoDBSubclientPropertiesItem `json:"subClientProperties,omitempty"`
	ErrorCode           *int                                    `json:"errorCode,omitempty"`
	ErrorMessage        *string                                 `json:"errorMessage,omitempty"`
}

// ---------------------------------------------------------------------------
// Subclient Modify
// ---------------------------------------------------------------------------

// MsgModifyDynamoDBSubclientProperties wraps subclient properties for modify.
type MsgModifyDynamoDBSubclientProperties struct {
	CommonProperties       *MsgDynamoDBCommonProperties       `json:"commonProperties,omitempty"`
	CloudAppsSubClientProp *MsgDynamoDBCloudAppsSubClientProp `json:"cloudAppsSubClientProp,omitempty"`
	PlanEntity             *MsgDynamoDBPlanEntity             `json:"planEntity,omitempty"`
	ContentOperationType   *int                               `json:"contentOperationType,omitempty"`
	CloudDbContent         *MsgDynamoDBCloudDbContent         `json:"cloudDbContent,omitempty"`
}

// MsgModifyDynamoDBSubclientRequest is the top-level request for POST /Subclient/{id}.
type MsgModifyDynamoDBSubclientRequest struct {
	SubClientProperties *MsgModifyDynamoDBSubclientProperties `json:"subClientProperties,omitempty"`
}

// MsgModifyDynamoDBSubclientResponseBody is the inner response object.
type MsgModifyDynamoDBSubclientResponseBody struct {
	WarningCode    *int                              `json:"warningCode,omitempty"`
	ErrorCode      *int                              `json:"errorCode,omitempty"`
	WarningMessage *string                           `json:"warningMessage,omitempty"`
	Entity         *MsgCreateDynamoDBSubclientEntity `json:"entity,omitempty"`
}

// MsgModifyDynamoDBSubclientResponse is the top-level response for POST /Subclient/{id}.
type MsgModifyDynamoDBSubclientResponse struct {
	ProcessingInstructionInfo *MsgProcessingInstructionInfo            `json:"processinginstructioninfo,omitempty"`
	Response                  []MsgModifyDynamoDBSubclientResponseBody `json:"response,omitempty"`
}

// ---------------------------------------------------------------------------
// Subclient Delete
// ---------------------------------------------------------------------------

// MsgDeleteDynamoDBSubclientResponseItem is one entry in the delete response.
type MsgDeleteDynamoDBSubclientResponseItem struct {
	ErrorCode *int `json:"errorCode,omitempty"`
}

// MsgDeleteDynamoDBSubclientResponse is the top-level response for DELETE /Subclient/{id}.
type MsgDeleteDynamoDBSubclientResponse struct {
	ProcessingInstructionInfo *MsgProcessingInstructionInfo            `json:"processinginstructioninfo,omitempty"`
	Response                  []MsgDeleteDynamoDBSubclientResponseItem `json:"response,omitempty"`
}
