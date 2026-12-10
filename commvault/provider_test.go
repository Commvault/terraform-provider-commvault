package commvault

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/terraform"
)

var testAccProviders map[string]terraform.ResourceProvider
var testAccProvider *schema.Provider

func init() {
	testAccProvider = Provider()
	testAccProviders = map[string]terraform.ResourceProvider{
		"commvault": testAccProvider,
	}
}

func TestProvider(t *testing.T) {
	if err := Provider().InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

func TestProvider_impl(t *testing.T) {
	var _ terraform.ResourceProvider = Provider()
}

func TestProviderConfigureRejectsFailedLogin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<DM2ContentIndexing_CheckCredentialResp><errList errorCode="1116"/></DM2ContentIndexing_CheckCredentialResp>`)
	}))
	defer server.Close()
	t.Setenv("CV_TER_TOKEN", "")
	t.Setenv("CV_TER_PASSWORD", "")
	t.Setenv("AuthToken", "stale-token")

	d := schema.TestResourceDataRaw(t, Provider().Schema, map[string]interface{}{
		"web_service_url": server.URL,
		"user_name":       "test",
		"password":        "encoded-password",
	})
	if _, err := providerConfigure(d); err == nil {
		t.Fatal("expected provider configuration to fail after rejected login")
	}
}

func testAccPreCheck(t *testing.T) {
	if v := os.Getenv("CV_CSIP"); v == "" {
		t.Fatal("CV_CSIP must be set for acceptance tests")
	}
	if v := os.Getenv("CV_USERNAME"); v == "" {
		t.Fatal("CV_USERNAME must be set for acceptance tests")
	}
	if v := os.Getenv("CV_PASSWORD"); v == "" {
		t.Fatal("CV_PASSWORD must be set for acceptance tests")
	}
}
