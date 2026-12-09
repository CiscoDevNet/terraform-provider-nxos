// Copyright © 2023 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// testUnsetProviderEnv clears the environment variables of the provider settings, so that the tests
// do not depend on the environment they run in.
func testUnsetProviderEnv(t *testing.T) {
	for _, env := range []string{"NXOS_USERNAME", "NXOS_PASSWORD", "NXOS_URL", "NXOS_INSECURE", "NXOS_RETRIES", "NXOS_DELETION_POLICY", "NXOS_SELECTED_DEVICES"} {
		t.Setenv(env, "")
	}
}

func TestNxos_GetDevice(t *testing.T) {
	data := &NxosProviderData{Devices: map[string]*NxosProviderDataDevice{
		"":          newProviderDataDevice("", "", "", true, 3, true),
		"LEAF1":     newProviderDataDevice("https://192.0.2.1", "admin", "", true, 3, true),
		"LEAF2":     newProviderDataDevice("https://192.0.2.2", "admin", "secret", true, 3, true),
		"UNMANAGED": newProviderDataDevice("https://192.0.2.3", "", "", true, 3, false),
	}}
	cases := []struct {
		name      string
		data      *NxosProviderData
		device    string
		connected bool
		errors    []string
	}{
		{name: "connected device", data: data, device: "LEAF2"},
		{name: "connected device for data source", data: data, device: "LEAF2", connected: true},
		{name: "missing password", data: data, device: "LEAF1", errors: []string{"Unable to find password for device LEAF1"}},
		{
			name:   "default device without settings",
			data:   data,
			device: "",
			errors: []string{"Unable to find username for the default device", "Unable to find password for the default device", "Unable to find URL for the default device"},
		},
		// Unmanaged devices are never contacted by resources and actions, but by data sources
		{name: "unmanaged device", data: data, device: "UNMANAGED"},
		{
			name:      "unmanaged device for data source",
			data:      data,
			device:    "UNMANAGED",
			connected: true,
			errors:    []string{"Unable to find username for device UNMANAGED", "Unable to find password for device UNMANAGED"},
		},
		{name: "unknown device", data: data, device: "LEAF3", errors: []string{"Invalid device"}},
		{name: "unconfigured provider", data: nil, device: "", errors: []string{"Unconfigured provider"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			device, diags := c.data.GetDevice(c.device, c.connected)
			var errors []string
			for _, d := range diags.Errors() {
				errors = append(errors, d.Summary())
			}
			if !slices.Equal(errors, c.errors) {
				t.Fatalf("expected errors %q, got %q", c.errors, errors)
			}
			if len(c.errors) == 0 && (device == nil || (device.Client == nil && (device.Managed || c.connected))) {
				t.Fatalf("expected device with client, got %+v", device)
			}
			if len(c.errors) > 0 && device != nil {
				t.Fatalf("expected no device, got %+v", device)
			}
		})
	}
}

// testConfigureProvider configures the provider with the given attributes, all others being null, and
// returns the provider data and the diagnostics of Configure. No device is contacted.
func testConfigureProvider(t *testing.T, attributes map[string]tftypes.Value) (*NxosProviderData, diag.Diagnostics) {
	t.Helper()
	ctx := context.Background()
	p := New("test")()
	var schemaResp provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schemaResp)
	objectType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	values := map[string]tftypes.Value{}
	for name, typ := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, nil)
		if v, ok := attributes[name]; ok {
			values[name] = v
		}
	}
	req := provider.ConfigureRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}}
	var resp provider.ConfigureResponse
	p.Configure(ctx, req, &resp)
	data, _ := resp.ResourceData.(*NxosProviderData)
	return data, resp.Diagnostics
}

// testProviderDevices returns the `devices` attribute value with a device of the given name and URL each
func testProviderDevices(t *testing.T, devices map[string]string) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	var schemaResp provider.SchemaResponse
	New("test")().Schema(ctx, provider.SchemaRequest{}, &schemaResp)
	listType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object).AttributeTypes["devices"].(tftypes.List)
	deviceType := listType.ElementType.(tftypes.Object)
	var elements []tftypes.Value
	for name, url := range devices {
		values := map[string]tftypes.Value{}
		for attr, typ := range deviceType.AttributeTypes {
			values[attr] = tftypes.NewValue(typ, nil)
		}
		values["name"] = tftypes.NewValue(tftypes.String, name)
		values["url"] = tftypes.NewValue(tftypes.String, url)
		elements = append(elements, tftypes.NewValue(deviceType, values))
	}
	return tftypes.NewValue(listType, elements)
}

// TestNxos_ConfigureWithoutCredentials verifies that the provider can be configured without username, password
// and URL, and that the missing settings are only reported once a device is used.
func TestNxos_ConfigureWithoutCredentials(t *testing.T) {
	testUnsetProviderEnv(t)

	// No devices at all, e.g. a configuration without resource instances
	data, diags := testConfigureProvider(t, map[string]tftypes.Value{"devices": testProviderDevices(t, nil)})
	if diags.HasError() || data == nil {
		t.Fatalf("expected provider to be configured without credentials, got %v", diags)
	}
	if _, diags := data.GetDevice("", false); !diags.HasError() || diags.Errors()[0].Summary() != "Unable to find username for the default device" {
		t.Fatalf("expected missing username of the default device, got %v", diags)
	}

	// A device without credentials, and the default device falling back to its URL
	data, diags = testConfigureProvider(t, map[string]tftypes.Value{
		"username": tftypes.NewValue(tftypes.String, "admin"),
		"devices":  testProviderDevices(t, map[string]string{"LEAF1": "https://192.0.2.1"}),
	})
	if diags.HasError() || data == nil {
		t.Fatalf("expected provider to be configured without password, got %v", diags)
	}
	for _, name := range []string{"", "LEAF1"} {
		_, diags := data.GetDevice(name, false)
		var errors []string
		for _, d := range diags.Errors() {
			errors = append(errors, d.Summary())
		}
		expected := []string{missingSettingSummary(name, "password")}
		if !slices.Equal(errors, expected) {
			t.Fatalf("device %q: expected errors %q, got %q", name, expected, errors)
		}
	}
}
