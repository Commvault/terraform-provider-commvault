package test

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/terraform"
)

// ---------------------------------------------------------------------------
// Environment variable names for DynamoDB subclient acceptance tests.
// ---------------------------------------------------------------------------
const (
	envDynamoDBInstanceID  = "TF_VAR_dynamodb_instance_id"
	envDynamoDBBackupsetID = "TF_VAR_dynamodb_backupset_id"
)

// testDynamoDBSubclientPreCheck requires TF_ACC and all DynamoDB subclient env vars.
func testDynamoDBSubclientPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}
	for _, v := range []string{
		envWebServiceURL,
		envUserName,
		envPassword,
		envDynamoDBClientName,
		envDynamoDBInstanceID,
		envDynamoDBBackupsetID,
	} {
		if os.Getenv(v) == "" {
			t.Skipf("skipping DynamoDB subclient acceptance test: %s not set", v)
		}
	}
}

// ---------------------------------------------------------------------------
// TestAccDynamoDBSubclient_basic: creates, reads, updates, imports, and
// destroys a DynamoDB subclient (table group).
// ---------------------------------------------------------------------------
func TestAccDynamoDBSubclient_basic(t *testing.T) {
	suffix := randSuffix()
	subclientName := fmt.Sprintf("tf_acc_dynsub_%s", suffix)
	resourceName := "commvault_dynamodb_subclient.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testDynamoDBSubclientPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testCheckDynamoDBSubclientDestroyed(resourceName),
		Steps: []resource.TestStep{
			{
				Config: ProviderConfig() + testAccDynamoDBSubclientConfig(subclientName),
				Check: resource.ComposeTestCheckFunc(
					testCheckResourceExists("DynamoDB Subclient", resourceName),
					resource.TestCheckResourceAttr(resourceName, "subclient_name", subclientName),
					resource.TestCheckResourceAttr(resourceName, "client_name", os.Getenv(envDynamoDBClientName)),
					resource.TestCheckResourceAttrSet(resourceName, "subclient_id"),
					resource.TestCheckResourceAttrSet(resourceName, "client_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"application_id",
					"display_name",
					"instance_name",
					"client_name",
					"backupset_id",
					"instance_id",
				},
			},
			{
				Config: ProviderConfig() + testAccDynamoDBSubclientConfigUpdated(subclientName),
				Check: resource.ComposeTestCheckFunc(
					testCheckResourceExists("DynamoDB Subclient (updated)", resourceName),
					resource.TestCheckResourceAttr(resourceName, "number_of_backup_streams", "2"),
				),
			},
		},
	})
}

func testCheckDynamoDBSubclientDestroyed(resourceName string) resource.TestCheckDestroyFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return nil
		}
		if rs.Primary.ID == "" {
			return nil
		}
		return fmt.Errorf("DynamoDB subclient %s still exists after destroy", rs.Primary.ID)
	}
}

func testAccDynamoDBSubclientConfig(subclientName string) string {
	clientName := os.Getenv(envDynamoDBClientName)
	instanceID := os.Getenv(envDynamoDBInstanceID)
	backupsetID := os.Getenv(envDynamoDBBackupsetID)
	planID := os.Getenv(envDynamoDBPlanID)
	return fmt.Sprintf(`
resource "commvault_dynamodb_subclient" "test" {
  client_name    = %q
  instance_name  = "DynamoDB"
  instance_id    = %s
  backupset_id   = %s
  subclient_name = %q
  plan_id        = %s

  content {
    name                = "us-east-1"
    type                = "REGION"
    all_or_any_children = true
    negation            = false
  }
}
`, clientName, instanceID, backupsetID, subclientName, planID)
}

func testAccDynamoDBSubclientConfigUpdated(subclientName string) string {
	clientName := os.Getenv(envDynamoDBClientName)
	instanceID := os.Getenv(envDynamoDBInstanceID)
	backupsetID := os.Getenv(envDynamoDBBackupsetID)
	planID := os.Getenv(envDynamoDBPlanID)
	return fmt.Sprintf(`
resource "commvault_dynamodb_subclient" "test" {
  client_name              = %q
  instance_name            = "DynamoDB"
  instance_id              = %s
  backupset_id             = %s
  subclient_name           = %q
  plan_id                  = %s
  number_of_backup_streams = 2

  content {
    name                = "us-east-1"
    type                = "REGION"
    all_or_any_children = true
    negation            = false
  }
}
`, clientName, instanceID, backupsetID, subclientName, planID)
}
