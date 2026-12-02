/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package templateinstance

import (
	"testing"

	"k8s.io/apiserver/pkg/authentication/user"

	templateapi "github.com/openshift/openshift-apiserver/pkg/template/apis/template"
)

// CVE-2026-140094: a requester matching the authenticated user's username but
// with forged group memberships must not be treated as a self-request.
func TestRequesterIdentityMatchesUser(t *testing.T) {
	authUser := &user.DefaultInfo{
		Name:   "alice",
		UID:    "uid-alice",
		Groups: []string{"system:authenticated", "developers"},
		Extra:  map[string][]string{"scopes": {"openid"}},
	}

	tests := []struct {
		name      string
		requester *templateapi.TemplateInstanceRequester
		expected  bool
	}{
		{
			name: "exact match",
			requester: &templateapi.TemplateInstanceRequester{
				Username: "alice",
				UID:      "uid-alice",
				Groups:   []string{"system:authenticated", "developers"},
				Extra:    map[string]templateapi.ExtraValue{"scopes": {"openid"}},
			},
			expected: true,
		},
		{
			name: "group order insignificant",
			requester: &templateapi.TemplateInstanceRequester{
				Username: "alice",
				UID:      "uid-alice",
				Groups:   []string{"developers", "system:authenticated"},
				Extra:    map[string]templateapi.ExtraValue{"scopes": {"openid"}},
			},
			expected: true,
		},
		{
			name: "username only (backwards compatible)",
			requester: &templateapi.TemplateInstanceRequester{
				Username: "alice",
			},
			expected: true,
		},
		{
			name: "username and uid only",
			requester: &templateapi.TemplateInstanceRequester{
				Username: "alice",
				UID:      "uid-alice",
			},
			expected: true,
		},
		{
			name: "forged privileged group",
			requester: &templateapi.TemplateInstanceRequester{
				Username: "alice",
				UID:      "uid-alice",
				Groups:   []string{"system:authenticated", "developers", "system:cluster-admins"},
				Extra:    map[string]templateapi.ExtraValue{"scopes": {"openid"}},
			},
			expected: false,
		},
		{
			name: "different username",
			requester: &templateapi.TemplateInstanceRequester{
				Username: "bob",
				UID:      "uid-alice",
				Groups:   []string{"system:authenticated", "developers"},
				Extra:    map[string]templateapi.ExtraValue{"scopes": {"openid"}},
			},
			expected: false,
		},
		{
			name: "different uid",
			requester: &templateapi.TemplateInstanceRequester{
				Username: "alice",
				UID:      "uid-mallory",
				Groups:   []string{"system:authenticated", "developers"},
				Extra:    map[string]templateapi.ExtraValue{"scopes": {"openid"}},
			},
			expected: false,
		},
		{
			name: "extra value changed",
			requester: &templateapi.TemplateInstanceRequester{
				Username: "alice",
				UID:      "uid-alice",
				Groups:   []string{"system:authenticated", "developers"},
				Extra:    map[string]templateapi.ExtraValue{"scopes": {"openid", "cluster-admin"}},
			},
			expected: false,
		},
		{
			name:      "nil requester",
			requester: nil,
			expected:  false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := requesterIdentityMatchesUser(test.requester, authUser)
			if got != test.expected {
				t.Errorf("requesterIdentityMatchesUser = %v, expected %v", got, test.expected)
			}
		})
	}
}
