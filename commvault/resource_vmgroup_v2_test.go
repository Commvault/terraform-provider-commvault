package commvault

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
)

func TestVMGroupV2IssueFixesSchema(t *testing.T) {
	resource := resourceVMGroup_V2()
	if err := resource.InternalValidate(nil, true); err != nil {
		t.Fatal(err)
	}
	security := resource.Schema["securityassociations"].Elem.(*schema.Resource)
	if security.Schema["iscreatorassociation"].Type != schema.TypeBool {
		t.Fatal("iscreatorassociation must remain a native boolean")
	}
	content := resource.Schema["content"].Elem.(*schema.Resource)
	if content.Schema["overwrite"].Description == "" {
		t.Fatal("content.overwrite must document its semantics")
	}
}

func TestVMGroupV2UpdateResponseErrors(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"second result", `{"response":[{"errorCode":0},{"errorCode":123,"errorMessage":"invalid node"}]}`, "invalid node"},
		{"top level", `{"errorCode":8,"errorMessage":"update failed"}`, "update failed"},
		{"invalid json", `{`, "decode VM group update response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()
			t.Setenv("CV_CSIP", server.URL)
			data := schema.TestResourceDataRaw(t, resourceVMGroup_V2().Schema, map[string]interface{}{
				"accessnode": []interface{}{map[string]interface{}{"id": 9}},
			})
			data.SetId("42")
			if err := resourceUpdateVMGroup_V2(data, nil); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected %q, got %v", tt.want, err)
			}
		})
	}
}

func TestVMGroupV2SavedGuestCredentialID(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceVMGroup_V2().Schema, map[string]interface{}{
		"settings": []interface{}{map[string]interface{}{
			"guestcredentials": []interface{}{map[string]interface{}{
				"savedcredentials": []interface{}{map[string]interface{}{"id": 29}},
			}},
		}},
	})
	settings := build_vmgroup_v2_msgvmgroupsettings(data, data.Get("settings").([]interface{}))
	if settings == nil || settings.GuestCredentials == nil || settings.GuestCredentials.SavedCredentials == nil ||
		settings.GuestCredentials.SavedCredentials.Id == nil || *settings.GuestCredentials.SavedCredentials.Id != 29 {
		t.Fatalf("saved guest credential ID not sent: %#v", settings)
	}
}
