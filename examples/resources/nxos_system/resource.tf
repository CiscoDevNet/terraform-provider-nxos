resource "nxos_system" "example" {
  name                                               = "LEAF1"
  ethernet_mtu                                       = 9216
  ethernet_default_admin_state                       = "up"
  ethernet_admin_link_down_syslog_level              = 4
  ethernet_admin_link_up_syslog_level                = 4
  ethernet_admin_state                               = "enabled"
  ethernet_allow_unsupported_sfp                     = true
  ethernet_chassis_infrastructure_adaptor_vlan       = 100
  ethernet_chassis_infrastructure_epds_port_number   = 100
  ethernet_chassis_infrastructure_ipv6_address       = "2001:db8::1"
  ethernet_chassis_infrastructure_vlan               = 100
  ethernet_chassis_management_instance               = "mgmt0"
  ethernet_chassis_management_instance_fabric_number = "LeftFabric"
  ethernet_control                                   = "stateful-ha"
  ethernet_interface_syslog_info                     = "info-1"
  ethernet_log_event                                 = "linkStatusEnable"
  ethernet_default_layer                             = "Layer2"
  ethernet_system_interface_admin_state              = "up"
  ethernet_system_link_failure_laser_on              = false
  ethernet_system_storm_control_multi_threshold      = false
  ethernet_vlan_tag_native                           = false
  errdisable_recovery_admin_state                    = "enabled"
  errdisable_recovery_control                        = "stateful-ha"
  errdisable_recovery_interval                       = 600
  errdisable_events = {
    "event-bpduguard" = {
      admin_state = "enabled"
      control     = "stateful-ha"
      detect      = true
      recover     = true
    }
  }
  arp_admin_state                         = "enabled"
  arp_instance_admin_state                = "enabled"
  arp_allow_static_arp_outside_subnet     = "enabled"
  arp_unnumbered_svi_software_replication = "enabled"
  arp_cache_limit                         = 200000
  arp_cache_syslog_rate                   = 5
  arp_evpn_timeout                        = 3000
  arp_interface_cache_limit               = 1000
  arp_ip_adjacency_route_distance         = 200
  arp_ip_arp_cos                          = 4
  arp_off_list_timeout                    = 300
  arp_rarp_fabric_forwarding              = "enabled"
  arp_rarp_fabric_forwarding_rate         = 300
  arp_resolve_outside_subnet              = "enabled"
  arp_suppression_timeout                 = 300
  arp_timeout                             = 1800
  arp_vrfs = {
    "default" = {
      interfaces = {
        "vlan100" = {
          delete_adjacency_on_mac_delete            = "enabled"
          duplicate_ip_detection_for_unnumbered_svi = "enabled"
          gratuitous_hsrp_duplicate                 = "disabled"
          gratuitous_request                        = "disabled"
          gratuitous_update                         = "disabled"
          interface_cache_limit                     = 1000
          local_proxy_arp                           = "enabled"
          local_proxy_arp_reachable                 = "enabled"
          proxy_arp                                 = "enabled"
          timeout                                   = 1800
        }
      }
    }
  }
  arp_vpc_domains = {
    "100" = {
    }
  }
  nd_admin_state                         = "enabled"
  nd_accept_solicit_neighbor_entry       = "accept"
  nd_instance_admin_state                = "enabled"
  nd_aging_interval                      = 1500
  nd_cache_limit                         = 200000
  nd_cache_syslog_rate                   = 5
  nd_ipv6_adjacency_route_distance       = 200
  nd_off_list_timeout                    = 300
  nd_probe_interval_for_solicit_neighbor = 10
  nd_solicit_neighbor_advertisement      = "enabled"
  nd_vrfs = {
    "default" = {
      interfaces = {
        "vlan100" = {
        }
      }
    }
  }
  nd_vpc_domains = {
    "100" = {
    }
  }
  tcp_udp_admin_state                 = "enabled"
  tcp_dscp_locally_originated_packets = 46
  tcp_path_mtu_discovery              = "enabled"
  tcp_syn_wait_time                   = 60
  tcp_end_port_range                  = 65535
  tcp_mss                             = 1460
  tcp_start_port_range                = 25000
  clock_admin_state                   = "enabled"
  clock_authentication_state          = "disabled"
  clock_format                        = "24hours"
  clock_format_debug                  = false
  clock_format_syslog                 = false
  clock_timezone_name                 = "PST"
  clock_timezone_hours                = -8
  clock_timezone_minutes              = 0
  clock_summer_time_name              = "PDT"
  clock_summer_time_offset_minutes    = 60
  clock_summer_time_start_week        = 2
  clock_summer_time_start_day         = "Sun"
  clock_summer_time_start_month       = "Mar"
  clock_summer_time_start_time        = "02:00"
  clock_summer_time_end_week          = 1
  clock_summer_time_end_day           = "Sun"
  clock_summer_time_end_month         = "Nov"
  clock_summer_time_end_time          = "02:00"
  dns_admin_state                     = "enabled"
  dns_profiles = {
    "default" = {
      description        = "My DNS Profile"
      owner_key          = "owner_key_1"
      owner_tag          = "owner_tag_1"
      domain_name        = "example.com"
      domain_description = "DNS domain description."
      domain_is_default  = false
      providers = {
        "10.1.1.1" = {
          name             = "DNS1"
          source_interface = "mgmt0"
        }
      }
      domain_lists = {
        "example.net" = {
          description = "My domain list entry"
        }
      }
      hosts = {
        "server1" = {
          ipv4_address = "10.2.2.2"
          ipv6_address = "2001:db8::2"
        }
      }
      vrfs = {
        "management" = {
          domain_name        = "mgmt.example.com"
          domain_description = "DNS domain description."
          domain_is_default  = false
          providers = {
            "10.3.3.3" = {
              name             = "DNS2"
              source_interface = "mgmt0"
            }
          }
          domain_lists = {
            "mgmt.example.net" = {
              description = "My VRF domain list entry"
            }
          }
        }
      }
    }
  }
  vdcs = {
    "1" = {
      name                                = "LEAF1"
      multicast_ipv4_route_memory_maximum = 50
      multicast_ipv4_route_memory_minimum = 50
      multicast_ipv6_route_memory_maximum = 5
      multicast_ipv6_route_memory_minimum = 5
      port_channel_maximum                = 500
      port_channel_minimum                = 10
      unicast_ipv4_route_memory_maximum   = 500
      unicast_ipv4_route_memory_minimum   = 500
      unicast_ipv6_route_memory_maximum   = 200
      unicast_ipv6_route_memory_minimum   = 200
      vlan_maximum                        = 4094
      vlan_minimum                        = 16
      vrf_maximum                         = 4096
      vrf_minimum                         = 4
    }
  }
  cli_aliases = {
    "myalias" = {
      command = "show ip route"
    }
  }
  smart_licensing_transport_mode     = "transportSmart"
  smart_licensing_transport_cslu_url = "https://cslu.example.com"
  boot_auto_copy                     = "disable"
  boot_dhcp                          = 500
  boot_exclude_configuration         = "enable"
  boot_order                         = "pxe"
  boot_poap                          = "enable"
  boot_image_verification            = "enable"
  cfs_admin_state                    = "enabled"
  udld_admin_state                   = "enabled"
  udld_aggressive                    = "enabled"
  udld_message_interval              = 20
  udld_interfaces = {
    "eth1/9" = {
      admin_state             = "port-enabled"
      aggressive              = "enabled"
      bidirectional_detection = "port-enabled"
    }
  }
  lacp_system_priority = 1000
  lacp_system_role     = "secondary"
  lacp_system_mac      = "00:11:22:33:44:55"
  lacp_control         = "rapid-transition"
  lacp_interfaces = {
    "eth1/13" = {
      priority      = 1000
      transmit_rate = "fast"
    }
  }
  mac_address_table_aging_time            = 600
  mac_address_table_notification_mac_move = false
  mac_address_table_static_clear          = true
  mac_address_table_threshold_interval    = 300
  mac_address_table_threshold_limit       = 80
  mac_address_table_user_defined_limit    = 32
  mac_address_table_static_entries = {
    "vlan-100;00:00:11:11:22:22" = {
      interface_id = "eth1/9"
      drop         = false
    }
  }
  lldp_advertise_system_chassis_id = "enabled"
  lldp_hold_time                   = 180
  lldp_init_delay_time             = 5
  lldp_multi_peer                  = "disabled"
  lldp_optional_tlv_select         = "port-desc"
  lldp_port_channel                = "disabled"
  lldp_port_id_sub_type            = "short"
  lldp_system_description          = "Cisco NX-OS"
  lldp_transmit_frequency          = 60
  lldp_interfaces = {
    "eth1/1" = {
      admin_receive_state  = "disabled"
      admin_transmit_state = "disabled"
      port_dcbxp_version   = "CEE"
      port_description     = "My Port"
      system_description   = "Cisco NX-OS"
      tlv_management_ipv4  = "10.0.0.1"
      tlv_management_ipv6  = "2001:db8::1"
      tlv_vlan             = 100
    }
  }
  cdp_admin_state        = "enabled"
  cdp_device_id_type     = "mac"
  cdp_hold_interval      = 120
  cdp_pnp_startup_vlan   = 2
  cdp_transmit_frequency = 30
  cdp_version            = "v1"
  cdp_interfaces = {
    "eth1/1" = {
      admin_state      = "enabled"
      port_description = "My Port"
    }
  }
  copp_admin_state  = "enabled"
  copp_rate_limiter = true
  copp_class_maps = {
    "CP-CLASS1" = {
      match_type = "MatchAll"
      access_groups = {
        "CP-ACL1" = {}
      }
      exceptions = {
        "glean" = {}
      }
      exception_ip_option   = true
      exception_ipv6_option = true
      exception_ip_icmp = {
        "redirect" = {}
      }
      exception_ipv6_icmp = {
        "unreachable" = {}
      }
      exception_multicast = {
        "dest-miss" = {}
      }
      protocols = {
        "arp" = {
        }
      }
    }
  }
  copp_policy_maps = {
    "CP-POLICY1" = {
      classes = {
        "CP-CLASS1" = {
          police = {
            "1000;pps;64;packets" = {
              conform_action = "transmit"
              violate_action = "drop"
            }
          }
          set_cos = {
            "5" = {
            }
          }
          logging_drop = {
            "1000;5" = {}
          }
        }
      }
    }
  }
  qos_mode                               = true
  qos_statistics                         = "disabled"
  console_exec_timeout                   = 30
  vty_exec_timeout                       = 30
  vty_session_limit                      = 16
  icam_monitor_interval                  = 4
  icam_number_of_intervals               = 336
  icam_scale_critical_threshold          = 95
  icam_scale_info_threshold              = 70
  icam_scale_configuration               = true
  icam_scale_warning_threshold           = 85
  grpc_certificate                       = "grpc_trustpoint"
  grpc_client_root_certificate           = "grpc_root_trustpoint"
  grpc_port                              = 50052
  grpc_vrf                               = "default"
  grpc_gnmi_keepalive_timeout            = 900
  grpc_gnmi_max_concurrent_calls         = 12
  grpc_gnmi_merge_subscriptions          = true
  grpc_gnmi_min_sample_interval          = 20
  grpc_gnmi_subscription_query_condition = "keep-data-timestamp"
  breakout_modules = {
    "1" = {
      front_panel_ports = {
        "49" = {
          breakout_map = "10g-4x"
        }
      }
    }
  }
  service_instances = {
    "hypershield" = {
      source_interface              = "lo100"
      controller_https_proxy_port   = 8080
      controller_https_proxy_server = "proxy.example.com"
      controller_ip1                = "10.0.0.1"
      controller_ip2                = "10.0.0.2"
      controller_ip3                = "10.0.0.3"
      firewall_policy_admin_state   = "in-service"
      vrfs = {
        "vrf1" = {
          affinity = 1
        }
      }
    }
  }
  ssh_admin_state                  = "enabled"
  ssh_ciphers                      = "no"
  ssh_description                  = "SSH access"
  ssh_enable_weak_ciphers          = "no"
  ssh_key_exchange_algorithms      = "no"
  ssh_key_types                    = "no"
  ssh_login_attempts               = 4
  ssh_login_grace_time             = 60
  ssh_message_authentication_codes = "no"
  ssh_port                         = 22
  ssh_keys = {
    "rsa" = {
      key_length = 2048
    }
  }
  ssh_source_interfaces = {
    "management" = {
      source_interface = "mgmt0"
    }
  }
  ftp_source_interfaces = {
    "management" = {
      source_interface = "mgmt0"
    }
  }
  password_encryption_admin_state = "enabled"
  password_encryption_use_tam     = "disabled"
  acl_log_detailed                = true
  acl_log_entries                 = 8000
  acl_log_include_mac             = true
  acl_log_include_sgt             = true
  acl_log_interval                = 300
  acl_log_match_log_level         = 3
  acl_log_threshold               = 100
  erspan_origin_ip_is_global      = true
  erspan_origin_ip_address        = "10.0.0.1"
  ttag_marker_interval            = 120
  ttag_interfaces = {
    "eth1/10" = {
      ttag        = true
      ttag_inner  = false
      ttag_marker = false
      ttag_strip  = false
    }
  }
  pvlan_fex_trunk = "enabled"
  pvlans = {
    "vlan-100" = {
      type        = "primary"
      association = "101-102"
    }
  }
  pvlan_interfaces = {
    "eth1/9" = {
      access_promiscuous_primary_vlan    = "vlan-100"
      access_promiscuous_secondary_vlans = "101-102"
      access_secondary_primary_vlan      = "vlan-100"
      access_secondary_secondary_vlan    = "vlan-101"
      trunk_native_vlan                  = "vlan-10"
      trunk_allowed_vlans                = "1-4094"
      trunk_promiscuous_mappings = {
        "vlan-100" = {
          secondary_vlans = "101-102"
        }
      }
      trunk_secondary_associations = {
        "vlan-100" = {
          secondary_vlan = "vlan-101"
        }
      }
    }
  }
  pvlan_svis = {
    "vlan100" = {
      secondary_vlans = "101-102"
    }
  }
  ngmvpn_admin_state          = "enabled"
  ngmvpn_instance_admin_state = "enabled"
  ngmvpn_control              = "stateful-ha"
  ngmvpn_overlay_spt_only     = false
  ngmvpn_vrfs = {
    "VRF1" = {
      mdt_v4_vxlan = false
      mdt_v6_vxlan = false
    }
  }
  mrib_multipath_mode                      = "s-g-hash-next-hop"
  mrib_multipath_mode_admin_state          = "enabled"
  mrib_holddown_admin_state                = "enabled"
  mrib_holddown                            = 300
  mrib_mfdm_buffer_route_size              = 100
  mrib_mfdm_buffer_route_type              = "mfdmip"
  mrib_multipath_resilient                 = true
  mrib_rpf_prefer_pim_neighbor             = true
  l2rib_duplicate_mac_detection_duration   = 300
  l2rib_duplicate_mac_detection_moves      = 10
  l2rib_duplicate_mac_recovery_retry_count = 5
  l2rib_duplicate_mac_recovery_timeout     = 60
  ngoam_install_acl                        = true
  mpls_admin_state                         = "enabled"
  mpls_interfaces = {
    "eth1/10" = {
      admin_state = "enabled"
      description = "My MPLS Interface"
      name        = "MPLS1"
    }
  }
}
