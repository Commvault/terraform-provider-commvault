package commvault

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"terraform-provider-commvault/commvault/handler"

	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
)

func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"web_service_url": {
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: schema.EnvDefaultFunc("CV_CSIP", os.Getenv("CV_CSIP")),
				Description: "Specifies the Web Server URL of the commserver for performing Terraform Operations.",
			},
			"user_name": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("CV_USERNAME", os.Getenv("CV_USERNAME")),
				Description: "Specifies the User name used for authentication to Web Server",
			},
			"password": {
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("CV_PASSWORD", os.Getenv("CV_PASSWORD")),
				Description: "Specifies the Password for the user name to authentication to Web Server.",
			},
			"secured": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Specifies if the connection should be secured https or non secured http",
			},
			"api_token": {
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				Description: "Bootstrap token for initial /V4/AccessToken call. Used to re-create the access token on renewal.",
			},
			"logging": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "",
			},
			"ignore_cert": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "ignore certificate warnings",
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"commvault_plan":                         resourcePlan(),
			"commvault_user":                         resourceUser(),
			"commvault_login":                        resourceLogin(),
			"commvault_vm_group":                     resourceVMGroup(),
			"commvault_vmware_hypervisor":            resourceVMWareHypervisor(),
			"commvault_amazon_hypervisor":            resourceAmazonHypervisor(),
			"commvault_azure_hypervisor":             resourceAzureHypervisor(),
			"commvault_plan_to_vm":                   resourceAssociateVMToPlan(),
			"commvault_company":                      resourceCompany(),
			"commvault_disk_storage":                 resourceDiskStorage(),
			"commvault_aws_storage":                  resourceAWSStorage(),
			"commvault_azure_storage":                resourceAzureStorage(),
			"commvault_google_storage":               resourceGoogleStorage(),
			"commvault_install_ma":                   resourceInstallMA(),
			"commvault_security_association":         securityAssociation(),
			"commvault_security_association_v2":      securityAssociation_v2(),
			"commvault_storage_cloud_accesspath":     resourceStorage_Cloud_AccessPath(),
			"commvault_servergroup":                  resourceServerGroup(),
			"commvault_user_v2":                      resourceUser_V2(),
			"commvault_azureprotectiongroup":         resourceAzureProtectionGroup(),
			"commvault_credential_azure":             resourceCredential_Azure(),
			"commvault_storage_cloud_bucket_s3":      resourceStorage_Cloud_Bucket_S3(),
			"commvault_storage_cloud_s3":             resourceStorage_Cloud_S3(),
			"commvault_kubernetes_cluster":           resourceKubernetes_Cluster(),
			"commvault_hypervisor_azure":             resourceHypervisor_Azure(),
			"commvault_usergroup":                    resourceUserGroup(),
			"commvault_credential_azurewithtenantid": resourceCredential_AzureWithTenantId(),
			"commvault_awsprotectiongroup":           resourceAWSProtectionGroup(),
			"commvault_storage_disk":                 resourceStorage_Disk(),
			"commvault_storage_cloud_azure":          resourceStorage_Cloud_Azure(),
			"commvault_credential_aws":               resourceCredential_AWS(),
			"commvault_plan_v2":                      resourceplan_v2(),
			"commvault_blackoutwindow":               resourceBlackoutWindow(),
			"commvault_storage_disk_backup_location": resourceStorage_Disk_Backup_Location(),
			"commvault_plan_server":                  resourcePlan_Server(),
			"commvault_storage_container_azure":      resourceStorage_Cloud_Bucket_Azure(),
			"commvault_replicationgroup_amazon":      resourceReplicationGroup_Amazon(),
			"commvault_replicationgroup_azure":       resourceReplicationGroup_Azure(),
			"commvault_hypervisor_aws":               resourceHypervisor_AWS(),
			"commvault_role":                         resourceRole(),
			"commvault_plan_backupdestination":       resourcePlan_BackupDestination(),
			"commvault_disk_accesspath":              resourceDisk_AccessPath(),
			"commvault_kubernetes_appgroup":          resourceKubernetes_Appgroup(),
			"commvault_networktopology":              resourceNetworkTopology(),
			"commvault_region":                       resourceRegion(),
			"commvault_cloudconnection":              resourceCloudConnection(),
			"commvault_vmgroup_v2":                   resourceVMGroup_V2(),
			"commvault_credential_awswithrolearn":    resourceCredential_AWSWithRoleArn(),
			"commvault_oracle_instance":              resourceOracleInstance(),
			"commvault_oracle_subclient":             resourceOracleSubclient(),
			"commvault_oracle_install_agent":         resourceOracleInstallAgent(),
			"commvault_oracle_backup":                resourceOracleBackup(),
			"commvault_oracle_restore":               resourceOracleRestore(),
			"commvault_s3_object_storage":            resourceS3ObjectStorage(),
			"commvault_s3_object_storage_subclient":  resourceS3ObjectStorageSubclient(),
			"commvault_rds_instance":                 resourceRDSInstance(),
			"commvault_rds_instance_group":           resourceRDSInstanceGroup(),
			"commvault_cloud_instance_deconfigure":   resourceCloudInstanceDeconfigure(),
		},
		DataSourcesMap: map[string]*schema.Resource{
			"commvault_user":                    datasourceUser(),
			"commvault_usergroup":               datasourceUserGroup(),
			"commvault_credential":              datasourceCredential(),
			"commvault_client":                  datasourceClient(),
			"commvault_clientgroup":             datasourceClientGroup(),
			"commvault_company":                 datasourceCompany(),
			"commvault_plan":                    datasourcePlan(),
			"commvault_role":                    datasourceRole(),
			"commvault_storagepool":             datasourceStoragePool(),
			"commvault_timezone":                datasourceTimezone(),
			"commvault_region":                  datasourceRegion(),
			"commvault_permission":              datasourcePermissions(),
			"commvault_hyperscale":              datasourceHyperscale(),
			"commvault_kubernetes_applications": datasourceKubernetesApplications(),
			"commvault_kubernetes_labels":       datasourceKubernetesLabels(),
			"commvault_kubernetes_namespaces":   datasourceKubernetesNamespaces(), "commvault_kubernetes_storageclasses": datasourceKubernetesStorageClasses(),
			"commvault_kubernetes_volumes":   datasourceKubernetesVolumes(),
			"commvault_oracle_instance":      datasourceOracleInstance(),
			"commvault_oracle_subclient":     datasourceOracleSubclient(),
			"commvault_oracle_backup_pieces": datasourceOracleBackupPieces(),
			"commvault_oracle_rman_logs":     datasourceOracleRMANLogs(),
			"commvault_s3_object_storage": datasourceS3ObjectStorage(),
			"commvault_s3_object_storage_subclient": datasourceS3ObjectStorageSubclient(),
			"commvault_s3_object_storage_access_nodes": datasourceS3ObjectStorageAccessNodes(),
			"commvault_rds_instance": datasourceRDSInstance(),
			"commvault_rds_instance_group": datasourceRDSInstanceGroup(),
		},
		ConfigureFunc: providerConfigure,
	}
}

