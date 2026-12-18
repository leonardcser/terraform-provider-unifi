---
page_title: "unifi_setting_channel_ai Resource - terraform-provider-unifi"
subcategory: "Settings"
description: |-
  Manages the site-level Channel AI optimization and the devices it leaves alone.
---

# unifi_setting_channel_ai (Resource)

Manages the site-level Channel AI optimization. When enabled, the controller
periodically rewrites the channels of access points, including channels set
manually. Exclude access points whose channels must stay fixed.

## Example Usage

```terraform
resource "unifi_setting_channel_ai" "site" {
  enabled          = true
  excluded_devices = ["90:41:b2:04:67:f8"]
}
```

## Schema

### Required

- `enabled` (Boolean) Runs the scheduled Channel AI optimization.

### Optional

- `excluded_devices` (Set of String) Lowercase MAC addresses of access points
  whose channels Channel AI never changes. The controller cannot clear the list
  once set, so it must keep at least one device; omit the attribute to leave
  the list unmanaged.
- `site` (String) UniFi site name. Defaults to the provider site.

### Read-Only

- `id` (String) Controller setting identifier.

## Import

Import using the site name:

```shell
terraform import unifi_setting_channel_ai.site default
```
