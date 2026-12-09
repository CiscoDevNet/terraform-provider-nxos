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
	"fmt"
	"slices"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-nxos/internal/provider/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-nxos"
)

// newProviderDataDevice returns a device connecting to url with the given credentials. If any of them is
// missing, the device has no client and records what is missing, which GetDevice reports once a resource,
// data source or action uses the device.
func newProviderDataDevice(url, username, password string, insecure bool, retries int64, managed bool) *NxosProviderDataDevice {
	device := &NxosProviderDataDevice{Managed: managed}
	if username == "" {
		device.missing = append(device.missing, "username")
	}
	if password == "" {
		device.missing = append(device.missing, "password")
	}
	if url == "" {
		device.missing = append(device.missing, "url")
	}
	if len(device.missing) == 0 {
		// NewClient does not connect to the device and does not fail
		device.Client, _ = nxos.NewClient(url, username, password, insecure, nxos.MaxRetries(int(retries)))
	}
	return device
}

// GetDevice returns the device of a resource or action by name ("" selects the default device). It fails if
// the device is not part of the provider configuration, or if it is managed but has no usable connection
// because its username, password or URL is missing. Unmanaged devices are never contacted, so they are
// returned without a connection as well. If connected is true, which is meant for data sources that read
// from the device regardless of `managed`, it fails for unmanaged devices without a connection too.
func (d *NxosProviderData) GetDevice(name string, connected bool) (*NxosProviderDataDevice, diag.Diagnostics) {
	var diags diag.Diagnostics
	if d == nil {
		diags.AddError("Unconfigured provider", "The provider has not been configured, e.g. because its configuration contains values that are only known after apply.")
		return nil, diags
	}
	device, ok := d.Devices[name]
	if !ok {
		diags.AddAttributeError(path.Root("device"), "Invalid device", fmt.Sprintf("Device '%s' does not exist in provider configuration.", name))
		return nil, diags
	}
	if device.Client != nil || (!device.Managed && !connected) {
		return device, diags
	}
	for _, setting := range device.missing {
		diags.AddError(missingSettingSummary(name, setting), missingSettingDetail(name, setting))
	}
	return nil, diags
}

func missingSettingSummary(device, setting string) string {
	label := setting
	if setting == "url" {
		label = "URL"
	}
	if device == "" {
		return fmt.Sprintf("Unable to find %s for the default device", label)
	}
	return fmt.Sprintf("Unable to find %s for device %s", label, device)
}

func missingSettingDetail(device, setting string) string {
	env := "NXOS_" + strings.ToUpper(setting)
	switch {
	case device == "" && setting == "url":
		return fmt.Sprintf("Set `url` or %s, or add the device to `devices` and select it with the `device` attribute.", env)
	case device == "":
		return fmt.Sprintf("Set `%s` or %s. The default device is used if the `device` attribute is not set.", setting, env)
	case setting == "url":
		return fmt.Sprintf("Set `url` of device %s in `devices`.", device)
	default:
		return fmt.Sprintf("Set `%s` or %s, or `%s` of device %s in `devices`.", setting, env, setting, device)
	}
}

// GetSubtree reads the object at dn including its subtree, restricted to the given child classes.
// Classes with a minimum version higher than the device version (minVersions) are omitted. On a best
// effort basis, classes the device reports as unknown (e.g. on untested NX-OS releases) are omitted as
// well and remembered for subsequent reads, so that reads do not fail on releases lacking some of them.
func (d *NxosProviderDataDevice) GetSubtree(ctx context.Context, dn string, classes []string, minVersions map[string]string) (nxos.Res, error) {
	classes = slices.DeleteFunc(slices.Clone(helpers.SubtreeClasses(ctx, d.Client, classes, minVersions)), d.isUnsupportedClass)
	for {
		queries := []func(*nxos.Req){nxos.Query("rsp-subtree", "no")}
		if len(classes) > 0 {
			queries = []func(*nxos.Req){nxos.Query("rsp-subtree", "full"), nxos.Query("rsp-subtree-class", strings.Join(classes, ","))}
		}
		res, err := d.Client.GetDn(dn, queries...)
		if err == nil {
			return res, nil
		}
		// NX-OS only reports the first unknown class, e.g. {"imdata":[{"error":{"attributes":{"code":"17","text":"Unknown class esgMatchVlanInterface"}}}]}
		class, ok := strings.CutPrefix(res.Get("imdata.0.error.attributes.text").String(), "Unknown class ")
		if res.Get("imdata.0.error.attributes.code").String() != "17" || !ok || !slices.Contains(classes, class) {
			return res, err
		}
		d.setUnsupportedClass(ctx, class)
		classes = slices.DeleteFunc(classes, func(c string) bool { return c == class })
	}
}

func (d *NxosProviderDataDevice) isUnsupportedClass(class string) bool {
	d.unsupportedClassesMutex.Lock()
	defer d.unsupportedClassesMutex.Unlock()
	return d.unsupportedClasses[class]
}

func (d *NxosProviderDataDevice) setUnsupportedClass(ctx context.Context, class string) {
	d.unsupportedClassesMutex.Lock()
	defer d.unsupportedClassesMutex.Unlock()
	if d.unsupportedClasses == nil {
		d.unsupportedClasses = map[string]bool{}
	}
	if !d.unsupportedClasses[class] {
		tflog.Warn(ctx, fmt.Sprintf("Class %s is not supported by the device %s, ignoring it", class, d.Client.Url))
	}
	d.unsupportedClasses[class] = true
}