func providerConfigure(data *schema.ResourceData) (i interface{}, err error) {
	cvUrl := data.Get("web_service_url").(string)
	username := data.Get("user_name").(string)
	password := data.Get("password").(string)
	api_token := data.Get("api_token").(string)
	logging := data.Get("logging").(bool)
	ignore_cert := data.Get("ignore_cert").(bool)

	os.Setenv("CV_CSIP", cvUrl)
	os.Setenv("CV_USERNAME", username)
	os.Setenv("CV_PASSWORD", password)
	os.Setenv("CV_LOGGING", strconv.FormatBool(logging))
	os.Setenv("IGNORE_CERT", strconv.FormatBool(ignore_cert))

	if api_token == "" && os.Getenv("CV_TER_TOKEN") == "" && os.Getenv("CV_TER_PASSWORD") == "" && (username == "" || password == "") {
		return nil, fmt.Errorf("authentication requires either api_token or both user_name and password")
	}

	if api_token != "" {
		os.Setenv("CV_BOOTSTRAP_TOKEN", api_token)
		if tokenErr := handler.CreateAccessTokenWithBootstrapToken(api_token); tokenErr != nil {
			if strings.Contains(tokenErr.Error(), "Access token creation not allowed using another access token") {
				// The supplied api_token is already an access token; use it directly.
				os.Setenv("AuthToken", api_token)
			} else {
				return nil, tokenErr
			}
		}
	} else if os.Getenv("CV_TER_TOKEN") != "" {
		os.Setenv("AuthToken", os.Getenv("CV_TER_TOKEN"))
		os.Setenv("CV_BOOTSTRAP_TOKEN", "")
	} else if os.Getenv("CV_TER_PASSWORD") != "" {
		if err := handler.LoginWithProviderCredentials(username, os.Getenv("CV_TER_PASSWORD")); err != nil {
			return nil, err
		}
		os.Setenv("CV_BOOTSTRAP_TOKEN", "")
	} else {
		if err := handler.LoginWithProviderCredentials(username, password); err != nil {
			return nil, err
		}
		os.Setenv("CV_BOOTSTRAP_TOKEN", "")
	}

	if data.Get("company") != nil {
		company_name := data.Get("company").(string)
		os.Setenv("COMPANY_NAME", company_name)

		resp, _ := handler.CvCompanyIdByName(company_name)
		if resp.Providers != nil && len(resp.Providers) > 0 && resp.Providers[0].ShortName.Id > 0 {
			os.Setenv("COMPANY_ID", strconv.Itoa(resp.Providers[0].ShortName.Id))
		} else {
			panic("unknown company [" + company_name + "]")
		}
	} else {
		os.Setenv("COMPANY_ID", "0")
	}

	return i, nil
}
