package commands

import (
	"reflect"
	"testing"
)

func TestTeamMembersCreate_SendsNoRoleWhenNoneIsGiven(t *testing.T) {
	req, _, err := runCommand(t, `{"message":"Invited"}`, "team-members", "create", "--emails", "oliver@example.com")
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]interface{}{"emails": []interface{}{"oliver@example.com"}, "send_invitation_email": true}
	if !reflect.DeepEqual(req.Body, want) {
		t.Errorf("body = %v, want %v", req.Body, want)
	}
}

func TestTeamMembersCreate_SendsTheGivenRole(t *testing.T) {
	req, _, err := runCommand(t, `{"message":"Invited"}`,
		"team-members", "create", "--emails", "oliver@example.com", "--role", "Admin")
	if err != nil {
		t.Fatal(err)
	}

	if req.Body["organization_role"] != "Admin" {
		t.Errorf("organization_role = %v", req.Body["organization_role"])
	}
}
