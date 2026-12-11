package test

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/terraform"
)

// ---------------------------------------------------------------------------
// Environment variable names for DynamoDB instance acceptance tests.
// ---------------------------------------------------------------------------
const (
	envDynamoDBClientName     = "TF_VAR_dynamodb_client_name"
	envDynamoDBPlanID         = "TF_VAR_dynamodb_plan_id"
	envDynamoDBAccessNodeID   = "TF_VAR_dynamodb_access_node_id"
	envDynamoDBAccessNodeName = "TF_VAR_dynamodb_access_node_name"
	envDynamoDBCredentialName = "TF_VAR_dynamodb_credential_name"
)

// testDynamoDBInstancePreCheck requires TF_ACC and all DynamoDB instance env vars.
// It skips (not fails) when variables are absent, so the CI pipeline can run
// non-DynamoDB acceptance tests without DynamoDB credentials configured.
func testDynamoDBInstancePreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	for _, v := range []string{
		envWebServiceURL,
		envUserName,
		envPassword,
		envDynamoDBClientName,
		envDynamoDBPlanID,
		envDynamoDBAccessNodeID,
		envDynamoDBAccessNodeName,
	} {
		if os.Getenv(v) == "" {
			t.Skipf("skipping DynamoDB instance acceptance test: %s not set", v)
		}
	}
}

// ---------------------------------------------------------------------------
// TestAccDynamoDBInstance_basic: creates, reads, imports, and destroys a
// DynamoDB instance.
// ---------------------------------------------------------------------------
func TestAccDynamoDBInstance_basic(t *testing.T) {
	suffix := randSuffix()
	instanceName := fmt.Sprintf("tf_acc_dynamo_%s", suffix)
	resourceName := "commvault_dynamodb_instance.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testDynamoDBInstancePreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testCheckDynamoDBInstanceDestroyed(resourceName),
		Steps: []resource.TestStep{
			{
				Config: ProviderConfig() + testAccDynamoDBInstanceConfig(instanceName),
				Check: resource.ComposeTestCheckFunc(
					testCheckResourceExists("DynamoDB Instance", resourceName),
					resource.TestCheckResourceAttr(resourceName, "instance_name", instanceName),
					resource.TestCheckResourceAttr(resourceName, "client_name", os.Getenv(envDynamoDBClientName)),
					resource.TestCheckResourceAttrSet(resourceName, "instance_id"),
					resource.TestCheckResourceAttrSet(resourceName, "client_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"use_resource_pool_info",
					"application_id",
					"use_iam_role",
					"credential_type",
				},
			},
		},
	})
}

// TestAccDynamoDBInstance_withPlan verifies plan association on create.
func TestAccDynamoDBInstance_withPlan(t *testing.T) {
	suffix := randSuffix()
	instanceName := fmt.Sprintf("tf_acc_dynamo_plan_%s", suffix)
	resourceName := "commvault_dynamodb_instance.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testDynamoDBInstancePreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testCheckDynamoDBInstanceDestroyed(resourceName),
		Steps: []resource.TestStep{
			{
				Config: ProviderConfig() + testAccDynamoDBInstanceConfigWithPlan(instanceName),
				Check: resource.ComposeTestCheckFunc(
					testCheckResourceExists("DynamoDB Instance with Plan", resourceName),
					resource.TestCheckResourceAttr(resourceName, "instance_name", instanceName),
					resource.TestCheckResourceAttrSet(resourceName, "plan_id"),
				),
			},
		},
	})
}

func testCheckDynamoDBInstanceDestroyed(resourceName string) resource.TestCheckDestroyFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return nil
		}
		if rs.Primary.ID == "" {
			return nil
		}
		return fmt.Errorf("DynamoDB instance %s still exists after destroy", rs.Primary.ID)
	}
}

func testAccDynamoDBInstanceConfig(instanceName string) string {
	nodeID := os.Getenv(envDynamoDBAccessNodeID)
	nodeName := os.Getenv(envDynamoDBAccessNodeName)
	clientName := os.Getenv(envDynamoDBClientName)
	return fmt.Sprintf(`
resource "commvault_dynamodb_instance" "test" {
  client_name   = %q
  instance_name = %q

  access_node {
    client_id   = %s
    client_name = %q
    type        = "CLIENT_ENTITY"
  }
}
`, clientName, instanceName, nodeID, nodeName)
}

func testAccDynamoDBInstanceConfigWithPlan(instanceName string) string {
	nodeID := os.Getenv(envDynamoDBAccessNodeID)
	nodeName := os.Getenv(envDynamoDBAccessNodeName)
	clientName := os.Getenv(envDynamoDBClientName)
	planID := os.Getenv(envDynamoDBPlanID)
	return fmt.Sprintf(`
resource "commvault_dynamodb_instance" "test" {
  client_name   = %q
  instance_name = %q
  plan_id       = %s

  access_node {
    client_id   = %s
    client_name = %q
    type        = "CLIENT_ENTITY"
  }
}
`, clientName, instanceName, planID, nodeID, nodeName)
}
